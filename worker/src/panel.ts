import { strFromU8, strToU8, unzipSync, zipSync } from 'fflate'
import { createHash } from 'node:crypto'
import type { AppVariables, Env } from './env'
import { VERSION_NAME } from './env'
import { asNumber, errorByCode, errorCode, errorMsg, errorParam, ok, okList, readJson } from './http'
import { publicMode, requireLogin } from './middleware'

type AppHono = import('hono').Hono<{ Bindings: Env, Variables: AppVariables }>

interface IconInfo {
  itemType?: number
  src?: string
  text?: string
  backgroundColor?: string
  scale?: number
}

interface ExtraLink {
  title?: string
  url?: string
}

function nowIso() {
  return new Date().toISOString()
}

function clip(value: string, max: number) {
  return Array.from(value).slice(0, max).join('')
}

function sanitizeUrl(raw: unknown) {
  const cleaned = String(raw ?? '').replace(/[\u0000-\u0020\u007f]/g, '').trim()
  if (!cleaned)
    return { ok: true as const, url: '' }
  if (cleaned.startsWith('/')) {
    if (cleaned.startsWith('//') || cleaned.startsWith('/\\'))
      return { ok: false as const, url: '' }
    return { ok: true as const, url: clip(cleaned, 1000) }
  }
  try {
    const parsed = new URL(cleaned)
    if ((parsed.protocol === 'http:' || parsed.protocol === 'https:') && parsed.host)
      return { ok: true as const, url: clip(cleaned, 1000) }
  }
  catch {
    return { ok: false as const, url: '' }
  }
  return { ok: false as const, url: '' }
}

function safeIconSrc(src: string) {
  const value = src.trim()
  if (!value)
    return true
  if ([...value].some(ch => ch.charCodeAt(0) <= 0x20 || ch.charCodeAt(0) === 0x7f))
    return false
  const lower = value.toLowerCase()
  if (lower.startsWith('data:image/svg+xml') && (lower.includes('<script') || value.length > 65000))
    return false
  if (lower.startsWith('data:image/') && value.length <= 65000)
    return true
  if (value.length > 2048)
    return false
  return sanitizeUrl(value).ok
}

function normalizeIcon(raw: unknown): IconInfo {
  const icon = (raw && typeof raw === 'object' ? raw : {}) as IconInfo
  const itemType = asNumber(icon.itemType)
  const next: IconInfo = {
    itemType,
    src: String(icon.src ?? '').trim(),
    text: String(icon.text ?? '').trim(),
    backgroundColor: String(icon.backgroundColor ?? '').trim(),
  }
  if (itemType === 1)
    next.src = ''
  if (itemType === 2)
    next.text = ''
  if (icon.scale)
    next.scale = Math.max(-20, Math.min(20, asNumber(icon.scale)))
  return next
}

function mapGroup(row: Record<string, unknown>) {
  return {
    id: asNumber(row.id),
    createTime: String(row.created_at ?? ''),
    updateTime: String(row.updated_at ?? ''),
    icon: String(row.icon ?? ''),
    title: String(row.title ?? ''),
    description: String(row.description ?? ''),
    sort: asNumber(row.sort),
    groupType: String(row.group_type || 'website'),
    isPrivate: asNumber(row.is_private) === 1,
    userId: asNumber(row.user_id),
  }
}

function mapItem(row: Record<string, unknown>) {
  let icon: IconInfo = { itemType: 0, src: '', text: '', backgroundColor: '' }
  if (row.icon_json) {
    try {
      icon = normalizeIcon(JSON.parse(String(row.icon_json)))
    }
    catch {
      icon = { itemType: 0, src: '', text: '', backgroundColor: '' }
    }
  }
  let extraLinks: ExtraLink[] = []
  if (row.extra_links_json) {
    try {
      const parsed = JSON.parse(String(row.extra_links_json))
      if (Array.isArray(parsed))
        extraLinks = parsed
    }
    catch {
      extraLinks = []
    }
  }
  if (extraLinks.length === 0 && String(row.lan_url ?? '').trim())
    extraLinks = [{ title: '内网链接', url: String(row.lan_url) }]
  return {
    id: asNumber(row.id),
    createTime: String(row.created_at ?? ''),
    updateTime: String(row.updated_at ?? ''),
    title: String(row.title ?? ''),
    url: String(row.url ?? ''),
    urlTitle: String(row.url_title ?? ''),
    lanUrl: String(row.lan_url ?? ''),
    extraLinks,
    description: String(row.description ?? ''),
    note: String(row.note ?? ''),
    openMethod: asNumber(row.open_method),
    sort: asNumber(row.sort),
    pinned: asNumber(row.pinned) === 1,
    itemIconGroupId: asNumber(row.item_icon_group_id),
    userId: asNumber(row.user_id),
    icon,
  }
}

