import type { AppVariables, Env } from './env'
import { putPublicBytes, uploadsResponse } from './files'
import { errorMsg, errorParam, ok, randomHex } from './http'
import { requireLogin } from './middleware'
import { assertSafeTargetURL, defaultDnsLookup } from './ssrf'

type AppHono = import('hono').Hono<{ Bindings: Env, Variables: AppVariables }>

const HTML_LIMIT = 512 * 1024
const IMAGE_LIMIT = 1024 * 1024
const FETCH_TIMEOUT_MS = 5000
const SVG_CSP = "sandbox; default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'self'"

function doFetch(env: Env) {
  return env.ICON_FETCH ?? fetch
}

function lookup(env: Env) {
  return env.DNS_LOOKUP ?? defaultDnsLookup
}

async function readLimited(response: Response, max: number) {
  const reader = response.body?.getReader()
  if (!reader)
    return new Uint8Array()
  const chunks: Uint8Array[] = []
  let total = 0
  while (true) {
    const { done, value } = await reader.read()
    if (done)
      break
    if (!value)
      continue
    total += value.byteLength
    if (total > max)
      throw new Error('response too large')
    chunks.push(value)
  }
  const out = new Uint8Array(total)
  let offset = 0
  for (const chunk of chunks) {
    out.set(chunk, offset)
    offset += chunk.byteLength
  }
  return out
}

async function safeFetch(env: Env, rawUrl: string, accept: string, maxBytes: number) {
  const checked = await assertSafeTargetURL(rawUrl, lookup(env))
  if (!checked.ok)
    throw new Error(checked.reason)
  const response = await doFetch(env)(checked.url.toString(), {
    headers: { accept, 'user-agent': 'AnGe-Panel/2.34' },
    redirect: 'manual',
    signal: AbortSignal.timeout(FETCH_TIMEOUT_MS),
  })
  if (response.status >= 300 && response.status < 400)
    throw new Error('redirect blocked')
  if (!response.ok)
    throw new Error(`upstream ${response.status}`)
  const bytes = await readLimited(response, maxBytes)
  return { bytes, contentType: response.headers.get('content-type') || '', url: checked.url }
}

function resolveHref(href: string, base: URL) {
  try {
    return new URL(href, base).toString()
  }
  catch {
    return ''
  }
}

export async function extractPageMeta(html: string, base: URL) {
  const icons: Array<{ url: string, rel: string }> = []
  let title = ''
  const push = (rel: string, href: string) => {
    if (!/icon/i.test(rel) || !href)
      return
    const absolute = resolveHref(href.trim(), base)
    if (absolute && !icons.some(icon => icon.url === absolute))
      icons.push({ url: absolute, rel })
  }
  const HtmlRewriter = (globalThis as { HTMLRewriter?: new () => {
    on(selector: string, handlers: {
      text?: (chunk: { text: string }) => void
      element?: (element: { getAttribute(name: string): string | null }) => void
    }): unknown
    transform(response: Response): { text(): Promise<string> }
  } }).HTMLRewriter
  if (HtmlRewriter) {
    const rewriter = new HtmlRewriter()
    rewriter.on('title', { text(chunk) { title += chunk.text } })
    rewriter.on('link', {
      element(element) {
        push(element.getAttribute('rel') || '', element.getAttribute('href') || '')
      },
    })
    await rewriter.transform(new Response(html)).text()
  }
  else {
    const titleMatch = /<title[^>]*>([\s\S]*?)<\/title>/i.exec(html)
    title = titleMatch?.[1] ?? ''
    for (const tag of html.match(/<link\b[^>]*>/gi) ?? []) {
      const rel = /rel=["']([^"']+)["']/i.exec(tag)?.[1] ?? ''
      const href = /href=["']([^"']+)["']/i.exec(tag)?.[1] ?? ''
      push(rel, href)
    }
  }
  title = title.replace(/\s+/g, ' ').trim().slice(0, 100)
  if (icons.length === 0)
    icons.push({ url: new URL('/favicon.ico', base).toString(), rel: 'icon' })
  return { title, icons }
}

