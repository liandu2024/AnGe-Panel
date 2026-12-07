import type { D1Database } from '@cloudflare/workers-types'
import type { UserRow } from './env'
import { asNumber } from './http'

export function asUser(row: Record<string, unknown> | null): UserRow | null {
  if (!row)
    return null
  return {
    id: asNumber(row.id),
    created_at: String(row.created_at ?? ''),
    updated_at: String(row.updated_at ?? ''),
    deleted_at: row.deleted_at == null || row.deleted_at === '' ? null : String(row.deleted_at),
    username: String(row.username ?? ''),
    password: String(row.password ?? ''),
    name: String(row.name ?? ''),
    head_image: String(row.head_image ?? ''),
    status: asNumber(row.status),
    role: asNumber(row.role),
    mail: String(row.mail ?? ''),
    referral_code: String(row.referral_code ?? ''),
    token: String(row.token ?? ''),
  }
}

export async function findUserByUsername(db: D1Database, username: string) {
  const row = await db.prepare(
    'SELECT * FROM user WHERE username = ? AND deleted_at IS NULL LIMIT 1',
  ).bind(username).first<Record<string, unknown>>()
  return asUser(row)
}

export async function findUserById(db: D1Database, id: number) {
  const row = await db.prepare(
    'SELECT * FROM user WHERE id = ? AND deleted_at IS NULL LIMIT 1',
  ).bind(id).first<Record<string, unknown>>()
  return asUser(row)
}

export async function findUserByToken(db: D1Database, token: string) {
  if (!token)
    return null
  const row = await db.prepare(
    'SELECT * FROM user WHERE token = ? AND deleted_at IS NULL LIMIT 1',
  ).bind(token).first<Record<string, unknown>>()
  return asUser(row)
}

export async function getSetting(db: D1Database, name: string) {
  const row = await db.prepare(
    'SELECT config_value FROM system_setting WHERE config_name = ? LIMIT 1',
  ).bind(name).first<{ config_value: string }>()
  return row?.config_value ?? null
}

export async function upsertSetting(db: D1Database, name: string, value: string) {
  const existing = await db.prepare(
    'SELECT id FROM system_setting WHERE config_name = ? LIMIT 1',
  ).bind(name).first<{ id: number }>()
  if (!existing) {
    await db.prepare(
      'INSERT INTO system_setting (config_name, config_value) VALUES (?, ?)',
    ).bind(name, value).run()
    return
  }
  await db.prepare(
    'UPDATE system_setting SET config_value = ? WHERE id = ?',
  ).bind(value, existing.id).run()
}

export async function countActiveUsers(db: D1Database) {
  const row = await db.prepare(
    'SELECT COUNT(*) AS n FROM user WHERE deleted_at IS NULL',
  ).first<{ n: number }>()
  return asNumber(row?.n)
}
