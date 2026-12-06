import type {
  GroupType,
  ItemIconInfo,
  PanelGroup,
  PanelGroupWithItems,
  PanelItem,
  PanelSession,
  ResolvedLang,
} from '@/shared/types'

export class PanelApiError extends Error {
  readonly kind: 'auth' | 'network' | 'business'
  readonly code?: number
  readonly data?: unknown

  constructor(kind: 'auth' | 'network' | 'business', message: string, code?: number, data?: unknown) {
    super(message)
    this.name = 'PanelApiError'
    this.kind = kind
    this.code = code
    this.data = data
  }
}

interface ApiEnvelope<T = unknown> {
  code: number
  msg?: string
  data?: T
}

const AUTH_EXPIRED_CODES = new Set([1000, 1001, 1004])

function normalizeOrigin(origin: string): string {
  return origin.replace(/\/+$/, '')
}

async function requestJson<T>(
  origin: string,
  path: string,
  options: {
    token?: string
    lang?: ResolvedLang
    body?: unknown
    timeoutMs?: number
  } = {},
): Promise<T> {
  const url = `${normalizeOrigin(origin)}${path}`
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), options.timeoutMs ?? 15000)

  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    'Accept': 'application/json',
  }
  if (options.token)
    headers.token = options.token
  if (options.lang)
    headers.lang = options.lang

  let resp: Response
  try {
    resp = await fetch(url, {
      method: 'POST',
      headers,
      body: options.body !== undefined ? JSON.stringify(options.body) : '{}',
      signal: controller.signal,
    })
  }
  catch (err) {
    throw new PanelApiError('network', err instanceof Error ? err.message : 'Network error')
  }
  finally {
    clearTimeout(timer)
  }

  if (!resp.ok) {
    if (resp.status === 401 || resp.status === 403)
      throw new PanelApiError('auth', `HTTP ${resp.status}`, resp.status)
    throw new PanelApiError('network', `HTTP ${resp.status}`, resp.status)
  }

  let json: ApiEnvelope<T>
  try {
    json = (await resp.json()) as ApiEnvelope<T>
  }
  catch {
    throw new PanelApiError('network', 'Invalid JSON response')
  }

  if (typeof json?.code !== 'number')
    throw new PanelApiError('network', 'Unexpected API payload')

  if (json.code !== 0) {
    if (AUTH_EXPIRED_CODES.has(json.code))
      throw new PanelApiError('auth', json.msg || 'Session expired', json.code, json.data)
    throw new PanelApiError('business', json.msg || `API Error (${json.code})`, json.code, json.data)
  }

  return json.data as T
}

export async function verifyPanelInstance(origin: string): Promise<{ appName: string; versionName: string }> {
  const data = await requestJson<{ appName?: string; versionName?: string; runtimeEnv?: string }>(
    origin,
    '/api/about',
    { timeoutMs: 8000 },
  )
  // 兼容新版（带 appName）与历史版本（含 versionName 与 runtimeEnv）
  const looksValid = Boolean(
    data
    && (data.appName === 'AnGe-Panel' || (typeof data.versionName === 'string' && data.versionName.trim().length > 0)),
  )
  if (!looksValid)
    throw new PanelApiError('business', 'Target host is not a valid AnGe-Panel instance')
  return {
    appName: data.appName || 'AnGe-Panel',
    versionName: data.versionName || '',
  }
}

export async function loginPanelInstance(
  origin: string,
  credentials: {
    username: string
    password: string
    verificationId?: string
    vcode?: string
  },
  lang: ResolvedLang,
): Promise<{ token: string; userId: number; username: string }> {
  const data = await requestJson<{
    id?: number
    userId?: number
    username?: string
    name?: string
    token?: string
  }>(origin, '/api/login', {
    lang,
    body: {
      username: credentials.username.trim(),
      password: credentials.password,
      ...(credentials.verificationId ? { verificationId: credentials.verificationId } : {}),
      ...(credentials.vcode ? { vcode: credentials.vcode.trim() } : {}),
    },
    timeoutMs: 12000,
  })
  const token = typeof data?.token === 'string' ? data.token.trim() : ''
  const userId = Number(data?.userId ?? data?.id ?? 0)
  if (!token || !userId)
    throw new PanelApiError('auth', 'Invalid login response')
  return {
    token,
    userId,
    username: String(data?.name || data?.username || credentials.username.trim()),
  }
}

