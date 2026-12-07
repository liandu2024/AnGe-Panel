import type { AppVariables, Env } from './env'
import type { AppContext } from './http'
import { asNumber, errorByCode, errorMsg, errorParam, ok, okList, randomHex, readJson } from './http'
import { requireLogin } from './middleware'

type AppHono = import('hono').Hono<{ Bindings: Env, Variables: AppVariables }>

const MAX_IMAGE_BYTES = 10 * 1024 * 1024
const MAX_SVG_BYTES = 1024 * 1024
const MAX_BATCH = 20
const MAX_REQUEST_BYTES = 24 * 1024 * 1024
const ALLOWED = new Set(['.png', '.jpg', '.jpeg', '.gif', '.webp', '.svg', '.ico'])
const SVG_CSP = "sandbox; default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'self'"

interface StoredObject {
  arrayBuffer(): Promise<ArrayBuffer>
  body?: ReadableStream
  httpMetadata?: { contentType?: string }
}

interface ObjectStore {
  put(key: string, value: Uint8Array | ArrayBuffer | string, opts?: { httpMetadata?: { contentType?: string } }): Promise<unknown>
  get(key: string): Promise<StoredObject | null>
  delete(key: string): Promise<unknown>
}

function storeOf(env: Env) {
  return env.BUCKET as unknown as ObjectStore
}

function extOf(name: string) {
  const match = /\.[a-z0-9]+$/i.exec(name.trim())
  return match ? match[0].toLowerCase() : ''
}

function isSafeSvg(bytes: Uint8Array) {
  const text = new TextDecoder().decode(bytes).trim().toLowerCase()
  if (!text.includes('<svg') || text.includes('<script') || text.includes('javascript:') || text.includes('onload=') || text.includes('onerror='))
    return false
  return true
}

function magicOk(bytes: Uint8Array, ext: string) {
  if (ext === '.png')
    return bytes.length >= 8 && bytes[0] === 0x89 && bytes[1] === 0x50 && bytes[2] === 0x4E && bytes[3] === 0x47
  if (ext === '.jpg' || ext === '.jpeg')
    return bytes.length >= 3 && bytes[0] === 0xFF && bytes[1] === 0xD8 && bytes[2] === 0xFF
  if (ext === '.gif')
    return bytes.length >= 6 && new TextDecoder().decode(bytes.slice(0, 6)).startsWith('GIF8')
  if (ext === '.webp')
    return bytes.length >= 12 && new TextDecoder().decode(bytes.slice(0, 4)) === 'RIFF' && new TextDecoder().decode(bytes.slice(8, 12)) === 'WEBP'
  if (ext === '.ico')
    return bytes.length >= 4 && bytes[0] === 0 && bytes[1] === 0 && bytes[2] === 1 && bytes[3] === 0
  if (ext === '.svg')
    return bytes.length > 0 && bytes.length <= MAX_SVG_BYTES && isSafeSvg(bytes)
  return false
}

function contentType(ext: string) {
  if (ext === '.svg')
    return 'image/svg+xml; charset=utf-8'
  if (ext === '.png')
    return 'image/png'
  if (ext === '.jpg' || ext === '.jpeg')
    return 'image/jpeg'
  if (ext === '.gif')
    return 'image/gif'
  if (ext === '.webp')
    return 'image/webp'
  if (ext === '.ico')
    return 'image/x-icon'
  return 'application/octet-stream'
}

async function readFile(file: File) {
  const bytes = new Uint8Array(await file.arrayBuffer())
  return bytes
}

function objectKey() {
  const now = new Date()
  return `uploads/${now.getUTCFullYear()}/${now.getUTCMonth() + 1}/${now.getUTCDate()}/${randomHex(16)}`
}

async function saveObject(env: Env, userId: number, file: File, fileType: string) {
  const ext = extOf(file.name)
  if (!ALLOWED.has(ext))
    return { error: 1301 as const }
  const limit = ext === '.svg' ? MAX_SVG_BYTES : MAX_IMAGE_BYTES
  if (file.size <= 0 || file.size > limit)
    return { error: 'size' as const }
  const bytes = await readFile(file)
  if (bytes.byteLength <= 0 || bytes.byteLength > limit || !magicOk(bytes, ext))
    return { error: 1301 as const }
  const key = `${objectKey()}${ext}`
  await storeOf(env).put(key, bytes, { httpMetadata: { contentType: contentType(ext) } })
  const now = new Date().toISOString()
  const publicUrl = `/${key}`
  const inserted = await env.DB.prepare(
    `INSERT INTO file (created_at, updated_at, src, user_id, file_name, method, ext, file_type)
     VALUES (?, ?, ?, ?, ?, 1, ?, ?)`,
  ).bind(now, now, publicUrl, userId, file.name.slice(0, 255), ext, fileType).run()
  return { publicUrl, id: inserted.meta?.last_row_id ?? 0, fileType }
}

