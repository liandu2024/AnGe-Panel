import type {
  GroupType,
  PanelGroupWithItems,
  RuntimeRequest,
  SyncImportResult,
} from '@/shared/types'
import { resolveLang, translate } from '@/shared/i18n'
import {
  clearSession,
  getGroupsCache,
  getLastPanelOrigin,
  getPreferences,
  getSession,
  setGroupsCache,
  updatePreferences,
} from '@/shared/storage'
import {
  extractTitlePrefix,
  formatUrlToRoot,
  isSupportedPageUrl,
  normalizeNavigationUrl,
} from '@/shared/url'
import {
  fetchGroupsWithItems,
  fetchSiteFaviconServer,
  importAppendGroups,
  PanelApiError,
  saveItemIcon,
} from './apiClient'
import { resolveBatchIconsForSync, resolveSingleItemIcon } from './iconPipeline'
import {
  connectManualPanel,
  handlePairCandidate,
  handleSessionLogout,
  listOpenPanelTabs,
  notifyPanelTabsDataUpdated,
  probeOpenTabsForPanel,
  syncPanelRadiusFromServer,
  syncPanelSettingsFromOpenTab,
  syncPanelSettingsToPreferences,
} from './session'

const CTX_ROOT_ID = 'ange-panel-ctx-root'
const CTX_WEBSITE_ID = 'ange-panel-ctx-website'
const CTX_WEBPAGE_ID = 'ange-panel-ctx-webpage'

async function rebuildContextMenus(): Promise<void> {
  const prefs = await getPreferences()
  const lang = resolveLang(prefs.lang)
  try {
    await chrome.contextMenus.removeAll()
    chrome.contextMenus.create({
      id: CTX_ROOT_ID,
      title: translate(lang, 'ctxRoot'),
      contexts: ['page', 'link'],
    })
    chrome.contextMenus.create({
      id: CTX_WEBSITE_ID,
      parentId: CTX_ROOT_ID,
      title: translate(lang, 'ctxWebsite'),
      contexts: ['page', 'link'],
    })
    chrome.contextMenus.create({
      id: CTX_WEBPAGE_ID,
      parentId: CTX_ROOT_ID,
      title: translate(lang, 'ctxWebpage'),
      contexts: ['page', 'link'],
    })
  }
  catch {
    // ignore
  }
}

async function flashBadge(text: string, color: string, tabId?: number): Promise<void> {
  try {
    await chrome.action.setBadgeBackgroundColor({ color, tabId })
    await chrome.action.setBadgeText({ text, tabId })
    setTimeout(() => {
      chrome.action.setBadgeText({ text: '', tabId }).catch(() => {})
    }, 2200)
  }
  catch {
    // ignore
  }
}

async function getGroupsWithCache(
  groupType: GroupType,
  forceRefresh = false,
): Promise<PanelGroupWithItems[]> {
  const session = await getSession()
  if (!session)
    throw new PanelApiError('auth', 'Not connected')

  const prefs = await getPreferences()
  const lang = resolveLang(prefs.lang)

  if (!forceRefresh) {
    const cache = await getGroupsCache(session.origin)
    const cached = cache?.[groupType]
    if (cached && cache && Date.now() - cache.updatedAt < 15_000)
      return cached
  }

  try {
    const list = await fetchGroupsWithItems(session, groupType, lang)
    const prev = (await getGroupsCache(session.origin)) || { origin: session.origin, updatedAt: Date.now() }
    await setGroupsCache({
      ...prev,
      origin: session.origin,
      [groupType]: list,
      updatedAt: Date.now(),
    })
    return list
  }
  catch (err) {
    if (err instanceof PanelApiError && err.kind === 'auth')
      await clearSession()
    throw err
  }
}

async function handleContextMenuQuickSave(
  targetType: GroupType,
  info: chrome.contextMenus.OnClickData,
  tab?: chrome.tabs.Tab,
): Promise<void> {
  const session = (await getSession()) || (await probeOpenTabsForPanel())
  if (!session) {
    await flashBadge('!', '#B45309', tab?.id)
    return
  }

  const rawUrl = info.linkUrl || info.pageUrl || tab?.url || ''
  if (!isSupportedPageUrl(rawUrl)) {
    await flashBadge('!', '#B45309', tab?.id)
    return
  }

  const finalUrl = targetType === 'website' ? formatUrlToRoot(rawUrl) : normalizeNavigationUrl(rawUrl)
  const rawTitle = info.linkUrl
    ? (info.selectionText?.trim() || extractTitlePrefix(finalUrl) || finalUrl)
    : (tab?.title?.trim() || extractTitlePrefix(finalUrl) || finalUrl)

  try {
    const prefs = await getPreferences()
    const lang = resolveLang(prefs.lang)
    const groups = await getGroupsWithCache(targetType, false)
    const rememberedId = targetType === 'website' ? prefs.lastWebsiteGroupId : prefs.lastWebpageGroupId
    const chosenGroup = groups.find(g => g.id === rememberedId) || groups[0]
    if (!chosenGroup) {
      await flashBadge('!', '#B45309', tab?.id)
      return
    }

    const icon = await resolveSingleItemIcon(session, {
      title: rawTitle,
      url: finalUrl,
      favIconUrl: info.linkUrl ? undefined : tab?.favIconUrl,
      lang,
    })

    await saveItemIcon(
      session,
      {
        title: rawTitle,
        url: finalUrl,
        itemIconGroupId: chosenGroup.id,
        icon,
        openMethod: 2,
      },
      lang,
    )

    await getGroupsWithCache(targetType, true).catch(() => {})
    await notifyPanelTabsDataUpdated(session.origin, { action: 'quick_add', count: 1 })
    await flashBadge('✓', '#15803D', tab?.id)
  }
  catch (err) {
    if (err instanceof PanelApiError && err.kind === 'auth')
      await clearSession()
    await flashBadge('!', '#B91C1C', tab?.id)
  }
}

