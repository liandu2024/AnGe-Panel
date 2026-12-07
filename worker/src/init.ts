import type { D1Database } from '@cloudflare/workers-types'
import migrationSql from '../migrations/0001_init.sql'
import type { Env } from './env'
import { hashPassword } from './password'
import { countActiveUsers, upsertSetting } from './users'

async function tableExists(db: D1Database, name: string) {
  const row = await db.prepare(
    `SELECT name FROM sqlite_master WHERE type = 'table' AND name = ? LIMIT 1`,
  ).bind(name).first<{ name: string }>()
  return Boolean(row?.name)
}

function splitSqlStatements(sql: string): string[] {
  return sql
    .split(';')
    .map(statement => statement.trim())
    .filter(Boolean)
}

export async function ensureInit(env: Env) {
  if (!await tableExists(env.DB, 'user')) {
    const statements = splitSqlStatements(migrationSql)
      .map(statement => env.DB.prepare(statement).bind())
    if (statements.length > 0)
      await env.DB.batch(statements)
  }
  await ensureAdmin(env)
}

async function ensureAdmin(env: Env) {
  if (await countActiveUsers(env.DB) > 0)
    return

  const customUser = env.ADMIN_USERNAME?.trim() ?? ''
  const customPass = env.ADMIN_PASSWORD ?? ''
  const useCustom = customUser !== '' && customPass !== ''
  const username = useCustom ? customUser : 'admin'
  const password = useCustom ? customPass : 'admin'
  const now = new Date().toISOString()
  const hash = await hashPassword(password)
  const name = useCustom ? Array.from(username).slice(0, 20).join('') : '管理员'
  const mail = useCustom ? `${username.slice(0, 30)}@example.com` : 'admin@example.com'
  try {
    await env.DB.prepare(
      `INSERT INTO user (created_at, updated_at, username, password, name, head_image, status, role, mail, referral_code, token)
       VALUES (?, ?, ?, ?, ?, '', 1, 1, ?, '', '')`,
    ).bind(now, now, username, hash, name, mail).run()
  }
  catch (error) {
    if (await countActiveUsers(env.DB) > 0)
      return
    throw error
  }

  if (!useCustom) {
    await upsertSetting(env.DB, 'cf_default_password', '1')
    console.warn('AnGe-Panel: created the default admin account. Change its password before exposing this panel.')
  }
  if (!env.RESEND_API_KEY?.trim())
    await upsertSetting(env.DB, 'cf_email_notice', 'Resend is unconfigured; email sending is skipped.')
  if (!env.SESSION_SECRET?.trim())
    await upsertSetting(env.DB, 'cf_session_notice', 'SESSION_SECRET is unset. Sessions still use random cTokens stored in KV.')
}
