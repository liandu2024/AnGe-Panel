export type GroupType = 'website' | 'webpage'
export type BookmarkSourceKey = 'bookmarks-bar' | 'other' | 'mobile'
export type ThemeMode = 'system' | 'light' | 'dark'
export type LangSetting = 'system' | 'zh-CN' | 'zh-TW' | 'en-US'
export type ResolvedLang = 'zh-CN' | 'zh-TW' | 'en-US'

export interface PanelSession {
  origin: string
  token: string
  userId: number
  username: string
  connectedAt: number
}

export interface DetectedPanelTab {
  tabId: number
  origin: string
  username: string
  token: string
  theme?: string
  language?: string
  globalRadiusEnabled?: boolean
  globalRadiusPx?: number
}

export interface ExtensionPreferences {
  theme: ThemeMode
  lang: LangSetting
  globalRadiusEnabled: boolean
  globalRadiusPx: number
  lastTargetType: GroupType
  lastWebsiteGroupId: number | null
  lastWebpageGroupId: number | null
  lastBookmarkSource: BookmarkSourceKey
}

/** 与后端 models/datatype/itemIcon.go ItemIconIconInfo 保持 1:1 字段对齐 */
export interface ItemIconInfo {
  itemType: 1 | 2 | 3
  src: string
  text: string
  backgroundColor: string
  scale?: number
}

export interface PanelGroup {
  id: number
  title: string
  icon: string
  description?: string
  sort: number
  groupType: GroupType
  isPrivate: boolean
}

export interface PanelItem {
  id: number
  title: string
  url: string
  urlTitle?: string
  lanUrl?: string
  description?: string
  note?: string
  openMethod: number
  sort: number
  pinned?: boolean
  itemIconGroupId: number
  icon: ItemIconInfo
}

export interface PanelGroupWithItems extends PanelGroup {
  items: PanelItem[]
}

export interface GroupsCache {
  origin: string
  website?: PanelGroupWithItems[]
  webpage?: PanelGroupWithItems[]
  updatedAt: number
}

export interface MergedBookmarkItem {
  id: string
  title: string
  url: string
  domainKey: string
  originPath: string
  isDuplicate: boolean
}

export interface MergedBookmarkFolder {
  id: string
  title: string
  isRootLoose: boolean
  items: MergedBookmarkItem[]
  mergedSubfolders: string[]
  duplicateCount: number
  newCount: number
}

export interface BookmarkSourceSnapshot {
  key: BookmarkSourceKey
  nativeTitle: string
  folders: MergedBookmarkFolder[]
  totalItems: number
}

export interface SyncImportResult {
  groups: number
  items: number
  skippedItems: number
  uploadedIcons: number
  textFallbackIcons: number
}

export interface ActiveTabSnapshot {
  tabId: number | null
  title: string
  url: string
  favIconUrl: string
  supported: boolean
}

export interface QuickAddPayload {
  targetType: GroupType
  groupId: number
  title: string
  url: string
  favIconUrl?: string
  existingItemId?: number
  existingItem?: PanelItem
}

export interface SyncFoldersPayload {
  sourceKey: BookmarkSourceKey
  folders: Array<{
    title: string
    items: Array<{
      title: string
      url: string
    }>
  }>
}

export const BRIDGE_CHANNEL = 'ange-panel-extension-bridge'
export const BRIDGE_VERSION = 1

export type RuntimeRequest =
  | {
    type: 'PAIR_CANDIDATE'
    origin: string
    token: string
    username?: string
    language?: string
    theme?: string
    globalRadiusEnabled?: boolean
    globalRadiusPx?: number
  }
  | {
    type: 'PANEL_SETTINGS_SYNC'
    origin: string
    language?: string
    theme?: string
    globalRadiusEnabled?: boolean
    globalRadiusPx?: number
  }
  | { type: 'SESSION_LOGOUT'; origin: string }
  | { type: 'GET_STATE' }
  | { type: 'PROBE_OPEN_TABS' }
  | { type: 'LIST_OPEN_PANEL_TABS' }
  | {
    type: 'SWITCH_TO_DETECTED_PANEL'
    origin: string
    token: string
    username?: string
    theme?: string
    language?: string
    globalRadiusEnabled?: boolean
    globalRadiusPx?: number
  }
  | {
    type: 'CONNECT_MANUAL_PANEL'
    origin: string
    username: string
    password: string
    verificationId?: string
    vcode?: string
  }
  | { type: 'DISCONNECT_SESSION' }
  | { type: 'FETCH_GROUPS'; groupType: GroupType; forceRefresh?: boolean }
  | { type: 'FETCH_PANEL_APPEARANCE' }
  | { type: 'FETCH_SITE_TITLE'; url: string }
  | { type: 'QUICK_ADD_ITEM'; payload: QuickAddPayload }
  | { type: 'SYNC_BOOKMARK_FOLDERS'; payload: SyncFoldersPayload }
  | { type: 'OPEN_PANEL_TAB'; origin?: string }