async function ownedGroup(env: Env, userId: number, groupId: number) {
  return env.DB.prepare(
    'SELECT id FROM item_icon_group WHERE id = ? AND user_id = ? AND deleted_at IS NULL',
  ).bind(groupId, userId).first<{ id: number }>()
}

async function queryGroups(env: Env, userId: number, groupType: string, onlyPublic: boolean) {
  const params: unknown[] = [userId]
  let sql = 'SELECT * FROM item_icon_group WHERE user_id = ? AND deleted_at IS NULL'
  if (groupType) {
    sql += ' AND group_type = ?'
    params.push(groupType === 'webpage' ? 'webpage' : 'website')
  }
  if (onlyPublic)
    sql += ' AND (is_private = 0 OR is_private IS NULL)'
  sql += ' ORDER BY sort ASC, created_at ASC'
  const rows = await env.DB.prepare(sql).bind(...params).all<Record<string, unknown>>()
  return (rows.results ?? []).map(mapGroup)
}

async function ensureGroups(env: Env, userId: number, rawGroupType: string, readOnly: boolean) {
  await env.DB.prepare(
    `UPDATE item_icon_group SET group_type = 'website' WHERE user_id = ? AND deleted_at IS NULL AND (group_type = '' OR group_type IS NULL)`,
  ).bind(userId).run()
  const existing = await queryGroups(env, userId, rawGroupType, readOnly)
  if (existing.length > 0 || readOnly)
    return existing
  const stamp = nowIso()
  const type = rawGroupType.trim() ? (rawGroupType.trim().toLowerCase() === 'webpage' ? 'webpage' : 'website') : ''
  const insert = async (title: string, icon: string, groupType: string, sort: number) => {
    await env.DB.prepare(
      `INSERT INTO item_icon_group (created_at, updated_at, icon, title, description, sort, group_type, is_private, user_id)
       VALUES (?, ?, ?, ?, '', ?, ?, 0, ?)`,
    ).bind(stamp, stamp, icon, title, sort, groupType, userId).run()
  }
  if (!type) {
    await insert('网站', 'material-symbols:language', 'website', 1)
    await insert('网页', 'material-symbols:web-asset', 'webpage', 1)
  }
  else {
    await insert(type === 'webpage' ? '网页' : '网站', type === 'webpage' ? 'material-symbols:web-asset' : 'material-symbols:language', type, 1)
  }
  return queryGroups(env, userId, rawGroupType, false)
}

function prepareLinks(body: Record<string, unknown>, lanUrl: string) {
  const raw = Array.isArray(body.extraLinks) ? body.extraLinks as ExtraLink[] : []
  const source = raw.length > 0 ? raw : (lanUrl ? [{ title: '内网链接', url: lanUrl }] : [])
  const cleaned: ExtraLink[] = []
  for (const link of source) {
    const url = sanitizeUrl(link?.url)
    if (!String(link?.url ?? '').trim())
      continue
    if (!url.ok)
      return { ok: false as const, message: 'URL scheme must be http or https' }
    if (cleaned.length >= 20)
      return { ok: false as const, message: 'Too many extra links (max 20)' }
    cleaned.push({ title: clip(String(link?.title ?? '').trim(), 30), url: url.url })
  }
  return { ok: true as const, links: cleaned, lanUrl: cleaned[0]?.url ?? '' }
}