export async function verifyUserSession(
  origin: string,
  token: string,
): Promise<{ userId: number; username: string }> {
  const data = await requestJson<{ userId?: number; id?: number; name?: string; username?: string }>(
    origin,
    '/api/user/getInfo',
    { token, timeoutMs: 8000 },
  )
  const userId = Number(data?.userId ?? data?.id ?? 0)
  if (!userId)
    throw new PanelApiError('auth', 'Invalid user session')
  return {
    userId,
    username: String(data?.name || data?.username || `User #${userId}`),
  }
}

export async function fetchGroupsWithItems(
  session: PanelSession,
  groupType: GroupType,
  lang: ResolvedLang,
): Promise<PanelGroupWithItems[]> {
  const data = await requestJson<{ list?: PanelGroupWithItems[] }>(
    session.origin,
    '/api/panel/itemIcon/getListWithGroups',
    {
      token: session.token,
      lang,
      body: { groupType },
    },
  )
  const list = Array.isArray(data?.list) ? data.list : []
  return list.map(g => ({
    ...g,
    groupType: g.groupType === 'webpage' ? 'webpage' : 'website',
    items: Array.isArray(g.items) ? g.items : [],
  }))
}

export async function createGroup(
  session: PanelSession,
  groupType: GroupType,
  title: string,
  lang: ResolvedLang,
): Promise<PanelGroup> {
  return requestJson<PanelGroup>(session.origin, '/api/panel/itemIconGroup/edit', {
    token: session.token,
    lang,
    body: {
      id: 0,
      title: title.trim().slice(0, 50),
      groupType,
      icon: groupType === 'webpage' ? 'material-symbols:web-asset' : 'lucide:folder',
      isPrivate: false,
    },
  })
}

export interface SaveItemRequest {
  id?: number
  title: string
  url: string
  itemIconGroupId: number
  icon: ItemIconInfo
  openMethod?: number
  description?: string
  note?: string
  lanUrl?: string
  pinned?: boolean
  sort?: number
}

export async function saveItemIcon(
  session: PanelSession,
  payload: SaveItemRequest,
  lang: ResolvedLang,
): Promise<PanelItem> {
  return requestJson<PanelItem>(session.origin, '/api/panel/itemIcon/edit', {
    token: session.token,
    lang,
    body: {
      id: payload.id ?? 0,
      title: payload.title.trim().slice(0, 200),
      url: payload.url,
      itemIconGroupId: payload.itemIconGroupId,
      icon: payload.icon,
      openMethod: payload.openMethod ?? 2,
      description: payload.description ?? '',
      note: payload.note ?? '',
      lanUrl: payload.lanUrl ?? '',
      pinned: payload.pinned ?? false,
      sort: payload.sort ?? 0,
    },
  })
}

export interface ImportGroupPayload {
  title: string
  icon: string
  groupType: 'website'
  isPrivate: boolean
  items: Array<{
    title: string
    url: string
    openMethod: number
    icon: ItemIconInfo
  }>
}

export async function importAppendGroups(
  session: PanelSession,
  groups: ImportGroupPayload[],
  lang: ResolvedLang,
): Promise<{ groups: number; items: number; skippedItems: number }> {
  // 按后端单批上限（200 组 / 5000 项）自动分片提交，极端大书签库也不会超限
  const MAX_GROUPS = 180
  const MAX_ITEMS = 4000
  const chunks: ImportGroupPayload[][] = []
  let curChunk: ImportGroupPayload[] = []
  let curItems = 0

  for (const g of groups) {
    if (
      curChunk.length > 0
      && (curChunk.length >= MAX_GROUPS || curItems + g.items.length > MAX_ITEMS)
    ) {
      chunks.push(curChunk)
      curChunk = []
      curItems = 0
    }
    curChunk.push(g)
    curItems += g.items.length
  }
  if (curChunk.length > 0)
    chunks.push(curChunk)

  let totalGroups = 0
  let totalItems = 0
  let totalSkipped = 0

  for (const batch of chunks) {
    const res = await requestJson<{ groups?: number; items?: number; skippedItems?: number }>(
      session.origin,
      '/api/panel/itemIcon/importAppend',
      {
        token: session.token,
        lang,
        body: { groups: batch },
        timeoutMs: 30000,
      },
    )
    totalGroups += Number(res?.groups ?? 0)
    totalItems += Number(res?.items ?? 0)
    totalSkipped += Number(res?.skippedItems ?? 0)
  }

  return {
    groups: totalGroups,
    items: totalItems,
    skippedItems: totalSkipped,
  }
}