function normalizeSiteUrl(raw: string) {
  const trimmed = raw.trim()
  if (!trimmed)
    return ''
  if (/^https?:\/\//i.test(trimmed))
    return trimmed
  return `https://${trimmed}`
}

function bytesToBase64(bytes: Uint8Array) {
  let binary = ''
  for (const byte of bytes)
    binary += String.fromCharCode(byte)
  return btoa(binary)
}

function base64ToBytes(value: string) {
  const binary = atob(value)
  const out = new Uint8Array(binary.length)
  for (let i = 0; i < binary.length; i++)
    out[i] = binary.charCodeAt(i)
  return out
}

export function registerIconRoutes(app: AppHono) {
  app.post('/api/panel/itemIcon/getSiteFavicon', requireLogin, async (c) => {
    try {
      const body = await c.req.json() as { url?: string }
      const target = String(body.url ?? '').trim()
      const page = await safeFetch(c.env, target, 'text/html', HTML_LIMIT)
      const meta = await extractPageMeta(new TextDecoder().decode(page.bytes), page.url)
      let iconUrl = ''
      if (meta.icons[0]) {
        const image = await safeFetch(c.env, meta.icons[0].url, 'image/*', IMAGE_LIMIT)
        const ext = image.contentType.includes('svg') ? '.svg' : '.png'
        const saved = await putPublicBytes(c.env, c.get('user').id, image.bytes, ext, page.url.hostname, 'icon')
        iconUrl = saved.publicUrl
      }
      if (!iconUrl && !meta.title)
        return errorMsg(c, 'acquisition failed')
      return ok(c, { iconUrl, pageTitle: meta.title })
    }
    catch {
      return errorMsg(c, 'acquisition failed: invalid url')
    }
  })

  app.post('/api/panel/icon/site/candidates', requireLogin, async (c) => {
    try {
      const body = await c.req.json() as { url?: string }
      const target = normalizeSiteUrl(String(body.url ?? ''))
      const page = await safeFetch(c.env, target, 'text/html', HTML_LIMIT)
      const meta = await extractPageMeta(new TextDecoder().decode(page.bytes), page.url)
      const items = []
      for (const icon of meta.icons.slice(0, 8)) {
        try {
          const image = await safeFetch(c.env, icon.url, 'image/*', IMAGE_LIMIT)
          const id = randomHex(8)
          const ext = image.contentType.includes('svg') ? 'svg' : 'png'
          await c.env.KV.put(`site:preview:${id}`, JSON.stringify({
            owner: c.get('user').id,
            data: bytesToBase64(image.bytes),
            contentType: image.contentType || (ext === 'svg' ? 'image/svg+xml' : 'image/png'),
            ext,
            host: page.url.hostname,
            label: icon.rel,
          }), { expirationTtl: 1200 })
          items.push({
            id,
            host: page.url.hostname,
            label: icon.rel,
            source: icon.url,
            ext,
            sizeBytes: image.bytes.byteLength,
            previewUrl: `/api/panel/icon/site/preview/${id}`,
            downloaded: false,
            localSrc: '',
          })
        }
        catch {
          // degrade: skip a candidate that cannot be fetched
        }
      }
      return ok(c, { url: page.url.toString(), host: page.url.hostname, pageTitle: meta.title, items })
    }
    catch (error) {
      return errorMsg(c, error instanceof Error && error.message === 'scheme' ? '请输入有效的 http:// 或 https:// 网址' : 'acquisition failed')
    }
  })

  app.get('/api/panel/icon/site/preview/:id', async (c) => {
    const id = c.req.param('id').trim().toLowerCase()
    if (!/^[a-f0-9]{8,64}$/.test(id))
      return c.text('invalid icon id', 400)
    const raw = await c.env.KV.get(`site:preview:${id}`)
    if (!raw)
      return c.text('preview expired', 404)
    const stored = JSON.parse(raw) as { data: string, contentType: string }
    const bytes = base64ToBytes(stored.data)
    const headers: Record<string, string> = {
      'content-type': stored.contentType || 'application/octet-stream',
      'cache-control': 'private, max-age=1200',
      'x-content-type-options': 'nosniff',
    }
    if ((stored.contentType || '').includes('svg'))
      headers['content-security-policy'] = SVG_CSP
    return c.body(new Blob([bytes]), 200, headers)
  })

  app.post('/api/panel/icon/site/download', requireLogin, async (c) => {
    const body = await c.req.json().catch(() => null) as { id?: string } | null
    const id = String(body?.id ?? '').trim().toLowerCase()
    const raw = await c.env.KV.get(`site:preview:${id}`)
    if (!raw)
      return errorMsg(c, '图标预览缓存已过期，请重新点击获取后再选择')
    const stored = JSON.parse(raw) as { owner: number, data: string, contentType: string, ext: string, host: string }
    if (stored.owner && stored.owner !== c.get('user').id)
      return errorMsg(c, '图标预览缓存已过期，请重新点击获取后再选择')
    const saved = await putPublicBytes(c.env, c.get('user').id, base64ToBytes(stored.data), stored.ext || 'png', stored.host || 'site-icon', 'icon')
    return ok(c, { src: saved.publicUrl, reused: false, id: saved.id })
  })

  app.get('/api/panel/icon/iconify/search', requireLogin, async (c) => {
    const q = (c.req.query('q') || '').trim().slice(0, 80)
    if (!q)
      return ok(c, { query: '', total: 0, items: [] })
    const limit = Math.min(100, Math.max(1, Number(c.req.query('limit')) || 48))
    const cacheKey = `iconify:search:${q}:${limit}`
    let payload = await c.env.KV.get(cacheKey)
    if (!payload) {
      try {
        const upstream = await safeFetch(c.env, `https://api.iconify.design/search?query=${encodeURIComponent(q)}&limit=${limit}`, 'application/json', 1024 * 1024)
        payload = new TextDecoder().decode(upstream.bytes)
        await c.env.KV.put(cacheKey, payload, { expirationTtl: 300 })
      }
      catch {
        return errorMsg(c, '搜索 Iconify 图标失败，请稍后重试')
      }
    }
    const parsed = JSON.parse(payload) as { icons?: string[], total?: number, collections?: Record<string, { name?: string, palette?: boolean }> }
    const items = []
    for (const full of parsed.icons ?? []) {
      const [prefix, name] = full.split(':')
      if (!prefix || !name)
        continue
      const collection = parsed.collections?.[prefix]?.name || prefix
      items.push({
        id: `${prefix}:${name}`,
        prefix,
        name,
        collection,
        palette: Boolean(parsed.collections?.[prefix]?.palette),
        previewUrl: `/api/panel/icon/iconify/preview/${prefix}/${name}`,
        downloaded: false,
        localSrc: '',
      })
    }
    return ok(c, { query: q, total: parsed.total ?? items.length, items })
  })

  app.get('/api/panel/icon/iconify/preview/:prefix/:name', async (c) => {
    const prefix = c.req.param('prefix').trim().toLowerCase()
    const name = c.req.param('name').trim().toLowerCase()
    if (!/^[a-z0-9-]{1,64}$/.test(prefix) || !/^[a-z0-9-]{1,64}$/.test(name))
      return c.text('invalid icon identifier', 400)
    const cacheKey = `iconify:svg:${prefix}:${name}`
    let svg = await c.env.KV.get(cacheKey)
    if (!svg) {
      try {
        const upstream = await safeFetch(c.env, `https://api.iconify.design/${prefix}/${name}.svg`, 'image/svg+xml', 256 * 1024)
        svg = new TextDecoder().decode(upstream.bytes)
        await c.env.KV.put(cacheKey, svg, { expirationTtl: 3600 })
      }
      catch {
        return c.text('icon not found', 404)
      }
    }
    return c.body(svg, 200, {
      'content-type': 'image/svg+xml; charset=utf-8',
      'cache-control': 'private, max-age=3600',
      'x-content-type-options': 'nosniff',
      'content-security-policy': SVG_CSP,
    })
  })

  app.post('/api/panel/icon/iconify/download', requireLogin, async (c) => {
    const body = await c.req.json().catch(() => null) as { prefix?: string, name?: string } | null
    const prefix = String(body?.prefix ?? '').trim().toLowerCase()
    const name = String(body?.name ?? '').trim().toLowerCase()
    if (!prefix || !name)
      return errorParam(c, '无效的 Iconify 图标标识')
    const cacheKey = `iconify:svg:${prefix}:${name}`
    let svg = await c.env.KV.get(cacheKey)
    if (!svg) {
      try {
        const upstream = await safeFetch(c.env, `https://api.iconify.design/${prefix}/${name}.svg`, 'image/svg+xml', 256 * 1024)
        svg = new TextDecoder().decode(upstream.bytes)
        await c.env.KV.put(cacheKey, svg, { expirationTtl: 3600 })
      }
      catch {
        return errorMsg(c, '下载 Iconify 图标失败')
      }
    }
    const saved = await putPublicBytes(c.env, c.get('user').id, new TextEncoder().encode(svg), '.svg', `${prefix}-${name}`, 'icon')
    return ok(c, { id: saved.id, sourceId: `${prefix}:${name}`, src: saved.publicUrl, fileName: `${prefix}-${name}`, reused: false })
  })

  app.get('/api/panel/icon/igoutu/search', requireLogin, async (c) => {
    const q = (c.req.query('q') || '').trim().slice(0, 80)
    if (!q)
      return ok(c, { query: '', total: 0, items: [] })
    const amount = Math.min(60, Math.max(1, Number(c.req.query('amount')) || 40))
    const offset = Math.max(0, Number(c.req.query('offset')) || 0)
    const cacheKey = `igoutu:search:${q}:${amount}:${offset}`
    let payload = await c.env.KV.get(cacheKey)
    if (!payload) {
      try {
        const upstream = await safeFetch(
          c.env,
          `https://search.icons8.com/api/iconsets/v5/search?term=${encodeURIComponent(q)}&amount=${amount}&offset=${offset}&language=zh`,
          'application/json',
          1024 * 1024,
        )
        payload = new TextDecoder().decode(upstream.bytes)
        await c.env.KV.put(cacheKey, payload, { expirationTtl: 300 })
      }
      catch {
        return errorMsg(c, '搜索 igoutu 图标失败，请稍后重试')
      }
    }
    const parsed = JSON.parse(payload) as { parameters?: { countAll?: number }, icons?: Array<Record<string, unknown>> }
    const items = (parsed.icons ?? []).map((icon) => {
      const id = String(icon.id ?? '')
      return {
        id,
        name: String(icon.name || icon.commonName || id),
        commonName: String(icon.commonName ?? ''),
        category: String(icon.category ?? ''),
        platform: String(icon.platform ?? ''),
        isColor: Boolean(icon.isColor),
        isMono: !icon.isColor,
        previewUrl: `/api/panel/icon/igoutu/preview/${encodeURIComponent(id)}`,
        downloaded: false,
        localSrc: '',
      }
    }).filter(icon => icon.id)
    return ok(c, { query: q, total: parsed.parameters?.countAll ?? items.length, items })
  })

  app.get('/api/panel/icon/igoutu/preview/:id', async (c) => {
    const id = c.req.param('id').trim()
    if (!/^[A-Za-z0-9_-]{2,80}$/.test(id))
      return c.text('invalid icon id', 400)
    const cacheKey = `igoutu:png:${id}`
    let raw = await c.env.KV.get(cacheKey)
    if (!raw) {
      try {
        const upstream = await safeFetch(c.env, `https://img.icons8.com/?size=96&id=${encodeURIComponent(id)}&format=png`, 'image/png', 128 * 1024)
        raw = bytesToBase64(upstream.bytes)
        await c.env.KV.put(cacheKey, raw, { expirationTtl: 900 })
      }
      catch {
        return c.text('icon not found', 404)
      }
    }
    return uploadsResponse(c, base64ToBytes(raw), 'image/png')
  })

  app.post('/api/panel/icon/igoutu/download', requireLogin, async (c) => {
    const body = await c.req.json().catch(() => null) as { id?: string, name?: string } | null
    const id = String(body?.id ?? '').trim()
    if (!/^[A-Za-z0-9_-]{2,80}$/.test(id))
      return errorParam(c, '无效的 igoutu 图标 ID')
    const cacheKey = `igoutu:png:${id}`
    let raw = await c.env.KV.get(cacheKey)
    if (!raw) {
      try {
        const upstream = await safeFetch(c.env, `https://img.icons8.com/?size=96&id=${encodeURIComponent(id)}&format=png`, 'image/png', 128 * 1024)
        raw = bytesToBase64(upstream.bytes)
        await c.env.KV.put(cacheKey, raw, { expirationTtl: 900 })
      }
      catch {
        return errorMsg(c, '下载 igoutu 图标失败')
      }
    }
    const saved = await putPublicBytes(c.env, c.get('user').id, base64ToBytes(raw), '.png', String(body?.name || id), 'icon')
    return ok(c, { id: saved.id, sourceId: id, src: saved.publicUrl, fileName: String(body?.name || id), reused: false })
  })
}
