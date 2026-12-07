import { describe, expect, test } from 'vitest'
import { assertSafeTargetURL, dohDnsLookup, isBlockedIp } from '../src/ssrf'
import { callApi, createTestApp, createTestEnv } from './helpers'

const html = `<!doctype html><html><head>
<title>Example Domain</title>
<link rel="icon" href="/favicon.ico">
<link rel="apple-touch-icon" href="https://cdn.example/apple.png">
</head></html>`

function iconFetch(url: string): Promise<Response> {
  const target = String(url)
  if (target.startsWith('https://example.com')) {
    return Promise.resolve(new Response(html, { status: 200, headers: { 'content-type': 'text/html' } }))
  }
  if (target.endsWith('/favicon.ico')) {
    const png = new Uint8Array([0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A])
    return Promise.resolve(new Response(png, { status: 200, headers: { 'content-type': 'image/png' } }))
  }
  if (target.includes('apple.png')) {
    const png = new Uint8Array([0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 1])
    return Promise.resolve(new Response(png, { status: 200, headers: { 'content-type': 'image/png' } }))
  }
  if (target.startsWith('https://api.iconify.design/search')) {
    return Promise.resolve(new Response(JSON.stringify({
      icons: ['mdi:home'],
      total: 1,
      collections: { mdi: { name: 'Material Design Icons', palette: false } },
    }), { status: 200, headers: { 'content-type': 'application/json' } }))
  }
  if (target.startsWith('https://api.iconify.design/mdi/home.svg')) {
    return Promise.resolve(new Response('<svg xmlns="http://www.w3.org/2000/svg"></svg>', {
      status: 200,
      headers: { 'content-type': 'image/svg+xml' },
    }))
  }
  if (target.startsWith('https://search.icons8.com/')) {
    return Promise.resolve(new Response(JSON.stringify({
      success: true,
      parameters: { countAll: 1 },
      icons: [{ id: '12345', name: 'Star', commonName: 'Star', category: 'Shapes', platform: 'ios', isColor: false }],
    }), { status: 200, headers: { 'content-type': 'application/json' } }))
  }
  if (target.startsWith('https://img.icons8.com/')) {
    const png = new Uint8Array([0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 9])
    return Promise.resolve(new Response(png, { status: 200, headers: { 'content-type': 'image/png' } }))
  }
  return Promise.resolve(new Response('missing', { status: 404 }))
}