const ITEM_INSERT_SQL = `INSERT INTO item_icon (created_at, updated_at, icon_json, title, url, url_title, lan_url, extra_links_json, description, note, open_method, sort, pinned, item_icon_group_id, user_id)
     VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

function itemInsertParams(userId: number, groupId: number, body: Record<string, unknown>, sortFallback: number) {
  const url = sanitizeUrl(body.url)
  if (!url.ok)
    return { ok: false as const, message: 'URL scheme must be http or https' }
  const links = prepareLinks(body, sanitizeUrl(body.lanUrl).ok ? sanitizeUrl(body.lanUrl).url : '')
  if (!links.ok)
    return links
  const icon = normalizeIcon(body.icon)
  if (!safeIconSrc(icon.src || ''))
    return { ok: false as const, message: 'Invalid icon src URL' }
  const iconJson = JSON.stringify(icon)
  if (iconJson.length > 65000)
    return { ok: false as const, message: 'Icon configuration is too large' }
  const stamp = nowIso()
  const sort = asNumber(body.sort) || sortFallback
  return {
    ok: true as const,
    params: [
      stamp,
      stamp,
      iconJson,
      clip(String(body.title ?? '').trim(), 200),
      url.url,
      clip(String(body.urlTitle ?? '').trim(), 30),
      links.lanUrl,
      JSON.stringify(links.links),
      clip(String(body.description ?? '').trim(), 1000),
      clip(String(body.note ?? ''), 4000),
      asNumber(body.openMethod) || 2,
      sort,
      body.pinned ? 1 : 0,
      groupId,
      userId,
    ],
  }
}

async function insertItem(env: Env, userId: number, groupId: number, body: Record<string, unknown>, sortFallback: number) {
  const prepared = itemInsertParams(userId, groupId, body, sortFallback)
  if (!prepared.ok)
    return prepared
  const inserted = await env.DB.prepare(ITEM_INSERT_SQL).bind(...prepared.params).run()
  const row = await env.DB.prepare('SELECT * FROM item_icon WHERE id = ?').bind(inserted.meta?.last_row_id ?? 0).first<Record<string, unknown>>()
  return { ok: true as const, item: row ? mapItem(row) : null }
}

async function runBatch(env: Env, statements: ReturnType<ReturnType<Env['DB']['prepare']>['bind']>[]) {
  if (statements.length === 0)
    return []
  return env.DB.batch(statements)
}

async function replaceGroups(env: Env, userId: number, groups: Array<Record<string, unknown>>, mode: 'append' | 'overwrite') {
  const planned: Array<{ params: unknown[], items: unknown[][] }> = []
  let skipped = 0
  let itemTotal = 0
  for (const group of groups) {
    const title = String(group.title ?? '').trim()
    const rawItems = (Array.isArray(group.items) ? group.items : Array.isArray(group.children) ? group.children : []) as Record<string, unknown>[]
    if (!title) {
      skipped += rawItems.length
      continue
    }
    const stamp = nowIso()
    const groupType = String(group.groupType ?? '').toLowerCase() === 'webpage' ? 'webpage' : 'website'
    const itemParams: unknown[][] = []
    let index = 0
    for (const item of rawItems) {
      index++
      itemTotal++
      const prepared = itemInsertParams(userId, 0, item, index)
      if (!prepared.ok) {
        skipped++
        continue
      }
      itemParams.push(prepared.params)
    }
    planned.push({
      params: [stamp, stamp, String(group.icon ?? ''), clip(title, 50), clip(String(group.description ?? ''), 1000), asNumber(group.sort) || 9999, groupType, group.isPrivate ? 1 : 0, userId],
      items: itemParams,
    })
  }
  if (planned.length + itemTotal > 1000)
    return { groups: 0, items: 0, skippedItems: skipped, error: '单次导入最多 1000 个分组和图标，请拆开后再导入' }
  if (mode === 'overwrite') {
    const stamp = nowIso()
    await env.DB.prepare('UPDATE item_icon SET deleted_at = ? WHERE user_id = ? AND deleted_at IS NULL').bind(stamp, userId).run()
    await env.DB.prepare('UPDATE item_icon_group SET deleted_at = ? WHERE user_id = ? AND deleted_at IS NULL').bind(stamp, userId).run()
  }
  if (planned.length === 0)
    return { groups: 0, items: 0, skippedItems: skipped }
  const groupResults = await runBatch(env, planned.map(group => env.DB.prepare(
    `INSERT INTO item_icon_group (created_at, updated_at, icon, title, description, sort, group_type, is_private, user_id)
     VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
  ).bind(...group.params)))
  const itemStatements = []
  for (let index = 0; index < planned.length; index++) {
    const groupId = asNumber(groupResults[index]?.meta?.last_row_id)
    for (const params of planned[index].items) {
      params[13] = groupId
      itemStatements.push(env.DB.prepare(ITEM_INSERT_SQL).bind(...params))
    }
  }
  if (itemStatements.length > 0)
    await runBatch(env, itemStatements)
  return { groups: planned.length, items: itemStatements.length, skippedItems: skipped }
}

function manifestFromRows(groups: ReturnType<typeof mapGroup>[], items: ReturnType<typeof mapItem>[], userConfig: { panel?: unknown, searchEngine?: unknown } | null) {
  const byGroup = new Map<number, ReturnType<typeof mapItem>[]>()
  for (const item of items) {
    const list = byGroup.get(item.itemIconGroupId) ?? []
    list.push(item)
    byGroup.set(item.itemIconGroupId, list)
  }
  const icons = groups.map(group => ({
    title: group.title,
    icon: group.icon,
    description: group.description,
    sort: group.sort,
    groupType: group.groupType,
    isPrivate: group.isPrivate,
    children: (byGroup.get(group.id) ?? []).map(item => ({
      icon: item.icon,
      sort: item.sort,
      title: item.title,
      url: item.url,
      urlTitle: item.urlTitle,
      lanUrl: item.lanUrl,
      extraLinks: item.extraLinks,
      description: item.description,
      note: item.note,
      openMethod: item.openMethod,
      pinned: item.pinned,
    })),
  }))
  const manifest: Record<string, unknown> = {
    version: 2,
    format: 'ange-panel-backup',
    appName: 'AnGe-Panel',
    exportTime: nowIso(),
    appVersion: VERSION_NAME,
    icons,
    userConfig: userConfig ?? undefined,
    files: [],
  }
  const md5 = createHash('md5').update(JSON.stringify({ ...manifest, md5: undefined })).digest('hex')
  manifest.md5 = md5
  return manifest
}

