import { readFileSync } from 'node:fs'
import { describe, expect, test } from 'vitest'
import migrationSql from '../migrations/0001_init.sql'
import { callApi, createTestApp, createTestEnv } from './helpers'

describe('idempotent initialization', () => {
  test('empty database creates admin/admin once and does not reset a changed password', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    const first = await callApi(app, env, '/api/openness/loginConfig')
    const second = await callApi(app, env, '/api/openness/loginConfig')
    expect(first.json.code).toBe(0)
    expect(second.json.code).toBe(0)
    expect(first.json.data.loginCaptcha).toBe(false)
    expect(first.json.data.register).toEqual({ emailSuffix: '', openRegister: false })
    expect(first.json.data.publicVisitEnabled).toBe(false)
    expect(JSON.stringify(first.json.data)).not.toMatch(/default password/i)
    expect(JSON.stringify(first.json.data)).not.toMatch(/passwordChangeRequired/)

    const count = await env.DB.prepare('SELECT COUNT(*) AS n FROM user WHERE deleted_at IS NULL').first<{ n: number }>()
    expect(Number(count?.n)).toBe(1)

    const login = await callApi(app, env, '/api/login', {
      body: { username: 'admin', password: 'admin' },
    })
    expect(login.json.code).toBe(0)
    const info = await callApi(app, env, '/api/user/getInfo', {
      body: {},
      token: login.json.data.token,
    })
    expect(info.json.data.passwordChangeRequired).toBe(true)

    const changed = await callApi(app, env, '/api/user/updatePassword', {
      token: login.json.data.token,
      body: { oldPassword: 'admin', newPassword: 'admin-changed-1' },
    })
    expect(changed.json.code).toBe(0)

    await callApi(app, env, '/api/openness/loginConfig')
    const stale = await callApi(app, env, '/api/login', {
      body: { username: 'admin', password: 'admin' },
    })
    expect(stale.json.code).toBe(1003)
    const fresh = await callApi(app, env, '/api/login', {
      body: { username: 'admin', password: 'admin-changed-1' },
    })
    expect(fresh.json.code).toBe(0)
    const after = await callApi(app, env, '/api/user/getInfo', {
      body: {},
      token: fresh.json.data.token,
    })
    expect(after.json.data.passwordChangeRequired).toBe(false)
    const countAgain = await env.DB.prepare('SELECT COUNT(*) AS n FROM user WHERE deleted_at IS NULL').first<{ n: number }>()
    expect(Number(countAgain?.n)).toBe(1)
  })

  test('ADMIN_USERNAME and ADMIN_PASSWORD seed a single custom admin', async () => {
    const env = createTestEnv({
      ADMIN_USERNAME: 'root',
      ADMIN_PASSWORD: 'root-pass-1',
    })
    const app = createTestApp()
    await callApi(app, env, '/api/openness/loginConfig')
    await callApi(app, env, '/api/openness/loginConfig')
    const rows = await env.DB.prepare('SELECT username, role, status FROM user WHERE deleted_at IS NULL').all<{ username: string, role: number, status: number }>()
    expect(rows.results).toEqual([{ username: 'root', role: 1, status: 1 }])
    const custom = await callApi(app, env, '/api/login', {
      body: { username: 'root', password: 'root-pass-1' },
    })
    expect(custom.json.code).toBe(0)
    const info = await callApi(app, env, '/api/user/getInfo', {
      body: {},
      token: custom.json.data.token,
    })
    expect(info.json.data.passwordChangeRequired).toBe(false)
    const builtin = await callApi(app, env, '/api/login', {
      body: { username: 'admin', password: 'admin' },
    })
    expect(builtin.json.code).toBe(1003)
  })

  test('auto-init uses prepared batch statements instead of multiline D1.exec', async () => {
    const env = createTestEnv()
    ;(env.DB as unknown as { exec: (sql: string) => Promise<unknown> }).exec = async () => {
      throw new Error('D1.exec rejects multiline DDL in production')
    }
    const app = createTestApp()
    const res = await callApi(app, env, '/api/openness/loginConfig')
    expect(res.json.code).toBe(0)
    const tables = await env.DB.prepare(
      `SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'`,
    ).all<{ name: string }>()
    expect(tables.results.map(r => r.name).sort()).toEqual([
      'file',
      'item_icon',
      'item_icon_group',
      'module_config',
      'notice',
      'system_setting',
      'user',
      'user_config',
    ])
  })

  test('migration creates the eight AutoMigrate tables and does not reference seed or uploads', () => {
    const sql = migrationSql.toLowerCase()
    for (const table of ['user', 'system_setting', 'item_icon', 'user_config', 'file', 'item_icon_group', 'module_config', 'notice'])
      expect(sql).toContain(`create table if not exists ${table}`)
    expect(sql).toContain('deleted_at')
    expect(sql).toContain('idx_username_password')
    expect(sql).not.toContain('seed/')
    expect(sql).not.toContain('uploads/')
    const asset = readFileSync(new URL('../../assets/version', import.meta.url), 'utf8').trim()
    expect(asset).toBe('234|2.34')
  })
})
