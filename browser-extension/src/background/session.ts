import type { DetectedPanelTab, LangSetting, PanelSession, ResolvedLang, ThemeMode } from '@/shared/types'
import {
  clearSession,
  getLastPanelOrigin,
  getPreferences,
  getSession,
  setSession,
  updatePreferences,
} from '@/shared/storage'
import { resolveLang } from '@/shared/i18n'
import { isSupportedPageUrl } from '@/shared/url'
import {
  fetchUserPanelRadius,
  loginPanelInstance,
  PanelApiError,
  verifyPanelInstance,
  verifyUserSession,
} from './apiClient'

export interface PairResult {
  connected: boolean
  isNewConnection: boolean
  switched: boolean
  session?: PanelSession
  reason?: string
}

function normalizeThemeFromPanel(raw?: string): ThemeMode | undefined {
  if (raw === 'light' || raw === 'dark')
    return raw
  if (raw === 'system' || raw === 'auto')
    return 'system'
  return undefined
}

function normalizeLangFromPanel(raw?: string): LangSetting | undefined {
  if (raw === 'zh-CN' || raw === 'zh-TW' || raw === 'en-US')
    return raw
  if (raw === 'system' || raw === 'auto')
    return 'system'
  return undefined
}

/**
 * 始终与当前连接的 AnGe-Panel 站点完全同步主题、语言与全局圆角设定。
 */
export async function syncPanelSettingsToPreferences(
  panelTheme?: string,
  panelLanguage?: string,
  panelRadius?: { globalRadiusEnabled?: boolean; globalRadiusPx?: number },
): Promise<void> {
  const prefs = await getPreferences()
  const patch: Partial<typeof prefs> = {}

  const nextTheme = normalizeThemeFromPanel(panelTheme)
  if (nextTheme && nextTheme !== prefs.theme) {
    patch.theme = nextTheme
  }

  const nextLang = normalizeLangFromPanel(panelLanguage)
  if (nextLang && nextLang !== prefs.lang) {
    patch.lang = nextLang
  }

  if (typeof panelRadius?.globalRadiusEnabled === 'boolean' && panelRadius.globalRadiusEnabled !== prefs.globalRadiusEnabled) {
    patch.globalRadiusEnabled = panelRadius.globalRadiusEnabled
  }

  if (typeof panelRadius?.globalRadiusPx === 'number' && Number.isFinite(panelRadius.globalRadiusPx)) {
    const clamped = Math.max(0, Math.min(30, Math.round(panelRadius.globalRadiusPx)))
    if (clamped !== prefs.globalRadiusPx) {
      patch.globalRadiusPx = clamped
    }
  }

  if (Object.keys(patch).length > 0) {
    await updatePreferences(patch)
  }
}

/**
 * 主动探查当前浏览器中匹配已连接 origin 的 AnGe-Panel 标签页，拉取最新主题、语言与圆角设定。
 */
export async function syncPanelSettingsFromOpenTab(origin: string): Promise<void> {
  const normalized = (origin || '').trim().replace(/\/+$/, '')
  if (!normalized)
    return
  try {
    const tabs = await chrome.tabs.query({})
    for (const tab of tabs) {
      if (typeof tab.id !== 'number' || !tab.url)
        continue
      try {
        if (new URL(tab.url).origin !== normalized)
          continue
      }
      catch {
        continue
      }
      try {
        const resp = (await chrome.tabs.sendMessage(tab.id, { type: 'ANGE_SW_PROBE' })) as
          | {
            found?: boolean
            theme?: string
            language?: string
            globalRadiusEnabled?: boolean
            globalRadiusPx?: number
          }
          | undefined
        if (resp && (resp.theme || resp.language || typeof resp.globalRadiusEnabled === 'boolean' || typeof resp.globalRadiusPx === 'number')) {
          await syncPanelSettingsToPreferences(resp.theme, resp.language, {
            globalRadiusEnabled: resp.globalRadiusEnabled,
            globalRadiusPx: resp.globalRadiusPx,
          })
          return
        }
      }
      catch {
        // ignore tab without content script
      }
    }
  }
  catch {
    // ignore
  }
}