chrome.runtime.onInstalled.addListener(() => {
  void rebuildContextMenus()
  void probeOpenTabsForPanel()
})

chrome.runtime.onStartup.addListener(() => {
  void rebuildContextMenus()
  void probeOpenTabsForPanel()
})

chrome.storage.onChanged.addListener((changes, areaName) => {
  if (areaName === 'local' && changes.ange_panel_preferences) {
    void rebuildContextMenus()
  }
})

chrome.contextMenus.onClicked.addListener((info, tab) => {
  if (info.menuItemId === CTX_WEBSITE_ID) {
    void handleContextMenuQuickSave('website', info, tab)
  }
  else if (info.menuItemId === CTX_WEBPAGE_ID) {
    void handleContextMenuQuickSave('webpage', info, tab)
  }
})

async function dispatchMessage(msg: RuntimeRequest): Promise<unknown> {
  switch (msg.type) {
    case 'PAIR_CANDIDATE': {
      return await handlePairCandidate({
        origin: msg.origin,
        token: msg.token,
        username: msg.username,
        theme: msg.theme,
        language: msg.language,
        globalRadiusEnabled: msg.globalRadiusEnabled,
        globalRadiusPx: msg.globalRadiusPx,
      })
    }

    case 'PANEL_SETTINGS_SYNC': {
      const session = await getSession()
      const cleanOrigin = (msg.origin || '').trim().replace(/\/+$/, '')
      if (session && session.origin === cleanOrigin) {
        await syncPanelSettingsToPreferences(msg.theme, msg.language, {
          globalRadiusEnabled: msg.globalRadiusEnabled,
          globalRadiusPx: msg.globalRadiusPx,
        })
      }
      return { ok: true }
    }

    case 'SESSION_LOGOUT': {
      await handleSessionLogout(msg.origin)
      return { ok: true }
    }

    case 'DISCONNECT_SESSION': {
      await clearSession()
      return { ok: true }
    }

    case 'GET_STATE': {
      const [session, lastPanelOrigin, preferences] = await Promise.all([
        getSession(),
        getLastPanelOrigin(),
        getPreferences(),
      ])
      return { ok: true, session, lastPanelOrigin, preferences }
    }

    case 'PROBE_OPEN_TABS': {
      const session = await probeOpenTabsForPanel()
      const [lastPanelOrigin, preferences] = await Promise.all([
        getLastPanelOrigin(),
        getPreferences(),
      ])
      return { ok: true, session, lastPanelOrigin, preferences }
    }

    case 'LIST_OPEN_PANEL_TABS': {
      const candidates = await listOpenPanelTabs()
      return { ok: true, candidates }
    }

    case 'SWITCH_TO_DETECTED_PANEL': {
      const paired = await handlePairCandidate({
        origin: msg.origin,
        token: msg.token,
        username: msg.username,
        theme: msg.theme,
        language: msg.language,
        globalRadiusEnabled: msg.globalRadiusEnabled,
        globalRadiusPx: msg.globalRadiusPx,
      })
      if (!paired.connected || !paired.session) {
        throw new PanelApiError('auth', paired.reason || 'Failed to verify panel session')
      }
      await syncPanelRadiusFromServer(paired.session).catch(() => {})
      const [lastPanelOrigin, preferences] = await Promise.all([
        getLastPanelOrigin(),
        getPreferences(),
      ])
      return { ok: true, session: paired.session, lastPanelOrigin, preferences }
    }

    case 'CONNECT_MANUAL_PANEL': {
      const prefs = await getPreferences()
      const lang = resolveLang(prefs.lang)
      const session = await connectManualPanel({
        origin: msg.origin,
        username: msg.username,
        password: msg.password,
        verificationId: msg.verificationId,
        vcode: msg.vcode,
        lang,
      })
      const [lastPanelOrigin, preferences] = await Promise.all([
        getLastPanelOrigin(),
        getPreferences(),
      ])
      return { ok: true, session, lastPanelOrigin, preferences }
    }

    case 'OPEN_PANEL_TAB': {
      const target = msg.origin || (await getSession())?.origin || (await getLastPanelOrigin())
      if (target && isSupportedPageUrl(target)) {
        await chrome.tabs.create({ url: target })
        return { ok: true }
      }
      return { ok: false }
    }

    case 'FETCH_GROUPS': {
      const groups = await getGroupsWithCache(msg.groupType, Boolean(msg.forceRefresh))
      return { ok: true, groups }
    }

    case 'FETCH_PANEL_APPEARANCE': {
      const session = await getSession()
      if (!session)
        return { ok: false }
      try {
        const [, radius] = await Promise.all([
          syncPanelSettingsFromOpenTab(session.origin),
          syncPanelRadiusFromServer(session),
        ])
        const preferences = await getPreferences()
        return { ok: true, radius, preferences }
      }
      catch (err) {
        if (err instanceof PanelApiError && err.kind === 'auth')
          await clearSession()
        throw err
      }
    }

    case 'FETCH_SITE_TITLE': {
      const session = await getSession()
      if (!session)
        throw new PanelApiError('auth', 'Not connected')
      const prefs = await getPreferences()
      const lang = resolveLang(prefs.lang)
      try {
        const info = await fetchSiteFaviconServer(session, msg.url, lang)
        return { ok: true, pageTitle: info?.pageTitle || '' }
      }
      catch (err) {
        if (err instanceof PanelApiError && err.kind === 'auth')
          await clearSession()
        throw err
      }
    }

    case 'QUICK_ADD_ITEM': {
      const session = await getSession()
      if (!session)
        throw new PanelApiError('auth', 'Not connected')
      const prefs = await getPreferences()
      const lang = resolveLang(prefs.lang)
      const { payload } = msg

      try {
        const icon = await resolveSingleItemIcon(session, {
          title: payload.title,
          url: payload.url,
          favIconUrl: payload.favIconUrl,
          lang,
        })

        const saved = await saveItemIcon(
          session,
          {
            id: 0,
            title: payload.title,
            url: payload.url,
            itemIconGroupId: payload.groupId,
            icon,
            openMethod: 2,
          },
          lang,
        )

        await updatePreferences({
          lastTargetType: payload.targetType,
          ...(payload.targetType === 'website'
            ? { lastWebsiteGroupId: payload.groupId }
            : { lastWebpageGroupId: payload.groupId }),
        })

        void getGroupsWithCache(payload.targetType, true).catch(() => {})
        void notifyPanelTabsDataUpdated(session.origin, { action: 'quick_add', count: 1 })

        return { ok: true, item: saved }
      }
      catch (err) {
        if (err instanceof PanelApiError && err.kind === 'auth')
          await clearSession()
        throw err
      }
    }

    case 'SYNC_BOOKMARK_FOLDERS': {
      const session = await getSession()
      if (!session)
        throw new PanelApiError('auth', 'Not connected')
      const prefs = await getPreferences()
      const lang = resolveLang(prefs.lang)

      try {
        const allItems = msg.payload.folders.flatMap(f => f.items)
        const { iconsByUrl, uploadedCount, textFallbackCount } = await resolveBatchIconsForSync(
          session,
          allItems,
          lang,
        )

        const importGroups = msg.payload.folders
          .filter(f => f.items.length > 0)
          .map(f => ({
            title: f.title,
            icon: 'lucide:folder',
            groupType: 'website' as const,
            isPrivate: false,
            items: f.items.map(it => ({
              title: it.title,
              url: it.url,
              openMethod: 2,
              icon: iconsByUrl.get(it.url)!,
            })),
          }))

        const stats = await importAppendGroups(session, importGroups, lang)
        await updatePreferences({ lastBookmarkSource: msg.payload.sourceKey })
        void getGroupsWithCache('website', true).catch(() => {})
        if (stats.items > 0) {
          void notifyPanelTabsDataUpdated(session.origin, {
            action: 'sync_bookmarks',
            count: stats.items,
          })
        }

        const result: SyncImportResult = {
          groups: stats.groups,
          items: stats.items,
          skippedItems: stats.skippedItems,
          uploadedIcons: uploadedCount,
          textFallbackIcons: textFallbackCount,
        }
        return { ok: true, result }
      }
      catch (err) {
        if (err instanceof PanelApiError && err.kind === 'auth')
          await clearSession()
        throw err
      }
    }
  }
}

chrome.runtime.onMessage.addListener((msg: RuntimeRequest, _sender, sendResponse) => {
  if (!msg || typeof msg !== 'object' || typeof msg.type !== 'string')
    return false

  dispatchMessage(msg)
    .then(data => sendResponse(data))
    .catch((err) => {
      if (err instanceof PanelApiError) {
        sendResponse({
          ok: false,
          errorKind: err.kind,
          errorCode: err.code,
          errorData: err.data,
          error: err.message,
        })
      }
      else {
        sendResponse({
          ok: false,
          errorKind: 'business',
          error: err instanceof Error ? err.message : 'Unknown error',
        })
      }
    })

  return true
})
