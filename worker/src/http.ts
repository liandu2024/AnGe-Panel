import type { Context } from 'hono'
import type { AppVariables, Env } from './env'

export type AppContext = Context<{ Bindings: Env, Variables: AppVariables }>

const ERROR_CODE_MAP: Record<number, string> = {
  1000: 'Not logged in yet',
  1003: 'Incorrect username or password',
  1004: 'Account disabled or not activated',
  1005: 'No current permission for operation',
  1006: 'Account does not exist',
  1007: 'Old password error',
  1200: 'Database error',
  1201: 'Please keep at least one',
  1202: 'No data record found',
  1300: 'Upload failed',
  1301: 'Unsupported file format',
  1400: 'Parameter format error',
}

export function api(c: AppContext, code: number, msg: string, data?: unknown) {
  c.header('Cache-Control', 'no-store')
  const body: Record<string, unknown> = { code, msg }
  if (data !== undefined)
    body.data = data
  return c.json(body, 200)
}

export function ok(c: AppContext, data?: unknown) {
  return data === undefined ? api(c, 0, 'OK') : api(c, 0, 'OK', data)
}

export function okList(c: AppContext, list: unknown, count: number) {
  return api(c, 0, 'OK', { list, count })
}

export function errorByCode(c: AppContext, code: number) {
  return api(c, code, ERROR_CODE_MAP[code] ?? 'Server error')
}

export function errorMsg(c: AppContext, msg: string) {
  return api(c, -1, msg)
}

export function errorCode(c: AppContext, code: number, msg: string, data?: unknown) {
  return api(c, code, msg, data)
}

export function errorParam(c: AppContext, detail: string) {
  return api(c, -1, `Parameter format error [${detail}]`)
}

export function errorDatabase(c: AppContext) {
  return api(c, 1200, 'Server error[Database error]')
}

export async function readJson(c: AppContext): Promise<Record<string, unknown> | null> {
  try {
    const body = await c.req.json()
    if (!body || typeof body !== 'object' || Array.isArray(body))
      return {}
    return body as Record<string, unknown>
  }
  catch {
    return null
  }
}

export function text(value: unknown) {
  return typeof value === 'string' ? value : ''
}

export function runeLength(value: string) {
  return Array.from(value).length
}

export function asNumber(value: unknown) {
  if (typeof value === 'bigint')
    return Number(value)
  if (typeof value === 'number' && Number.isFinite(value))
    return value
  if (typeof value === 'string' && value.trim() !== '') {
    const parsed = Number(value)
    return Number.isFinite(parsed) ? parsed : 0
  }
  return 0
}

export function clientIp(c: AppContext) {
  const cf = c.req.header('CF-Connecting-IP')?.trim()
  if (cf)
    return cf
  return '0.0.0.0'
}

export function wantsEnglish(c: AppContext) {
  return (c.req.header('lang') ?? '').trim().toLowerCase().startsWith('en')
}

export function randomFrom(alphabet: string, count: number) {
  const bytes = new Uint8Array(count)
  crypto.getRandomValues(bytes)
  let out = ''
  for (let i = 0; i < count; i++)
    out += alphabet[bytes[i] % alphabet.length]
  return out
}

export function randomHex(byteLength: number) {
  const bytes = new Uint8Array(byteLength)
  crypto.getRandomValues(bytes)
  let out = ''
  for (const byte of bytes)
    out += byte.toString(16).padStart(2, '0')
  return out
}