export async function syncPanelRadiusFromServer(session: PanelSession): Promise<{
  globalRadiusEnabled: boolean
  globalRadiusPx: number
} | null> {
  const prefs = await getPreferences()
  const lang = resolveLang(prefs.lang)
  const radius = await fetchUserPanelRadius(session, lang)
  if (radius) {
    await updatePreferences({
      globalRadiusEnabled: radius.globalRadiusEnabled,
      globalRadiusPx: radius.globalRadiusPx,
    })
  }
  return radius
}

export async function handlePairCandidate(candidate: {
  origin: string
  token: string
  username?: string
  theme?: string
  language?: string
  globalRadiusEnabled?: boolean
  globalRadiusPx?: number
}): Promise<PairResult> {
  const origin = (candidate.origin || '').trim().replace(/\/+$/, '')
  const token = (candidate.token || '').trim()

  if (!isSupportedPageUrl(origin) || !token)
    return { connected: false, isNewConnection: false, switched: false, reason: 'invalid_payload' }

  const existing = await getSession()
  if (existing && existing.origin === origin && existing.token === token) {
    await syncPanelSettingsToPreferences(candidate.theme, candidate.language, {
      globalRadiusEnabled: candidate.globalRadiusEnabled,
      globalRadiusPx: candidate.globalRadiusPx,
    })
    return { connected: true, isNewConnection: false, switched: false, session: existing }
  }

  try {
    const [, user] = await Promise.all([
      verifyPanelInstance(origin),
      verifyUserSession(origin, token),
    ])

    const nextSession: PanelSession = {
      origin,
      token,
      userId: user.userId,
      username: user.username || candidate.username || `User #${user.userId}`,
      connectedAt: Date.now(),
    }

    const isNewConnection = !existing
    const switched = Boolean(existing && (existing.origin !== origin || existing.userId !== user.userId))
    await setSession(nextSession)
    await syncPanelSettingsToPreferences(candidate.theme, candidate.language, {
      globalRadiusEnabled: candidate.globalRadiusEnabled,
      globalRadiusPx: candidate.globalRadiusPx,
    })
    void syncPanelRadiusFromServer(nextSession).catch(() => {})

    return {
      connected: true,
      isNewConnection,
      switched,
      session: nextSession,
    }
  }
  catch (err) {
    const reason = err instanceof PanelApiError ? err.kind : 'verify_failed'
    return { connected: false, isNewConnection: false, switched: false, reason }
  }
}

export async function handleSessionLogout(origin: string): Promise<void> {
  const cleanOrigin = (origin || '').trim().replace(/\/+$/, '')
  const existing = await getSession()
  if (existing && existing.origin === cleanOrigin) {
    await clearSession()
  }
}

export async function probeOpenTabsForPanel(): Promise<PanelSession | null> {
  const existing = await getSession()
  if (existing)
    return existing

  let tabs: chrome.tabs.Tab[] = []
  try {
    tabs = await chrome.tabs.query({})
  }
  catch {
    return null
  }

  const lastOrigin = await getLastPanelOrigin()
  const candidates = tabs
    .filter(t => typeof t.id === 'number' && isSupportedPageUrl(t.url))
    .sort((a, b) => {
      const score = (tab: chrome.tabs.Tab) => {
        let s = 0
        if (lastOrigin && tab.url?.startsWith(lastOrigin))
          s += 10
        if ((tab.title || '').toLowerCase().includes('ange-panel'))
          s += 5
        if (tab.active)
          s += 1
        return s
      }
      return score(b) - score(a)
    })

  for (const tab of candidates) {
    if (typeof tab.id !== 'number')
      continue
    try {
      const resp = (await chrome.tabs.sendMessage(tab.id, { type: 'ANGE_SW_PROBE' })) as
        | {
          found?: boolean
          origin?: string
          token?: string
          username?: string
          theme?: string
          language?: string
          globalRadiusEnabled?: boolean
          globalRadiusPx?: number
        }
        | undefined
      if (resp?.found && resp.origin && resp.token) {
        const paired = await handlePairCandidate({
          origin: resp.origin,
          token: resp.token,
          username: resp.username,
          theme: resp.theme,
          language: resp.language,
          globalRadiusEnabled: resp.globalRadiusEnabled,
          globalRadiusPx: resp.globalRadiusPx,
        })
        if (paired.connected && paired.session) {
          try {
            await chrome.tabs.sendMessage(tab.id, {
              type: 'ANGE_SW_PAIRED_ACK',
              isNewConnection: paired.isNewConnection,
              switched: paired.switched,
            })
          }
          catch {
            // ignore
          }
          return paired.session
        }
      }
    }
    catch {
      // ignore non-panel tabs
    }
  }

  return await getSession()
}

