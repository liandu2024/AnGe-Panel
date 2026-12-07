import { readFileSync } from 'node:fs'
import { describe, expect, test } from 'vitest'
import { callApi, createTestApp, createTestEnv, d1QueryCount, resetD1Queries } from './helpers'

function workerFirstRoutes(source: string) {
  const match = source.match(/run_worker_first\s*=\s*(\[[^\]]*\])/)
  return match?.[1] ?? ''
}

describe('Workers Free plan limits', () => {
  test('static assets are not routed through the Worker', () => {
    for (const file of ['../../wrangler.toml', '../../wrangler.toml.example']) {
      const source = readFileSync(new URL(file, import.meta.url), 'utf8')
      expect(source).not.toMatch(/run_worker_first\s*=\s*true/)
      const routes = workerFirstRoutes(source)
      expect(routes).toContain('"/api/*"')
      expect(routes).toContain('"/uploads/*"')
      expect(source).not.toMatch(/cpu_ms/)
    }
  })

  test('sorting many icons uses one D1 batch instead of one query per row', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    const login = await callApi(app, env, '/api/login', { body: { username: 'admin', password: 'admin' } })
    const token = login.json.data.token as string
    const groups = await callApi(app, env, '/api/panel/itemIconGroup/getList', { token, body: {} })
    const groupId = groups.json.data.list[0].id as number
    resetD1Queries(env)
    const sortItems = Array.from({ length: 60 }, (_, index) => ({ id: index + 1, sort: index }))
    const sorted = await callApi(app, env, '/api/panel/itemIcon/saveSort', {
      token,
      body: { itemIconGroupId: groupId, sortItems },
    })
    expect(sorted.json.code).toBe(0)
    expect(d1QueryCount(env)).toBeLessThanOrEqual(5)
  })

  test('deleting many users stays inside the free D1 query budget', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    const login = await callApi(app, env, '/api/login', { body: { username: 'admin', password: 'admin' } })
    const token = login.json.data.token as string
    resetD1Queries(env)
    const deleted = await callApi(app, env, '/api/panel/users/deletes', {
      token,
      body: { userIds: Array.from({ length: 10 }, (_, index) => index + 2) },
    })
    expect(deleted.json.code).toBe(0)
    expect(d1QueryCount(env)).toBeLessThanOrEqual(5)
  })

  test('an upload larger than 24MB is rejected before it is stored', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    const login = await callApi(app, env, '/api/login', { body: { username: 'admin', password: 'admin' } })
    const res = await app.request('/api/file/uploadImg', {
      method: 'POST',
      headers: {
        token: login.json.data.token as string,
        'content-type': 'multipart/form-data; boundary=x',
        'content-length': String(30 * 1024 * 1024),
      },
      body: '--x--',
    }, env)
    const json = await res.json() as { code: number, msg: string }
    expect(json.code).not.toBe(0)
    expect(json.msg).toMatch(/24/)
  })
})
