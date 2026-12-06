import type {
  ExtensionPreferences,
  GroupsCache,
  PanelSession,
} from './types'

const KEY_SESSION = 'ange_panel_session'
const KEY_LAST_ORIGIN = 'ange_panel_last_origin'
const KEY_PREFS = 'ange_panel_preferences'
const KEY_GROUPS_CACHE = 'ange_panel_groups_cache'

export const DEFAULT_PREFERENCES: ExtensionPreferences = {
  theme: 'system',
  lang: 'system',
  globalRadiusEnabled: true,
  globalRadiusPx: 16,
  lastTargetType: 'website',
  lastWebsiteGroupId: null,
  lastWebpageGroupId: null,
  lastBookmarkSource: 'bookmarks-bar',
}

export async function getSession(): Promise<PanelSession | null> {
  const res = await chrome.storage.local.get(KEY_SESSION)
  const session = res[KEY_SESSION] as PanelSession | undefined
  if (!session || !session.origin || !session.token)
    return null
  return session
}

export async function setSession(session: PanelSession): Promise<void> {
  await chrome.storage.local.set({
    [KEY_SESSION]: session,
    [KEY_LAST_ORIGIN]: session.origin,
  })
}

export async function clearSession(): Promise<void> {
  await chrome.storage.local.remove([KEY_SESSION, KEY_GROUPS_CACHE])
}

export async function getLastPanelOrigin(): Promise<string> {
  const res = await chrome.storage.local.get(KEY_LAST_ORIGIN)
  return typeof res[KEY_LAST_ORIGIN] === 'string' ? res[KEY_LAST_ORIGIN] : ''
}

export async function getPreferences(): Promise<ExtensionPreferences> {
  const res = await chrome.storage.local.get(KEY_PREFS)
  return {
    ...DEFAULT_PREFERENCES,
    ...(res[KEY_PREFS] as Partial<ExtensionPreferences> | undefined),
  }
}

export async function updatePreferences(
  patch: Partial<ExtensionPreferences>,
): Promise<ExtensionPreferences> {
  const next = {
    ...(await getPreferences()),
    ...patch,
  }
  await chrome.storage.local.set({ [KEY_PREFS]: next })
  return next
}

export async function getGroupsCache(origin: string): Promise<GroupsCache | null> {
  const res = await chrome.storage.local.get(KEY_GROUPS_CACHE)
  const cache = res[KEY_GROUPS_CACHE] as GroupsCache | undefined
  if (!cache || cache.origin !== origin)
    return null
  return cache
}

export async function setGroupsCache(cache: GroupsCache): Promise<void> {
  await chrome.storage.local.set({ [KEY_GROUPS_CACHE]: cache })
}
