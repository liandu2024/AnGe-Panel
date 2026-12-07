import { createHash } from 'node:crypto'
import { describe, expect, test } from 'vitest'
import { isLoginRateLimited, recordLoginFailure } from '../src/rateLimit'
import { callApi, createTestApp, createTestEnv } from './helpers'

function tripleMd5(password: string) {
  const md5 = (value: string) => createHash('md5').update(value).digest('hex')
  return md5(md5(md5(password)))
}

describe('login rate limit', () => {
  test('11th failure from the same IP and username is rejected for 15 minutes', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    await callApi(app, env, '/api/openness/loginConfig')
    await env.DB.prepare(
      `INSERT INTO user (created_at, updated_at, username, password, name, status, role) VALUES (?, ?, ?, ?, ?, 1, 2)`,
    ).bind(new Date().toISOString(), new Date().toISOString(), 'rateuser', tripleMd5('correct'), 'Rate').run()

    for (let i = 0; i < 10; i++) {
      const res = await callApi(app, env, '/api/login', {
        ip: '203.0.113.10',
        body: { username: 'RateUser', password: 'wrong' },
      })
      expect(res.json.code).toBe(1003)
    }
    const blocked = await callApi(app, env, '/api/login', {
      ip: '203.0.113.10',
      body: { username: 'rateuser', password: 'wrong' },
    })
    expect(blocked.status).toBe(200)
    expect(blocked.json.code).toBe(-1)
    expect(blocked.json.msg).toBe('登录失败次数过多，请 15 分钟后再试')

    const otherUser = await callApi(app, env, '/api/login', {
      ip: '203.0.113.10',
      body: { username: 'admin', password: 'wrong' },
    })
    expect(otherUser.json.code).toBe(1003)
  })

  test('21st failure for the same username is rejected even from a new IP', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    await callApi(app, env, '/api/openness/loginConfig')
    await env.DB.prepare(
      `INSERT INTO user (created_at, updated_at, username, password, name, status, role) VALUES (?, ?, ?, ?, ?, 1, 2)`,
    ).bind(new Date().toISOString(), new Date().toISOString(), 'many', tripleMd5('correct'), 'Many').run()

    for (let i = 0; i < 20; i++) {
      const res = await callApi(app, env, '/api/login', {
        ip: `198.51.100.${i + 1}`,
        body: { username: 'many', password: 'wrong' },
      })
      expect(res.json.code).toBe(1003)
    }
    const blocked = await callApi(app, env, '/api/login', {
      ip: '198.51.100.250',
      body: { username: 'many', password: 'correct' },
    })
    expect(blocked.json.code).toBe(-1)
    expect(blocked.json.msg).toBe('登录失败次数过多，请 15 分钟后再试')
  })

  test('a successful login clears both failure windows', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    for (let i = 0; i < 9; i++) {
      const res = await callApi(app, env, '/api/login', {
        ip: '203.0.113.8',
        body: { username: 'admin', password: 'wrong' },
      })
      expect(res.json.code).toBe(1003)
    }
    const ok = await callApi(app, env, '/api/login', {
      ip: '203.0.113.8',
      body: { username: 'admin', password: 'admin' },
    })
    expect(ok.json.code).toBe(0)
    for (let i = 0; i < 9; i++) {
      const res = await callApi(app, env, '/api/login', {
        ip: '203.0.113.8',
        body: { username: 'admin', password: 'wrong' },
      })
      expect(res.json.code).toBe(1003)
    }
  })

  test('the 15 minute window expires and the counter starts over', async () => {
    const kv = createTestEnv().kv
    const now = Date.parse('2026-12-06T00:00:00Z')
    for (let i = 0; i < 10; i++)
      await recordLoginFailure(kv as any, '203.0.113.9', 'ada', now)
    expect(await isLoginRateLimited(kv as any, '203.0.113.9', 'ada', now + 1000)).toBe(true)
    expect(await isLoginRateLimited(kv as any, '203.0.113.9', 'ada', now + 15 * 60 * 1000 + 1)).toBe(false)
  })
})