async function loadUserBundle(env: Env, userId: number) {
  const groups = await queryGroups(env, userId, '', false)
  const items = await env.DB.prepare(
    'SELECT * FROM item_icon WHERE user_id = ? AND deleted_at IS NULL ORDER BY sort ASC, id ASC',
  ).bind(userId).all<Record<string, unknown>>()
  const cfg = await env.DB.prepare('SELECT panel_json, search_engine_json FROM user_config WHERE user_id = ?').bind(userId).first<{ panel_json: string, search_engine_json: string }>()
  let userConfig: { panel?: unknown, searchEngine?: unknown } | null = null
  if (cfg) {
    userConfig = {}
    if (cfg.panel_json)
      userConfig.panel = JSON.parse(cfg.panel_json)
    if (cfg.search_engine_json)
      userConfig.searchEngine = JSON.parse(cfg.search_engine_json)
  }
  return manifestFromRows(groups, (items.results ?? []).map(mapItem), userConfig)
}

async function applyManifest(env: Env, userId: number, manifest: Record<string, unknown>, mode: 'append' | 'overwrite', importIcons: boolean, importStyle: boolean) {
  const icons = Array.isArray(manifest.icons) ? manifest.icons as Record<string, unknown>[] : []
  let stats: { groups: number, items: number, skippedItems: number, error?: string } = { groups: 0, items: 0, skippedItems: 0 }
  if (importIcons) {
    stats = await replaceGroups(env, userId, icons, mode)
    if (stats.error)
      return { ...stats, files: 0, styleRestored: false }
  }
  let styleRestored = false
  const userConfig = manifest.userConfig as { panel?: Record<string, unknown>, searchEngine?: Record<string, unknown> } | undefined
  if (importStyle && userConfig) {
    const current = await env.DB.prepare('SELECT user_id, panel_json, search_engine_json FROM user_config WHERE user_id = ?').bind(userId).first<{ panel_json: string, search_engine_json: string }>()
    const panelJson = userConfig.panel ? JSON.stringify(userConfig.panel) : (current?.panel_json || '{}')
    const searchJson = userConfig.searchEngine ? JSON.stringify(userConfig.searchEngine) : (current?.search_engine_json || '{}')
    if (!current) {
      await env.DB.prepare('INSERT INTO user_config (user_id, panel_json, search_engine_json) VALUES (?, ?, ?)').bind(userId, panelJson, searchJson).run()
    }
    else {
      await env.DB.prepare('UPDATE user_config SET panel_json = ?, search_engine_json = ? WHERE user_id = ?').bind(panelJson, searchJson, userId).run()
    }
    styleRestored = true
  }
  return { ...stats, files: 0, styleRestored }
}

function parseBackupBytes(bytes: Uint8Array, filename: string) {
  if (bytes.length >= 2 && bytes[0] === 0x50 && bytes[1] === 0x4B) {
    const entries = unzipSync(bytes)
    const raw = entries['backup.json'] || Object.entries(entries).find(([name]) => name.endsWith('.json') && !name.includes('/'))?.[1]
    if (!raw)
      throw new Error('Backup archive does not contain backup.json')
    return JSON.parse(strFromU8(raw)) as Record<string, unknown>
  }
  const asText = new TextDecoder().decode(bytes).trim()
  if (filename.toLowerCase().endsWith('.json') || asText.startsWith('{'))
    return JSON.parse(asText) as Record<string, unknown>
  throw new Error('Invalid ZIP backup archive')
}