/**
 * 扫描当前浏览器所有已打开并登录的 AnGe-Panel 标签页，用于设置页一键切换或重新连接站点。
 */
export async function listOpenPanelTabs(): Promise<DetectedPanelTab[]> {
  let tabs: chrome.tabs.Tab[] = []
  try {
    tabs = await chrome.tabs.query({})
  }
  catch {
    return []
  }

  const found: DetectedPanelTab[] = []
  const seen = new Set<string>()

  for (const tab of tabs) {
    if (typeof tab.id !== 'number' || !isSupportedPageUrl(tab.url))
      continue
    try {
      const resp = (await chrome.tabs.sendMessage(tab.id, { type: 'ANGE_SW_PROBE' })) as
        | {
          found?: boolean
          origin?: string
          token?: string
          username?: string
          theme?: string
          language?: string
          globalRadiusEnabled?: boolean
          globalRadiusPx?: number
        }
        | undefined
      if (resp?.found && resp.origin && resp.token) {
        const cleanOrigin = resp.origin.trim().replace(/\/+$/, '')
        const key = `${cleanOrigin}|${resp.token.trim()}`
        if (seen.has(key))
          continue
        seen.add(key)
        found.push({
          tabId: tab.id,
          origin: cleanOrigin,
          token: resp.token.trim(),
          username: (resp.username || '').trim(),
          theme: resp.theme,
          language: resp.language,
          globalRadiusEnabled: resp.globalRadiusEnabled,
          globalRadiusPx: resp.globalRadiusPx,
        })
      }
    }
    catch {
      // ignore non-panel tabs
    }
  }

  return found
}

/**
 * 在设置页通过面板地址 + 账号密码手动重新配置并连接 AnGe-Panel 站点。
 */
export async function connectManualPanel(params: {
  origin: string
  username: string
  password: string
  verificationId?: string
  vcode?: string
  lang: ResolvedLang
}): Promise<PanelSession> {
  const raw = (params.origin || '').trim()
  const withScheme = /^https?:\/\//i.test(raw) ? raw : `https://${raw}`
  let cleanOrigin = ''
  try {
    const parsed = new URL(withScheme)
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:')
      throw new Error('invalid')
    cleanOrigin = parsed.origin
  }
  catch {
    throw new PanelApiError('business', 'Invalid panel URL')
  }

  await verifyPanelInstance(cleanOrigin)
  const login = await loginPanelInstance(
    cleanOrigin,
    {
      username: params.username,
      password: params.password,
      verificationId: params.verificationId,
      vcode: params.vcode,
    },
    params.lang,
  )

  const nextSession: PanelSession = {
    origin: cleanOrigin,
    token: login.token,
    userId: login.userId,
    username: login.username,
    connectedAt: Date.now(),
  }

  await setSession(nextSession)
  await syncPanelRadiusFromServer(nextSession).catch(() => {})
  return nextSession
}

export async function notifyPanelTabsDataUpdated(
  origin: string,
  detail: { action: 'quick_add' | 'sync_bookmarks'; count: number },
): Promise<void> {
  try {
    const tabs = await chrome.tabs.query({})
    const normalized = origin.replace(/\/+$/, '')
    for (const tab of tabs) {
      if (typeof tab.id !== 'number' || !tab.url)
        continue
      try {
        if (new URL(tab.url).origin === normalized) {
          await chrome.tabs.sendMessage(tab.id, {
            type: 'ANGE_SW_DATA_UPDATED',
            ...detail,
          })
        }
      }
      catch {
        // ignore
      }
    }
  }
  catch {
    // ignore
  }
}