describe('site, iconify, and igoutu icons', () => {
  test('blocks unsafe targets without returning HTTP 500', async () => {
    for (const url of [
      'http://127.0.0.1/admin',
      'http://169.254.169.254/latest/meta-data',
      'http://192.168.1.20/',
      'http://10.1.1.1/',
      'http://[::1]/',
      'file:///etc/passwd',
      'http://localhost/panel',
    ]) {
      const result = await assertSafeTargetURL(url, async () => ['1.1.1.1'])
      expect(result.ok).toBe(false)
    }
    const ok = await assertSafeTargetURL('https://example.com/path', async () => ['93.184.216.34'])
    expect(ok.ok).toBe(true)
    const privateDns = await assertSafeTargetURL('https://nas.home/', async () => ['192.168.0.8'])
    expect(privateDns.ok).toBe(false)

    const env = createTestEnv()
    const app = createTestApp()
    const login = await callApi(app, env, '/api/login', { body: { username: 'admin', password: 'admin' } })
    const res = await callApi(app, env, '/api/panel/itemIcon/getSiteFavicon', {
      token: login.json.data.token,
      body: { url: 'http://127.0.0.1/' },
    })
    expect(res.status).toBe(200)
    expect(res.json.code).toBe(-1)
  })

  test('fetches site candidates, iconify, and igoutu through the worker and keeps previews public', async () => {
    const env = createTestEnv({
      ICON_FETCH: iconFetch as unknown as typeof fetch,
      DNS_LOOKUP: async () => ['93.184.216.34'],
    })
    const app = createTestApp()
    const login = await callApi(app, env, '/api/login', { body: { username: 'admin', password: 'admin' } })
    const token = login.json.data.token as string

    const favicon = await callApi(app, env, '/api/panel/itemIcon/getSiteFavicon', {
      token,
      body: { url: 'https://example.com' },
    })
    expect(favicon.json.code).toBe(0)
    expect(favicon.json.data.pageTitle).toBe('Example Domain')
    expect(favicon.json.data.iconUrl.startsWith('/uploads/')).toBe(true)

    const candidates = await callApi(app, env, '/api/panel/icon/site/candidates', {
      token,
      body: { url: 'example.com' },
    })
    expect(candidates.json.code).toBe(0)
    expect(candidates.json.data.pageTitle).toBe('Example Domain')
    expect(candidates.json.data.items.length).toBeGreaterThan(0)
    const previewUrl = candidates.json.data.items[0].previewUrl as string
    const preview = await app.request(previewUrl, { method: 'GET' }, env)
    expect(preview.status).toBe(200)
    expect(preview.headers.get('x-content-type-options')).toBe('nosniff')
    const downloaded = await callApi(app, env, '/api/panel/icon/site/download', {
      token,
      body: { id: candidates.json.data.items[0].id },
    })
    expect(downloaded.json.code).toBe(0)
    expect(downloaded.json.data.src.startsWith('/uploads/')).toBe(true)

    const search = await callApi(app, env, '/api/panel/icon/iconify/search?q=home&limit=10', { token })
    expect(search.json.code).toBe(0)
    expect(search.json.data.items[0].prefix).toBe('mdi')
    expect(search.json.data.items[0].name).toBe('home')
    const iconPreview = await app.request('/api/panel/icon/iconify/preview/mdi/home', { method: 'GET' }, env)
    expect(iconPreview.status).toBe(200)
    expect(iconPreview.headers.get('content-type')).toContain('image/svg+xml')
    expect(iconPreview.headers.get('content-security-policy')).toContain('sandbox')
    const iconAgain = await app.request('/api/panel/icon/iconify/preview/mdi/home', { method: 'GET' }, env)
    expect(iconAgain.status).toBe(200)
    const iconDownload = await callApi(app, env, '/api/panel/icon/iconify/download', {
      token,
      body: { prefix: 'mdi', name: 'home' },
    })
    expect(iconDownload.json.code).toBe(0)
    expect(iconDownload.json.data.src.startsWith('/uploads/')).toBe(true)

    const ig = await callApi(app, env, '/api/panel/icon/igoutu/search?q=star&amount=10&offset=0', { token })
    expect(ig.json.code).toBe(0)
    expect(ig.json.data.items[0].id).toBe('12345')
    const igPreview = await app.request(ig.json.data.items[0].previewUrl, { method: 'GET' }, env)
    expect(igPreview.status).toBe(200)
    expect(igPreview.headers.get('content-type')).toContain('image/png')
    const igDownload = await callApi(app, env, '/api/panel/icon/igoutu/download', {
      token,
      body: { id: '12345', name: 'Star' },
    })
    expect(igDownload.json.code).toBe(0)
    expect(igDownload.json.data.src.startsWith('/uploads/')).toBe(true)
  })

  test('resolves DNS via DoH, follows safe redirects, truncates large HTML, and blocks unsafe redirects', async () => {
    expect(isBlockedIp('::ffff:127.0.0.1')).toBe(true)
    expect(isBlockedIp('::ffff:192.168.1.5')).toBe(true)
    expect(isBlockedIp('::ffff:93.184.216.34')).toBe(false)

    const dohAddrs = await dohDnsLookup('doh-test.example', (async (url: string) => {
      const isA = String(url).includes('type=A&') || String(url).endsWith('type=A')
      return new Response(JSON.stringify({
        Status: 0,
        Answer: isA ? [{ type: 1, data: '93.184.216.34' }] : [{ type: 28, data: '2606:2800:220:1:248:1893:25c8:1946' }],
      }), { status: 200, headers: { 'content-type': 'application/dns-json' } })
    }) as unknown as typeof fetch)
    expect(dohAddrs).toContain('93.184.216.34')

    const fetchedUrls: string[] = []
    const png = new Uint8Array([0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A])
    const bigHtml = `<!doctype html><html><head><title>Redirected Site</title><link rel="icon" href="/logo.png"></head><body>${'x'.repeat(600 * 1024)}</body></html>`
    const env = createTestEnv({
      DNS_LOOKUP: async (host) => {
        if (host === 'evil-internal.example')
          return ['10.0.0.5']
        return ['93.184.216.34']
      },
      ICON_FETCH: (async (url: string) => {
        const target = String(url)
        fetchedUrls.push(target)
        if (target === 'https://redirect.example/')
          return new Response('', { status: 301, headers: { location: 'https://www.redirect.example/' } })
        if (target === 'https://www.redirect.example/')
          return new Response(bigHtml, { status: 200, headers: { 'content-type': 'text/html' } })
        if (target === 'https://www.redirect.example/logo.png')
          return new Response(png, { status: 200, headers: { 'content-type': 'image/png' } })
        if (target === 'https://ssrf-redirect.example/')
          return new Response('', { status: 302, headers: { location: 'http://127.0.0.1/secret' } })
        if (target === 'https://waf-blocked.example/')
          return new Response('Forbidden', { status: 403 })
        if (target.startsWith('https://www.google.com/s2/favicons'))
          return new Response(png, { status: 200, headers: { 'content-type': 'image/png' } })
        return new Response('not found', { status: 404 })
      }) as unknown as typeof fetch,
    })
    const app = createTestApp()
    const login = await callApi(app, env, '/api/login', { body: { username: 'admin', password: 'admin' } })
    const token = login.json.data.token as string

    // 1. Safe redirect + >512KB HTML succeeds
    const redirected = await callApi(app, env, '/api/panel/icon/site/candidates', {
      token,
      body: { url: 'redirect.example' },
    })
    expect(redirected.json.code).toBe(0)
    expect(redirected.json.data.pageTitle).toBe('Redirected Site')
    expect(redirected.json.data.items.length).toBe(1)

    // 2. WAF 403 still recovers an icon via fallback
    const wafRes = await callApi(app, env, '/api/panel/icon/site/candidates', {
      token,
      body: { url: 'waf-blocked.example' },
    })
    expect(wafRes.json.code).toBe(0)
    expect(wafRes.json.data.items.length).toBe(1)

    // 3. Redirect to private IP is blocked and never requested
    const ssrfRes = await callApi(app, env, '/api/panel/itemIcon/getSiteFavicon', {
      token,
      body: { url: 'https://ssrf-redirect.example/' },
    })
    expect(ssrfRes.json.code).toBe(0)
    expect(ssrfRes.json.data.pageTitle).toBe('')
    expect(fetchedUrls).not.toContain('http://127.0.0.1/secret')
  })
})