export async function fetchUserPanelRadius(
  session: PanelSession,
  lang: ResolvedLang,
): Promise<{ globalRadiusEnabled: boolean; globalRadiusPx: number } | null> {
  try {
    const data = await requestJson<{
      panel?: { globalRadiusEnabled?: boolean; globalRadiusPx?: number }
    }>(session.origin, '/api/panel/userConfig/get', {
      token: session.token,
      lang,
      timeoutMs: 6000,
    })
    const panel = data?.panel
    if (!panel || typeof panel !== 'object')
      return null
    const enabled = typeof panel.globalRadiusEnabled === 'boolean' ? panel.globalRadiusEnabled : true
    const rawPx = Number(panel.globalRadiusPx)
    const px = Number.isFinite(rawPx) ? Math.max(0, Math.min(30, Math.round(rawPx))) : 16
    return { globalRadiusEnabled: enabled, globalRadiusPx: px }
  }
  catch (err) {
    if (err instanceof PanelApiError && err.kind === 'auth')
      throw err
    return null
  }
}

export async function fetchSiteFaviconServer(
  session: PanelSession,
  targetUrl: string,
  lang: ResolvedLang,
): Promise<{ iconUrl: string; pageTitle: string } | null> {
  try {
    const data = await requestJson<{ iconUrl?: string; pageTitle?: string }>(
      session.origin,
      '/api/panel/itemIcon/getSiteFavicon',
      {
        token: session.token,
        lang,
        body: { url: targetUrl },
        timeoutMs: 6000,
      },
    )
    if (data?.iconUrl) {
      return {
        iconUrl: data.iconUrl,
        pageTitle: data.pageTitle || '',
      }
    }
    return null
  }
  catch (err) {
    if (err instanceof PanelApiError && err.kind === 'auth')
      throw err
    return null
  }
}

export async function uploadSingleIconBlob(
  session: PanelSession,
  blob: Blob,
  filename: string,
  lang: ResolvedLang,
): Promise<string | null> {
  const form = new FormData()
  form.append('imgfile', blob, filename)

  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), 10000)
  try {
    const resp = await fetch(
      `${normalizeOrigin(session.origin)}/api/file/uploadImg?fileType=icon`,
      {
        method: 'POST',
        headers: {
          token: session.token,
          lang,
        },
        body: form,
        signal: controller.signal,
      },
    )
    if (!resp.ok)
      return null
    const json = (await resp.json()) as ApiEnvelope<{ imageUrl?: string }>
    if (json.code === 0 && json.data?.imageUrl)
      return json.data.imageUrl
    if (AUTH_EXPIRED_CODES.has(json.code))
      throw new PanelApiError('auth', json.msg || 'Session expired', json.code)
    return null
  }
  catch (err) {
    if (err instanceof PanelApiError && err.kind === 'auth')
      throw err
    return null
  }
  finally {
    clearTimeout(timer)
  }
}

export async function uploadBatchIconBlobs(
  session: PanelSession,
  entries: Array<{ key: string; blob: Blob; filename: string }>,
  lang: ResolvedLang,
): Promise<Map<string, string>> {
  const uploaded = new Map<string, string>()
  const BATCH_SIZE = 20

  for (let i = 0; i < entries.length; i += BATCH_SIZE) {
    const slice = entries.slice(i, i + BATCH_SIZE)
    const form = new FormData()
    const fileToKey = new Map<string, string>()
    for (const item of slice) {
      form.append('files[]', item.blob, item.filename)
      fileToKey.set(item.filename, item.key)
    }

    const controller = new AbortController()
    const timer = setTimeout(() => controller.abort(), 15000)
    try {
      const resp = await fetch(
        `${normalizeOrigin(session.origin)}/api/file/uploadFiles?fileType=icon`,
        {
          method: 'POST',
          headers: {
            token: session.token,
            lang,
          },
          body: form,
          signal: controller.signal,
        },
      )
      if (!resp.ok)
        continue
      const json = (await resp.json()) as ApiEnvelope<{ succMap?: Record<string, string> }>
      if (AUTH_EXPIRED_CODES.has(json.code))
        throw new PanelApiError('auth', json.msg || 'Session expired', json.code)
      if (json.code === 0 && json.data?.succMap) {
        for (const [fname, urlPath] of Object.entries(json.data.succMap)) {
          const origKey = fileToKey.get(fname)
          if (origKey && urlPath)
            uploaded.set(origKey, urlPath)
        }
      }
    }
    catch (err) {
      if (err instanceof PanelApiError && err.kind === 'auth')
        throw err
    }
    finally {
      clearTimeout(timer)
    }
  }

  return uploaded
}
