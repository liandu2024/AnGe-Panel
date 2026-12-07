import { describe, expect, test } from 'vitest'
import { callApi, createTestApp, createTestEnv } from './helpers'

describe('permission isolation', () => {
  test('non-admin is rejected with 1005 and admin can list users', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    const adminLogin = await callApi(app, env, '/api/login', {
      body: { username: 'admin', password: 'admin' },
    })
    expect(adminLogin.json.code).toBe(0)
    const adminToken = adminLogin.json.data.token as string

    const created = await callApi(app, env, '/api/panel/users/create', {
      token: adminToken,
      body: { username: 'member', password: 'member-pass', name: 'Member', role: 2 },
    })
    expect(created.json.code).toBe(0)
    expect(created.json.data.userId).toBeGreaterThan(1)

    const memberLogin = await callApi(app, env, '/api/login', {
      body: { username: 'member', password: 'member-pass' },
    })
    expect(memberLogin.json.code).toBe(0)
    expect(memberLogin.json.data.role).toBe(2)
    const memberToken = memberLogin.json.data.token as string

    const denied = await callApi(app, env, '/api/panel/users/getList', {
      token: memberToken,
      body: { page: 1, limit: 10 },
    })
    expect(denied.status).toBe(200)
    expect(denied.json.code).toBe(1005)

    const allowed = await callApi(app, env, '/api/panel/users/getList', {
      token: adminToken,
      body: { page: 1, limit: 10, keyword: 'mem' },
    })
    expect(allowed.json.code).toBe(0)
    expect(allowed.json.data.count).toBe(1)
    expect(allowed.json.data.list[0].username).toBe('member')
    expect(allowed.json.data.list[0].password).toBe('')
    expect(allowed.json.data.list[0].token).toBe('')

    const anon = await callApi(app, env, '/api/panel/users/getList', { body: { page: 1, limit: 10 } })
    expect(anon.json.code).toBe(1000)

    const applyDenied = await callApi(app, env, '/api/system/update/apply', {
      token: memberToken,
      body: {},
    })
    expect(applyDenied.json.code).toBe(1005)

    const applyDisabled = await callApi(app, env, '/api/system/update/apply', {
      token: adminToken,
      body: {},
      headers: { lang: 'en-US' },
    })
    expect(applyDisabled.json.code).toBe(-1)
    expect(applyDisabled.json.msg).toMatch(/Cloudflare Workers/i)
    expect(applyDisabled.json.msg).not.toMatch(/restarting/i)

    const applyZh = await callApi(app, env, '/api/system/update/apply', {
      token: adminToken,
      body: {},
      headers: { lang: 'zh-CN' },
    })
    expect(applyZh.json.code).toBe(-1)
    expect(applyZh.json.msg).toMatch(/不支持在线/)
  })

  test('dead /admin paths from the Vue client are not implemented', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    const login = await callApi(app, env, '/api/login', {
      body: { username: 'admin', password: 'admin' },
    })
    const res = await callApi(app, env, '/api/admin/systemSetting/getEmail', {
      token: login.json.data.token,
      body: {},
    })
    expect(res.json.code).not.toBe(0)
  })
})