export function registerPanelRoutes(app: AppHono) {
  app.post('/api/panel/itemIconGroup/edit', requireLogin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const title = String(body.title ?? '').trim()
    if (!title)
      return errorParam(c, 'Title is mandatory')
    const userId = c.get('user').id
    const id = asNumber(body.id)
    if (id) {
      const existing = await c.env.DB.prepare(
        'SELECT * FROM item_icon_group WHERE id = ? AND user_id = ? AND deleted_at IS NULL',
      ).bind(id, userId).first<Record<string, unknown>>()
      if (!existing)
        return errorByCode(c, -1)
      const groupType = String(body.groupType ?? '').trim()
      await c.env.DB.prepare(
        `UPDATE item_icon_group SET icon = ?, title = ?, description = ?, updated_at = ?
         ${groupType ? ', group_type = ?' : ''} ${asNumber(body.sort) ? ', sort = ?' : ''} ${body.isPrivate !== undefined ? ', is_private = ?' : ''}
         WHERE id = ? AND user_id = ?`,
      ).bind(
        String(body.icon ?? ''),
        clip(title, 50),
        clip(String(body.description ?? ''), 1000),
        nowIso(),
        ...(groupType ? [groupType.toLowerCase() === 'webpage' ? 'webpage' : 'website'] : []),
        ...(asNumber(body.sort) ? [asNumber(body.sort)] : []),
        ...(body.isPrivate !== undefined ? [body.isPrivate ? 1 : 0] : []),
        id,
        userId,
      ).run()
      const updated = await c.env.DB.prepare('SELECT * FROM item_icon_group WHERE id = ?').bind(id).first<Record<string, unknown>>()
      return ok(c, updated ? mapGroup(updated) : {})
    }
    const stamp = nowIso()
    const groupType = String(body.groupType ?? '').trim().toLowerCase() === 'webpage' ? 'webpage' : 'website'
    const sort = asNumber(body.sort) || 9999
    const inserted = await c.env.DB.prepare(
      `INSERT INTO item_icon_group (created_at, updated_at, icon, title, description, sort, group_type, is_private, user_id)
       VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
    ).bind(stamp, stamp, String(body.icon ?? ''), clip(title, 50), clip(String(body.description ?? ''), 1000), sort, groupType, body.isPrivate ? 1 : 0, userId).run()
    const created = await c.env.DB.prepare('SELECT * FROM item_icon_group WHERE id = ?').bind(inserted.meta?.last_row_id ?? 0).first<Record<string, unknown>>()
    return ok(c, created ? mapGroup(created) : {})
  })

  app.post('/api/panel/itemIconGroup/getList', publicMode, async (c) => {
    const body = await readJson(c) ?? {}
    const readOnly = c.get('visitMode') === 1
    const groups = await ensureGroups(c.env, c.get('user').id, String(body.groupType ?? ''), readOnly)
    return okList(c, groups, 0)
  })

  app.post('/api/panel/itemIconGroup/deletes', requireLogin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const ids = [...new Set((Array.isArray(body.ids) ? body.ids : []).map(asNumber).filter(id => id > 0))]
    if (ids.length === 0)
      return ok(c)
    const userId = c.get('user').id
    const total = await c.env.DB.prepare('SELECT COUNT(*) AS n FROM item_icon_group WHERE user_id = ? AND deleted_at IS NULL').bind(userId).first<{ n: number }>()
    const marks = ids.map(() => '?').join(', ')
    const match = await c.env.DB.prepare(
      `SELECT COUNT(*) AS n FROM item_icon_group WHERE user_id = ? AND deleted_at IS NULL AND id IN (${marks})`,
    ).bind(userId, ...ids).first<{ n: number }>()
    if (asNumber(total?.n) - asNumber(match?.n) < 1)
      return errorCode(c, 1201, 'At least one must be retained')
    const stamp = nowIso()
    await c.env.DB.prepare(`UPDATE item_icon_group SET deleted_at = ? WHERE user_id = ? AND id IN (${marks})`).bind(stamp, userId, ...ids).run()
    await c.env.DB.prepare(`UPDATE item_icon SET deleted_at = ? WHERE user_id = ? AND item_icon_group_id IN (${marks}) AND deleted_at IS NULL`).bind(stamp, userId, ...ids).run()
    return ok(c)
  })

  app.post('/api/panel/itemIconGroup/saveSort', requireLogin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const items = Array.isArray(body.sortItems) ? body.sortItems as Array<{ id?: number, sort?: number }> : []
    if (items.length > 500)
      return errorParam(c, 'Too many sort items (max 500)')
    const now = nowIso()
    const userId = c.get('user').id
    await runBatch(c.env, items.map(item => c.env.DB.prepare(
      'UPDATE item_icon_group SET sort = ?, updated_at = ? WHERE user_id = ? AND id = ?',
    ).bind(asNumber(item.sort), now, userId, asNumber(item.id))))
    return ok(c)
  })

  app.post('/api/panel/itemIcon/edit', requireLogin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const groupId = asNumber(body.itemIconGroupId)
    if (!groupId)
      return errorParam(c, 'Group is mandatory')
    const userId = c.get('user').id
    if (!await ownedGroup(c.env, userId, groupId))
      return errorCode(c, 1005, '')
    const url = sanitizeUrl(body.url)
    if (!url.ok)
      return errorParam(c, 'URL scheme must be http or https')
    if (url.url) {
      const dup = await c.env.DB.prepare(
        `SELECT title FROM item_icon WHERE url = ? AND user_id = ? AND deleted_at IS NULL ${asNumber(body.id) ? 'AND id != ?' : ''} LIMIT 1`,
      ).bind(...(asNumber(body.id) ? [url.url, userId, asNumber(body.id)] : [url.url, userId])).first<{ title: string }>()
      if (dup)
        return errorMsg(c, `已有重复链接：[${dup.title}]，请修改！`)
    }
    if (asNumber(body.id)) {
      const owned = await c.env.DB.prepare('SELECT id FROM item_icon WHERE id = ? AND user_id = ? AND deleted_at IS NULL').bind(asNumber(body.id), userId).first()
      if (!owned)
        return errorByCode(c, -1)
      const links = prepareLinks(body, '')
      if (!links.ok)
        return errorParam(c, links.message)
      const icon = normalizeIcon(body.icon)
      if (!safeIconSrc(icon.src || ''))
        return errorParam(c, 'Invalid icon src URL')
      await c.env.DB.prepare(
        `UPDATE item_icon SET icon_json = ?, title = ?, url = ?, url_title = ?, lan_url = ?, extra_links_json = ?, description = ?, note = ?, open_method = ?, item_icon_group_id = ?, pinned = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
      ).bind(JSON.stringify(icon), clip(String(body.title ?? '').trim(), 200), url.url, clip(String(body.urlTitle ?? '').trim(), 30), links.lanUrl, JSON.stringify(links.links), clip(String(body.description ?? '').trim(), 1000), clip(String(body.note ?? ''), 4000), asNumber(body.openMethod), groupId, body.pinned ? 1 : 0, nowIso(), asNumber(body.id), userId).run()
      const row = await c.env.DB.prepare('SELECT * FROM item_icon WHERE id = ?').bind(asNumber(body.id)).first<Record<string, unknown>>()
      return ok(c, row ? mapItem(row) : {})
    }
    const saved = await insertItem(c.env, userId, groupId, body, 9999)
    if (!saved.ok)
      return errorParam(c, saved.message)
    return ok(c, saved.item)
  })

  app.post('/api/panel/itemIcon/addMultiple', requireLogin, async (c) => {
    let body: unknown
    try {
      body = await c.req.json()
    }
    catch {
      return errorParam(c, 'invalid JSON')
    }
    if (!Array.isArray(body))
      return errorParam(c, 'invalid JSON')
    if (body.length > 100)
      return errorParam(c, 'Too many items in one batch (max 100)')
    const userId = c.get('user').id
    const pending: unknown[][] = []
    const groupIds: number[] = []
    let index = 0
    for (const raw of body) {
      index++
      const item = raw as Record<string, unknown>
      const groupId = asNumber(item.itemIconGroupId)
      if (!groupId)
        return errorParam(c, `Item #${index}: group is mandatory`)
      const prepared = itemInsertParams(userId, groupId, item, index)
      if (!prepared.ok)
        return errorParam(c, `Item #${index}: ${prepared.message}`)
      pending.push(prepared.params)
      groupIds.push(groupId)
    }
    const uniqueGroups = [...new Set(groupIds)]
    const allowed = new Set<number>()
    for (let offset = 0; offset < uniqueGroups.length; offset += 80) {
      const slice = uniqueGroups.slice(offset, offset + 80)
      const marks = slice.map(() => '?').join(', ')
      const rows = await c.env.DB.prepare(
        `SELECT id FROM item_icon_group WHERE user_id = ? AND deleted_at IS NULL AND id IN (${marks})`,
      ).bind(userId, ...slice).all<{ id: number }>()
      for (const row of rows.results ?? [])
        allowed.add(asNumber(row.id))
    }
    if (groupIds.some(id => !allowed.has(id)))
      return errorCode(c, 1005, '')
    const inserted = await runBatch(c.env, pending.map(params => c.env.DB.prepare(ITEM_INSERT_SQL).bind(...params)))
    const ids = inserted.map(row => asNumber(row.meta?.last_row_id)).filter(id => id > 0)
    if (ids.length === 0)
      return ok(c, [])
    const marks = ids.map(() => '?').join(', ')
    const rows = await c.env.DB.prepare(`SELECT * FROM item_icon WHERE id IN (${marks})`).bind(...ids).all<Record<string, unknown>>()
    const byId = new Map((rows.results ?? []).map(row => [asNumber(row.id), mapItem(row)]))
    return ok(c, ids.map(id => byId.get(id) ?? null))
  })

  app.post('/api/panel/itemIcon/getListByGroupId', publicMode, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const groupId = asNumber(body.itemIconGroupId)
    const userId = c.get('user').id
    if (c.get('visitMode') === 1) {
      const visible = await c.env.DB.prepare(
        'SELECT id FROM item_icon_group WHERE id = ? AND user_id = ? AND deleted_at IS NULL AND (is_private = 0 OR is_private IS NULL)',
      ).bind(groupId, userId).first()
      if (!visible)
        return okList(c, [], 0)
    }
    const rows = await c.env.DB.prepare(
      'SELECT * FROM item_icon WHERE item_icon_group_id = ? AND user_id = ? AND deleted_at IS NULL ORDER BY pinned DESC, sort ASC, created_at DESC',
    ).bind(groupId, userId).all<Record<string, unknown>>()
    return okList(c, (rows.results ?? []).map(mapItem), 0)
  })

  app.post('/api/panel/itemIcon/getListWithGroups', publicMode, async (c) => {
    const body = await readJson(c) ?? {}
    const readOnly = c.get('visitMode') === 1
    const groups = await ensureGroups(c.env, c.get('user').id, String(body.groupType ?? ''), readOnly)
    const result = []
    for (const group of groups) {
      const rows = await c.env.DB.prepare(
        'SELECT * FROM item_icon WHERE item_icon_group_id = ? AND user_id = ? AND deleted_at IS NULL ORDER BY pinned DESC, sort ASC, created_at DESC',
      ).bind(group.id, c.get('user').id).all<Record<string, unknown>>()
      result.push({ ...group, items: (rows.results ?? []).map(mapItem) })
    }
    return okList(c, result, result.length)
  })

  app.post('/api/panel/itemIcon/deletes', requireLogin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const ids = (Array.isArray(body.ids) ? body.ids : []).map(asNumber).filter(id => id > 0)
    if (ids.length === 0)
      return ok(c)
    const marks = ids.map(() => '?').join(', ')
    await c.env.DB.prepare(
      `UPDATE item_icon SET deleted_at = ? WHERE user_id = ? AND id IN (${marks})`,
    ).bind(nowIso(), c.get('user').id, ...ids).run()
    return ok(c)
  })

  app.post('/api/panel/itemIcon/saveSort', requireLogin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const groupId = asNumber(body.itemIconGroupId)
    if (!groupId)
      return errorParam(c, 'Group is mandatory')
    const items = Array.isArray(body.sortItems) ? body.sortItems as Array<{ id?: number, sort?: number }> : []
    if (items.length > 500)
      return errorParam(c, 'Too many sort items (max 500)')
    if (!await ownedGroup(c.env, c.get('user').id, groupId))
      return errorCode(c, 1005, '')
    const now = nowIso()
    const userId = c.get('user').id
    await runBatch(c.env, items.map(item => c.env.DB.prepare(
      'UPDATE item_icon SET item_icon_group_id = ?, sort = ?, updated_at = ? WHERE user_id = ? AND id = ?',
    ).bind(groupId, asNumber(item.sort), now, userId, asNumber(item.id))))
    return ok(c)
  })

  app.post('/api/panel/itemIcon/saveSortBatch', requireLogin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const groups = Array.isArray(body.groups) ? body.groups as Array<Record<string, unknown>> : []
    if (groups.length === 0)
      return ok(c)
    if (groups.length > 20)
      return errorParam(c, 'Too many groups in one batch')
    const now = nowIso()
    const userId = c.get('user').id
    const statements = []
    let itemCount = 0
    for (const group of groups) {
      const groupId = asNumber(group.itemIconGroupId)
      if (!groupId || !await ownedGroup(c.env, userId, groupId))
        return errorCode(c, 1005, '')
      const items = Array.isArray(group.sortItems) ? group.sortItems as Array<{ id?: number, sort?: number }> : []
      itemCount += items.length
      if (itemCount > 500)
        return errorParam(c, 'Too many sort items (max 500)')
      for (const item of items) {
        statements.push(c.env.DB.prepare(
          'UPDATE item_icon SET item_icon_group_id = ?, sort = ?, updated_at = ? WHERE user_id = ? AND id = ?',
        ).bind(groupId, asNumber(item.sort), now, userId, asNumber(item.id)))
      }
    }
    await runBatch(c.env, statements)
    return ok(c)
  })

  app.post('/api/panel/itemIcon/importAppend', requireLogin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const groups = Array.isArray(body.groups) ? body.groups as Record<string, unknown>[] : []
    const imported = await replaceGroups(c.env, c.get('user').id, groups, 'append')
    if (imported.error)
      return errorMsg(c, imported.error)
    return ok(c, imported)
  })

  app.post('/api/panel/itemIcon/importOverwrite', requireLogin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const groups = Array.isArray(body.groups) ? body.groups as Record<string, unknown>[] : []
    const imported = await replaceGroups(c.env, c.get('user').id, groups, 'overwrite')
    if (imported.error)
      return errorMsg(c, imported.error)
    return ok(c, imported)
  })

  app.post('/api/panel/userConfig/set', requireLogin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const hasPanel = Object.prototype.hasOwnProperty.call(body, 'panel') && body.panel != null
    const hasSearch = Object.prototype.hasOwnProperty.call(body, 'searchEngine') && body.searchEngine != null
    if (!hasPanel && !hasSearch)
      return ok(c)
    const userId = c.get('user').id
    const current = await c.env.DB.prepare('SELECT panel_json, search_engine_json FROM user_config WHERE user_id = ?').bind(userId).first<{ panel_json: string, search_engine_json: string }>()
    const panelJson = hasPanel ? JSON.stringify(body.panel) : (current?.panel_json || '{}')
    const searchJson = hasSearch ? JSON.stringify(body.searchEngine) : (current?.search_engine_json || '{}')
    if (!current)
      await c.env.DB.prepare('INSERT INTO user_config (user_id, panel_json, search_engine_json) VALUES (?, ?, ?)').bind(userId, panelJson, searchJson).run()
    else
      await c.env.DB.prepare('UPDATE user_config SET panel_json = ?, search_engine_json = ? WHERE user_id = ?').bind(panelJson, searchJson, userId).run()
    return ok(c)
  })

  app.post('/api/panel/userConfig/get', publicMode, async (c) => {
    const row = await c.env.DB.prepare('SELECT user_id, panel_json, search_engine_json FROM user_config WHERE user_id = ?').bind(c.get('user').id).first<{ user_id: number, panel_json: string, search_engine_json: string }>()
    if (!row)
      return errorByCode(c, -1)
    const panel = row.panel_json && row.panel_json !== 'null' ? JSON.parse(row.panel_json) : null
    const searchEngine = row.search_engine_json && row.search_engine_json !== 'null' ? JSON.parse(row.search_engine_json) : null
    return ok(c, { userId: row.user_id, panel, searchEngine })
  })

  app.post('/api/system/moduleConfig/save', requireLogin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const name = String(body.name ?? '').trim()
    if (!name)
      return errorParam(c, 'name is required')
    const valueJson = JSON.stringify(body.value ?? {})
    const userId = c.get('user').id
    const existing = await c.env.DB.prepare(
      'SELECT id FROM module_config WHERE user_id = ? AND name = ? AND deleted_at IS NULL',
    ).bind(userId, name).first<{ id: number }>()
    if (!existing) {
      const stamp = nowIso()
      await c.env.DB.prepare(
        'INSERT INTO module_config (created_at, updated_at, user_id, name, value_json) VALUES (?, ?, ?, ?, ?)',
      ).bind(stamp, stamp, userId, name, valueJson).run()
    }
    else {
      await c.env.DB.prepare('UPDATE module_config SET value_json = ?, updated_at = ? WHERE id = ?').bind(valueJson, nowIso(), existing.id).run()
    }
    return ok(c)
  })

  app.post('/api/system/moduleConfig/getByName', publicMode, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const row = await c.env.DB.prepare(
      'SELECT value_json FROM module_config WHERE user_id = ? AND name = ? AND deleted_at IS NULL LIMIT 1',
    ).bind(c.get('user').id, String(body.name ?? '')).first<{ value_json: string }>()
    if (!row?.value_json)
      return ok(c, null)
    return ok(c, JSON.parse(row.value_json))
  })

  app.post('/api/panel/backup/export', requireLogin, async (c) => {
    const manifest = await loadUserBundle(c.env, c.get('user').id)
    if ((c.req.query('format') || '').toLowerCase() === 'json')
      return ok(c, manifest)
    const zipped = zipSync({ 'backup.json': strToU8(JSON.stringify(manifest, null, 2)) })
    return c.body(new Blob([zipped]), 200, {
      'content-type': 'application/zip',
      'content-disposition': 'attachment; filename="AnGePanel-Backup.zip"',
      'cache-control': 'no-store',
    })
  })

  app.post('/api/panel/backup/import', requireLogin, async (c) => {
    const form = await c.req.parseBody()
    const mode = String(form.mode ?? '').toLowerCase() === 'overwrite' ? 'overwrite' : 'append'
    const importIcons = String(form.importIcons ?? 'true') !== 'false'
    const importStyle = String(form.importStyle ?? 'true') !== 'false'
    if (!importIcons && !importStyle)
      return errorParam(c, 'Nothing selected to import')
    const file = form.file
    if (!(file instanceof Blob))
      return errorParam(c, 'Backup archive file is required')
    if (file.size > 8 * 1024 * 1024)
      return errorMsg(c, '备份文件超过 8MB，请缩小后再导入')
    let manifest: Record<string, unknown>
    try {
      const name = file instanceof File ? file.name : 'backup.zip'
      manifest = parseBackupBytes(new Uint8Array(await file.arrayBuffer()), name)
    }
    catch (error) {
      return errorParam(c, error instanceof Error ? error.message : 'Invalid ZIP backup archive')
    }
    if (String(manifest.format ?? '') !== 'ange-panel-backup' && !String(manifest.appName ?? ''))
      return errorParam(c, 'Unrecognized backup format')
    const result = await applyManifest(c.env, c.get('user').id, manifest, mode, importIcons, importStyle)
    if (result.error)
      return errorMsg(c, result.error)
    return ok(c, result)
  })
}