function fileTypeOf(raw: string | undefined) {
  const value = (raw ?? '').trim().toLowerCase()
  return value === 'icon' || value === 'wallpaper' ? value : ''
}

function requestTooLarge(c: AppContext) {
  const raw = c.req.header('content-length')
  if (!raw)
    return false
  const size = Number(raw)
  return Number.isFinite(size) && size > MAX_REQUEST_BYTES
}

export function registerFileRoutes(app: AppHono) {
  app.post('/api/file/uploadImg', requireLogin, async (c) => {
    if (requestTooLarge(c))
      return errorMsg(c, '文件大小超出限制（单次请求最大 24MB）')
    const body = await c.req.parseBody()
    const file = body.imgfile
    if (!(file instanceof File))
      return errorByCode(c, 1300)
    const saved = await saveObject(c.env, c.get('user').id, file, fileTypeOf(c.req.query('fileType')))
    if ('error' in saved && saved.error === 1301)
      return errorByCode(c, 1301)
    if ('error' in saved)
      return errorMsg(c, '文件大小超出限制（最大 10MB）')
    return ok(c, { id: saved.id, imageUrl: saved.publicUrl, fileType: saved.fileType })
  })

  app.post('/api/file/uploadFiles', requireLogin, async (c) => {
    if (requestTooLarge(c))
      return errorMsg(c, '文件大小超出限制（单次请求最大 24MB）')
    const body = await c.req.parseBody({ all: true })
    const raw = body['files[]']
    const files = Array.isArray(raw) ? raw : raw ? [raw] : []
    const uploads = files.filter((item): item is File => item instanceof File)
    if (uploads.length > MAX_BATCH)
      return errorMsg(c, `单次最多上传 ${MAX_BATCH} 个文件`)
    const fileType = fileTypeOf(c.req.query('fileType'))
    if (uploads.reduce((sum, file) => sum + file.size, 0) > MAX_REQUEST_BYTES)
      return errorMsg(c, '文件大小超出限制（单次请求最大 24MB）')
    const succMap: Record<string, string> = {}
    const errFiles: string[] = []
    for (const file of uploads) {
      const saved = await saveObject(c.env, c.get('user').id, file, fileType)
      if ('publicUrl' in saved && saved.publicUrl)
        succMap[file.name] = saved.publicUrl
      else
        errFiles.push(file.name)
    }
    return ok(c, { succMap, errFiles })
  })

  app.post('/api/file/getList', requireLogin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const fileType = fileTypeOf(typeof body.fileType === 'string' ? body.fileType : '')
    const params: unknown[] = [c.get('user').id]
    let sql = 'SELECT * FROM file WHERE user_id = ? AND deleted_at IS NULL'
    if (fileType) {
      sql += ' AND file_type = ?'
      params.push(fileType)
    }
    sql += ' ORDER BY created_at DESC'
    const rows = await c.env.DB.prepare(sql).bind(...params).all<Record<string, unknown>>()
    const usage = await usageMap(c.env, c.get('user').id)
    const list = (rows.results ?? []).map((row) => {
      const src = String(row.src ?? '')
      const refs = usage.get(src) ?? []
      return {
        id: asNumber(row.id),
        src,
        fileName: String(row.file_name ?? ''),
        createTime: String(row.created_at ?? ''),
        updateTime: String(row.updated_at ?? ''),
        path: src,
        fileType: String(row.file_type ?? ''),
        inUse: refs.length > 0,
        refCount: refs.length,
        refs,
      }
    })
    return okList(c, list, list.length)
  })

  app.post('/api/file/deletes', requireLogin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const ids = Array.isArray(body.ids) ? body.ids.map(asNumber).filter(id => id > 0) : []
    if (ids.length === 0)
      return ok(c)
    if (ids.length > 20)
      return errorMsg(c, '单次最多删除 20 个文件')
    const marks = ids.map(() => '?').join(', ')
    const rows = await c.env.DB.prepare(
      `SELECT id, src FROM file WHERE user_id = ? AND deleted_at IS NULL AND id IN (${marks})`,
    ).bind(c.get('user').id, ...ids).all<Record<string, unknown>>()
    const usage = await usageMap(c.env, c.get('user').id)
    for (const row of rows.results ?? []) {
      const refs = usage.get(String(row.src ?? '')) ?? []
      if (refs.length > 0)
        return errorMsg(c, `该图标正在使用中（${refs.slice(0, 3).join('、')}），请先更换对应图标后再删除`)
    }
    const now = new Date().toISOString()
    await c.env.DB.prepare(
      `UPDATE file SET deleted_at = ? WHERE user_id = ? AND id IN (${marks})`,
    ).bind(now, c.get('user').id, ...ids).run()
    for (const row of rows.results ?? []) {
      const key = String(row.src ?? '').replace(/^\//, '')
      if (key.startsWith('uploads/') && !key.includes('..'))
        await storeOf(c.env).delete(key)
    }
    return ok(c)
  })

  app.get('/uploads/*', async (c) => {
    const key = decodeURIComponent(c.req.path.replace(/^\//, ''))
    if (!key.startsWith('uploads/') || key.includes('..') || key.includes('\\'))
      return c.text('invalid path', 400)
    const object = await storeOf(c.env).get(key)
    if (!object)
      return c.text('not found', 404)
    const type = object.httpMetadata?.contentType || (key.endsWith('.svg') ? 'image/svg+xml; charset=utf-8' : 'application/octet-stream')
    const headers: Record<string, string> = {
      'content-type': type,
      'cache-control': 'public, max-age=86400',
      'x-content-type-options': 'nosniff',
    }
    if (key.endsWith('.svg') || type.includes('svg'))
      headers['content-security-policy'] = SVG_CSP
    if (object.body)
      return new Response(object.body, { status: 200, headers })
    const bytes = await object.arrayBuffer()
    return c.body(new Blob([bytes]), 200, headers)
  })
}

async function usageMap(env: Env, userId: number) {
  const map = new Map<string, string[]>()
  const add = (url: string, ref: string) => {
    if (!url.startsWith('/uploads/'))
      return
    const list = map.get(url) ?? []
    list.push(ref)
    map.set(url, list)
  }
  const items = await env.DB.prepare(
    'SELECT title, icon_json FROM item_icon WHERE user_id = ? AND deleted_at IS NULL',
  ).bind(userId).all<{ title: string, icon_json: string }>()
  for (const item of items.results ?? []) {
    try {
      const icon = JSON.parse(item.icon_json || '{}') as { src?: string }
      if (icon.src)
        add(icon.src, item.title || 'icon')
    }
    catch {
      // ignore broken icon json
    }
  }
  const cfg = await env.DB.prepare('SELECT panel_json FROM user_config WHERE user_id = ?').bind(userId).first<{ panel_json: string }>()
  if (cfg?.panel_json) {
    try {
      const panel = JSON.parse(cfg.panel_json) as { backgroundImageSrc?: string }
      if (panel.backgroundImageSrc)
        add(panel.backgroundImageSrc, '壁纸')
    }
    catch {
      // ignore broken panel json
    }
  }
  return map
}

export async function putPublicBytes(env: Env, userId: number, bytes: Uint8Array, ext: string, fileName: string, fileType: string) {
  const cleanExt = ext.startsWith('.') ? ext.toLowerCase() : `.${ext.toLowerCase()}`
  const key = `${objectKey()}${cleanExt}`
  await storeOf(env).put(key, bytes, { httpMetadata: { contentType: contentType(cleanExt) } })
  const now = new Date().toISOString()
  const publicUrl = `/${key}`
  const inserted = await env.DB.prepare(
    `INSERT INTO file (created_at, updated_at, src, user_id, file_name, method, ext, file_type)
     VALUES (?, ?, ?, ?, ?, 1, ?, ?)`,
  ).bind(now, now, publicUrl, userId, fileName.slice(0, 255), cleanExt, fileType).run()
  return { publicUrl, id: inserted.meta?.last_row_id ?? 0 }
}

export function uploadsResponse(c: AppContext, bytes: Uint8Array, contentTypeName: string) {
  const headers: Record<string, string> = {
    'content-type': contentTypeName,
    'cache-control': 'private, max-age=3600',
    'x-content-type-options': 'nosniff',
  }
  if (contentTypeName.includes('svg'))
    headers['content-security-policy'] = SVG_CSP
  return c.body(new Blob([bytes]), 200, headers)
}
