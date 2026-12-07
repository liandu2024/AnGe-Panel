import type { AppVariables, Env } from './env'
import { putPublicBytes, uploadsResponse } from './files'
import { errorMsg, errorParam, ok, randomHex } from './http'
import { requireLogin } from './middleware'
import { assertSafeTargetURL, defaultDnsLookup } from './ssrf'

type AppHono = import('hono').Hono<{ Bindings: Env, Variables: AppVariables }>

const HTML_LIMIT = 512 * 1024
const IMAGE_LIMIT = 1024 * 1024
const FETCH_TIMEOUT_MS = 5000
const MAX_REDIRECTS = 5
const FETCH_USER_AGENT = 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36'
const SVG_CSP = "sandbox; default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'self'"

function doFetch(env: Env) {
  return env.ICON_FETCH ?? fetch
}

function lookup(env: Env) {
  return env.DNS_LOOKUP ?? defaultDnsLookup
}

async function readLimited(response: Response, max: number, truncateOnLimit = false) {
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
    if (total + value.byteLength > max) {
      if (truncateOnLimit) {
        const remaining = max - total
        if (remaining > 0) {
          chunks.push(value.slice(0, remaining))
          total += remaining
        }
        await reader.cancel().catch(() => {})
        break
      }
      await reader.cancel().catch(() => {})
      throw new Error('response too large')
    }
    total += value.byteLength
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

async function safeFetch(
  env: Env,
  rawUrl: string,
  accept: string,
  maxBytes: number,
  options?: { truncateOnLimit?: boolean },
) {
  let currentUrl = rawUrl
  for (let hops = 0; hops <= MAX_REDIRECTS; hops++) {
    const checked = await assertSafeTargetURL(currentUrl, lookup(env))
    if (!checked.ok)
      throw new Error(checked.reason)
    const response = await doFetch(env)(checked.url.toString(), {
      headers: { accept, 'user-agent': FETCH_USER_AGENT },
      redirect: 'manual',
      signal: AbortSignal.timeout(FETCH_TIMEOUT_MS),
    })
    if (response.status >= 300 && response.status < 400) {
      const location = response.headers.get('location')
      if (!location || hops === MAX_REDIRECTS)
        throw new Error('redirect blocked')
      currentUrl = new URL(location, checked.url).toString()
      continue
    }
    if (!response.ok)
      throw new Error(`upstream ${response.status}`)
    const bytes = await readLimited(response, maxBytes, options?.truncateOnLimit)
    return { bytes, contentType: response.headers.get('content-type') || '', url: checked.url }
  }
  throw new Error('redirect blocked')
}

function detectImageInfo(bytes: Uint8Array, rawContentType: string): { ext: string, contentType: string } | null {
  if (bytes.byteLength === 0)
    return null
  const ct = rawContentType.toLowerCase().split(';')[0].trim()
  if (bytes.length >= 8 && bytes[0] === 0x89 && bytes[1] === 0x50 && bytes[2] === 0x4E && bytes[3] === 0x47)
    return { ext: 'png', contentType: 'image/png' }
  if (bytes.length >= 3 && bytes[0] === 0xFF && bytes[1] === 0xD8 && bytes[2] === 0xFF)
    return { ext: 'jpg', contentType: 'image/jpeg' }
  if (bytes.length >= 6 && new TextDecoder().decode(bytes.slice(0, 6)).startsWith('GIF8'))
    return { ext: 'gif', contentType: 'image/gif' }
  if (bytes.length >= 12 && new TextDecoder().decode(bytes.slice(0, 4)) === 'RIFF' && new TextDecoder().decode(bytes.slice(8, 12)) === 'WEBP')
    return { ext: 'webp', contentType: 'image/webp' }
  if (bytes.length >= 4 && bytes[0] === 0 && bytes[1] === 0 && (bytes[2] === 1 || bytes[2] === 2) && bytes[3] === 0)
    return { ext: 'ico', contentType: 'image/x-icon' }
  const headText = new TextDecoder().decode(bytes.slice(0, Math.min(bytes.length, 4096))).trim().toLowerCase()
  if (headText.includes('<svg')) {
    const fullText = new TextDecoder().decode(bytes).toLowerCase()
    if (fullText.includes('<script') || fullText.includes('javascript:') || fullText.includes('onload=') || fullText.includes('onerror='))
      return null
    return { ext: 'svg', contentType: 'image/svg+xml' }
  }
  if (ct.includes('html') || headText.startsWith('<!doctype') || headText.startsWith('<html'))
    return null
  if (ct.startsWith('image/')) {
    if (ct.includes('icon'))
      return { ext: 'ico', contentType: 'image/x-icon' }
    if (ct.includes('webp'))
      return { ext: 'webp', contentType: 'image/webp' }
    if (ct.includes('jpeg') || ct.includes('jpg'))
      return { ext: 'jpg', contentType: 'image/jpeg' }
    if (ct.includes('gif'))
      return { ext: 'gif', contentType: 'image/gif' }
    return { ext: 'png', contentType: ct }
  }
  return null
}

function resolveHref(href: string, base: URL) {
  try {
    const resolved = new URL(href, base)
    if (resolved.protocol !== 'http:' && resolved.protocol !== 'https:')
      return ''
    return resolved.toString()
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
  const defaultFavicon = new URL('/favicon.ico', base).toString()
  if (!icons.some(icon => icon.url === defaultFavicon))
    icons.push({ url: defaultFavicon, rel: 'icon' })
  return { title, icons }
}

function normalizeSiteUrl(raw: string) {
  const trimmed = raw.trim()
  if (!trimmed)
    return ''
  if (/^[a-z][a-z0-9+.-]*:/i.test(trimmed))
    return trimmed
  return `https://${trimmed}`
}

interface FetchedCandidate {
  bytes: Uint8Array
  ext: string
  contentType: string
  source: string
  label: string
}

async function fetchSiteMetaAndIcons(env: Env, rawUrl: string, maxIcons: number) {
  const target = normalizeSiteUrl(rawUrl)
  const initialCheck = await assertSafeTargetURL(target, lookup(env))
  if (!initialCheck.ok)
    throw new Error(initialCheck.reason)

  let finalUrl = initialCheck.url
  let pageTitle = ''
  let candidateSources: Array<{ url: string, rel: string }> = [
    { url: new URL('/favicon.ico', finalUrl).toString(), rel: 'icon' },
  ]

  try {
    const page = await safeFetch(
      env,
      finalUrl.toString(),
      'text/html,application/xhtml+xml,*/*;q=0.8',
      HTML_LIMIT,
      { truncateOnLimit: true },
    )
    finalUrl = page.url
    const meta = await extractPageMeta(new TextDecoder().decode(page.bytes), page.url)
    pageTitle = meta.title
    candidateSources = meta.icons
  }
  catch {
    // HTML fetch may fail (e.g. WAF/403/timeout); still attempt direct favicon & fallback service.
  }

  const fetched: FetchedCandidate[] = []
  for (const icon of candidateSources.slice(0, 8)) {
    if (fetched.length >= maxIcons)
      break
    try {
      const image = await safeFetch(env, icon.url, 'image/*,*/*;q=0.8', IMAGE_LIMIT)
      const detected = detectImageInfo(image.bytes, image.contentType)
      if (!detected)
        continue
      fetched.push({
        bytes: image.bytes,
        ext: detected.ext,
        contentType: detected.contentType,
        source: icon.url,
        label: icon.rel,
      })
    }
    catch {
      // skip candidate that cannot be fetched
    }
  }

  if (fetched.length === 0) {
    const fallbackUrl = `https://www.google.com/s2/favicons?domain=${encodeURIComponent(finalUrl.hostname)}&sz=128`
    try {
      const image = await safeFetch(env, fallbackUrl, 'image/*,*/*;q=0.8', IMAGE_LIMIT)
      const detected = detectImageInfo(image.bytes, image.contentType)
      if (detected) {
        fetched.push({
          bytes: image.bytes,
          ext: detected.ext,
          contentType: detected.contentType,
          source: fallbackUrl,
          label: 'favicon',
        })
      }
    }
    catch {
      // ignore fallback failure
    }
  }

  return { finalUrl, pageTitle, fetched }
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
      const { finalUrl, pageTitle, fetched } = await fetchSiteMetaAndIcons(c.env, String(body.url ?? ''), 1)
      let iconUrl = ''
      if (fetched[0]) {
        const saved = await putPublicBytes(c.env, c.get('user').id, fetched[0].bytes, `.${fetched[0].ext}`, finalUrl.hostname, 'icon')
        iconUrl = saved.publicUrl
      }
      if (!iconUrl && !pageTitle)
        return errorMsg(c, 'acquisition failed')
      return ok(c, { iconUrl, pageTitle })
    }
    catch {
      return errorMsg(c, 'acquisition failed: invalid url')
    }
  })

  app.post('/api/panel/icon/site/candidates', requireLogin, async (c) => {
    try {
      const body = await c.req.json() as { url?: string }
      const { finalUrl, pageTitle, fetched } = await fetchSiteMetaAndIcons(c.env, String(body.url ?? ''), 8)
      const items = []
      for (const candidate of fetched) {
        const id = randomHex(8)
        await c.env.KV.put(`site:preview:${id}`, JSON.stringify({
          owner: c.get('user').id,
          data: bytesToBase64(candidate.bytes),
          contentType: candidate.contentType,
          ext: candidate.ext,
          host: finalUrl.hostname,
          label: candidate.label,
        }), { expirationTtl: 1200 })
        items.push({
          id,
          host: finalUrl.hostname,
          label: candidate.label,
          source: candidate.source,
          ext: candidate.ext,
          sizeBytes: candidate.bytes.byteLength,
          previewUrl: `/api/panel/icon/site/preview/${id}`,
          downloaded: false,
          localSrc: '',
        })
      }
      if (items.length === 0 && !pageTitle)
        return errorMsg(c, 'acquisition failed')
      return ok(c, { url: finalUrl.toString(), host: finalUrl.hostname, pageTitle, items })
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
