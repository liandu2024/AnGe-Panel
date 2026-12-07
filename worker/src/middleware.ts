import type { MiddlewareHandler } from 'hono'
import type { AppVariables, Env } from './env'
import { errorByCode, errorCode } from './http'
import { deleteSession, parseSessionValue, readSession } from './session'
import { findUserById, findUserByToken, getSetting } from './users'

type Handler = MiddlewareHandler<{ Bindings: Env, Variables: AppVariables }>

function kv(c: { env: Env }) {
  return {
    get: (key: string) => c.env.KV.get(key),
    put: (key: string, value: string) => c.env.KV.put(key, value),
    delete: (key: string) => c.env.KV.delete(key),
  }
}

export const requireLogin: Handler = async (c, next) => {
  const cToken = c.req.header('token')?.trim() ?? ''
  if (!cToken)
    return errorByCode(c, 1000)
  const raw = await readSession(kv(c), cToken, c.env.SESSION_SECRET)
  if (!raw)
    return errorByCode(c, 1001)
  const parsed = parseSessionValue(raw)
  if (!parsed.valid || !parsed.bToken) {
    await deleteSession(kv(c), cToken)
    return errorByCode(c, 1001)
  }
  const user = await findUserByToken(c.env.DB, parsed.bToken)
  if (!user || !user.token) {
    // Checked-in lang files have no login.err_token_expire entry, so Go returns an empty message.
    return errorCode(c, 1001, '')
  }
  if (user.status !== 1) {
    await deleteSession(kv(c), cToken)
    return errorByCode(c, 1004)
  }
  c.set('user', user)
  c.set('cToken', cToken)
  c.set('visitMode', 0)
  await next()
}

export const requireAdmin: Handler = async (c, next) => {
  const user = c.get('user')
  if (!user || user.role !== 1) {
    // Go AdminInterceptor uses lang common.no_access, which is empty in the checked-in lang files.
    return errorCode(c, 1005, '')
  }
  await next()
}

async function publicUserId(db: Env['DB']) {
  const raw = await getSetting(db, 'panel_public_user_id')
  if (!raw)
    return null
  try {
    const parsed = JSON.parse(raw) as unknown
    return typeof parsed === 'number' && parsed > 0 ? parsed : null
  }
  catch {
    return null
  }
}

export const publicMode: Handler = async (c, next) => {
  const cToken = c.req.header('token')?.trim() ?? ''
  if (cToken) {
    const raw = await readSession(kv(c), cToken, c.env.SESSION_SECRET)
    if (raw) {
      const parsed = parseSessionValue(raw)
      if (!parsed.valid) {
        await deleteSession(kv(c), cToken)
      }
      else if (parsed.bToken) {
        const user = await findUserByToken(c.env.DB, parsed.bToken)
        if (user && user.status === 1) {
          c.set('user', user)
          c.set('cToken', cToken)
          c.set('visitMode', 0)
          await next()
          return
        }
        if (user && user.status !== 1)
          await deleteSession(kv(c), cToken)
      }
    }
  }

  const userId = await publicUserId(c.env.DB)
  if (userId) {
    const user = await findUserById(c.env.DB, userId)
    if (user && user.status === 1) {
      c.set('user', user)
      c.set('visitMode', 1)
      await next()
      return
    }
  }
  return errorCode(c, 1001, '')
}

export { publicUserId }
