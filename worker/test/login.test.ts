import { createHash } from 'node:crypto'
import { describe, expect, test } from 'vitest'
import { callApi, createTestApp, createTestEnv } from './helpers'

function tripleMd5(password: string) {
  const md5 = (value: string) => createHash('md5').update(value).digest('hex')
  return md5(md5(md5(password)))
}

describe('login and session', () => {
  test('default admin logs in with code 0 and a session cToken', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    const res = await callApi(app, env, '/api/login', {
      body: { username: 'admin', password: 'admin' },
    })

    expect(res.status).toBe(200)
    expect(res.json.code).toBe(0)
    expect(res.json.msg).toBe('OK')
    expect(res.json.data.username).toBe('admin')
    expect(res.json.data.role).toBe(1)
    expect(res.json.data.status).toBe(1)
    expect(res.json.data.password).toBe('')
    expect(res.json.data.token).toMatch(/^[a-f0-9]{64}$/)
    expect(res.headers.get('x-content-type-options')).toBe('nosniff')

    const row = await env.DB.prepare('SELECT token, password FROM user WHERE username = ?').bind('admin').first<{ token: string, password: string }>()
    expect(row?.token).toMatch(/^[a-z0-9]{32}$/)
    expect(res.json.data.token).not.toBe(row?.token)
    expect(row?.password.startsWith('pbkdf2$sha256$')).toBe(true)
    expect(row?.password.length).toBeLessThanOrEqual(128)

    const stored = await env.kv.get(`session:${res.json.data.token}`)
    expect(stored).toMatch(new RegExp(`^v2\\|\\d+\\|${row?.token}$`))

    const info = await callApi(app, env, '/api/user/getInfo', {
      body: {},
      token: res.json.data.token,
    })
    expect(info.json.code).toBe(0)
    expect(info.json.data.id).toBe(1)
    expect(info.json.data.role).toBe(1)
  })

  test('wrong password and unknown user both return 1003', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    const wrong = await callApi(app, env, '/api/login', {
      body: { username: 'admin', password: 'nope' },
    })
    expect(wrong.status).toBe(200)
    expect(wrong.json.code).toBe(1003)
    expect(wrong.json.msg).toBe('Incorrect username or password')
    expect(wrong.json.data).toBeUndefined()

    const missing = await callApi(app, env, '/api/login', {
      body: { username: 'nobody', password: 'admin' },
    })
    expect(missing.json.code).toBe(1003)
    expect(missing.json.msg).toBe('Incorrect username or password')
  })

  test('disabled account returns 1004 and does not issue a session', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    await callApi(app, env, '/api/openness/loginConfig')
    await env.DB.prepare('UPDATE user SET status = 2 WHERE username = ?').bind('admin').run()
    const res = await callApi(app, env, '/api/login', {
      body: { username: 'admin', password: 'admin' },
    })
    expect(res.json.code).toBe(1004)
    expect(res.json.msg).toBe('Account disabled or not activated')
    expect(res.json.data).toBeUndefined()
  })

  test('auth reads the token header and ignores Authorization', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    const login = await callApi(app, env, '/api/login', {
      body: { username: 'admin', password: 'admin' },
    })
    const bearerOnly = await callApi(app, env, '/api/user/getInfo', {
      body: {},
      headers: { Authorization: `Bearer ${login.json.data.token}` },
    })
    expect(bearerOnly.json.code).toBe(1000)
    expect(bearerOnly.json.msg).toBe('Not logged in yet')

    const withToken = await callApi(app, env, '/api/user/getInfo', {
      body: {},
      token: login.json.data.token,
      headers: { Authorization: 'Bearer not-the-session' },
    })
    expect(withToken.json.code).toBe(0)
  })

  test('missing token is 1000 and an unknown or logged-out token is 1001', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    const missing = await callApi(app, env, '/api/logout', { body: {} })
    expect(missing.json.code).toBe(1000)
    expect(missing.json.msg).toBe('Not logged in yet')

    const bogus = await callApi(app, env, '/api/logout', { body: {}, token: 'deadbeef' })
    expect(bogus.json.code).toBe(1001)
    expect(bogus.json.msg).toBe('Server error')

    const login = await callApi(app, env, '/api/login', {
      body: { username: 'admin', password: 'admin' },
    })
    const out = await callApi(app, env, '/api/logout', { body: {}, token: login.json.data.token })
    expect(out.json.code).toBe(0)
    expect(out.json.msg).toBe('OK')
    expect(out.json.data).toBeUndefined()

    const again = await callApi(app, env, '/api/user/getInfo', {
      body: {},
      token: login.json.data.token,
    })
    expect(again.json.code).toBe(1001)
  })

  test('login captcha returns 1101 then 1102, and a matching one-time code can log in', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    await callApi(app, env, '/api/openness/loginConfig')
    await env.DB.prepare(
      `INSERT INTO system_setting (config_name, config_value) VALUES (?, ?)`,
    ).bind('system_application', JSON.stringify({ loginCaptcha: true, openRegister: false, emailSuffix: '', webSiteUrl: '' })).run()

    const need = await callApi(app, env, '/api/login', {
      body: { username: 'admin', password: 'admin' },
    })
    expect(need.json.code).toBe(1101)
    expect(need.json.msg).toBe('verification required')
    expect(need.json.data.verificationId).toMatch(/^[A-Za-z0-9]+$/)
    const id = need.json.data.verificationId as string

    const image = await app.request(`/api/captcha/getImageByCaptchaId/${id}/200/60`, { method: 'GET' }, env)
    expect(image.status).toBe(200)
    expect(image.headers.get('content-type')).toContain('image/svg+xml')
    const svg = await image.text()
    expect(svg).toContain('<svg')
    expect(env.kv.ttls.get(`captcha:${id}`)).toBe(300)
    const code = await env.kv.get(`captcha:${id}`)
    expect(code).toMatch(/^[a-z0-9]{4}$/)

    const bad = await callApi(app, env, '/api/login', {
      body: { username: 'admin', password: 'admin', verificationId: id, vcode: 'zzzz' },
    })
    expect(bad.json.code).toBe(1102)
    expect(bad.json.msg).toBe('verification failed')

    const image2 = await app.request(`/api/captcha/getImageByCaptchaId/${id}/200/60`, { method: 'GET' }, env)
    expect(image2.status).toBe(200)
    const code2 = await env.kv.get(`captcha:${id}`) ?? ''
    const ok = await callApi(app, env, '/api/login', {
      body: { username: 'admin', password: 'admin', verificationId: id, vcode: code2.toUpperCase() },
    })
    expect(ok.json.code).toBe(0)

    const reused = await callApi(app, env, '/api/login', {
      body: { username: 'admin', password: 'admin', verificationId: id, vcode: code2 },
    })
    expect(reused.json.code).toBe(1102)
  })

  test('legacy triple-MD5 upgrades to PBKDF2 and bcrypt asks for a D1 reset', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    await callApi(app, env, '/api/openness/loginConfig')

    const md5Hash = tripleMd5('legacy-pass')
    await env.DB.prepare(
      `INSERT INTO user (created_at, updated_at, username, password, name, status, role, mail) VALUES (?, ?, ?, ?, ?, 1, 2, ?)`,
    ).bind(new Date().toISOString(), new Date().toISOString(), 'legacy', md5Hash, 'Legacy', 'legacy@example.com').run()

    const bcryptHash = '$2y$10$abcdefghijklmnopqrstuu0123456789ABCDEFGHIJKLMNOPQRSTU'
    await env.DB.prepare(
      `INSERT INTO user (created_at, updated_at, username, password, name, status, role, mail) VALUES (?, ?, ?, ?, ?, 1, 2, ?)`,
    ).bind(new Date().toISOString(), new Date().toISOString(), 'bcryptuser', bcryptHash, 'Bcrypt', 'bcrypt@example.com').run()

    const md5Login = await callApi(app, env, '/api/login', {
      body: { username: 'legacy', password: 'legacy-pass' },
    })
    expect(md5Login.json.code).toBe(0)
    const md5Row = await env.DB.prepare('SELECT password FROM user WHERE username = ?').bind('legacy').first<{ password: string }>()
    expect(md5Row?.password.startsWith('pbkdf2$sha256$10000$')).toBe(true)

    const bcryptLogin = await callApi(app, env, '/api/login', {
      body: { username: 'bcryptuser', password: 'bcrypt-pass' },
    })
    expect(bcryptLogin.json.code).toBe(1008)
    expect(bcryptLogin.json.msg).toMatch(/免费版|Free/)
    expect(bcryptLogin.json.msg).toMatch(/DEPLOY_CLOUDFLARE\.md/)
    const bcryptRow = await env.DB.prepare('SELECT password FROM user WHERE username = ?').bind('bcryptuser').first<{ password: string }>()
    expect(bcryptRow?.password).toBe(bcryptHash)

    const again = await callApi(app, env, '/api/login', {
      body: { username: 'legacy', password: 'legacy-pass' },
    })
    expect(again.json.code).toBe(0)
  })
})
