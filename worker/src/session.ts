import { safeEqual } from './password'

export function encodeSessionValue(bToken: string, issuedAtMs: number) {
  return `v2|${Math.floor(issuedAtMs / 1000)}|${bToken}`
}

export function parseSessionValue(raw: string) {
  if (!raw)
    return { bToken: '', valid: false }
  if (raw.startsWith('v2|')) {
    const first = raw.indexOf('|')
    const second = raw.indexOf('|', first + 1)
    if (second <= first)
      return { bToken: '', valid: false }
    const ts = Number(raw.slice(first + 1, second))
    const bToken = raw.slice(second + 1)
    if (!Number.isInteger(ts) || ts <= 0 || !bToken)
      return { bToken: '', valid: false }
    return { bToken, valid: true }
  }
  return { bToken: raw, valid: true }
}

export function sessionKey(cToken: string) {
  return `session:${cToken}`
}

async function hmacHex(secret: string, value: string) {
  const key = await crypto.subtle.importKey(
    'raw',
    new TextEncoder().encode(secret),
    { name: 'HMAC', hash: 'SHA-256' },
    false,
    ['sign'],
  )
  const signature = await crypto.subtle.sign('HMAC', key, new TextEncoder().encode(value))
  return [...new Uint8Array(signature)].map(byte => byte.toString(16).padStart(2, '0')).join('')
}

export async function saveSession(kv: { put(key: string, value: string): Promise<void> }, cToken: string, bToken: string, issuedAtMs: number, secret?: string) {
  const value = encodeSessionValue(bToken, issuedAtMs)
  await kv.put(sessionKey(cToken), value)
  const trimmed = secret?.trim() ?? ''
  if (trimmed)
    await kv.put(`session-mac:${cToken}`, await hmacHex(trimmed, value))
}

export async function readSession(kv: { get(key: string): Promise<string | null>, delete(key: string): Promise<void> }, cToken: string, secret?: string) {
  const value = await kv.get(sessionKey(cToken))
  if (!value)
    return null
  const trimmed = secret?.trim() ?? ''
  if (trimmed) {
    const mac = await kv.get(`session-mac:${cToken}`)
    const expected = await hmacHex(trimmed, value)
    if (!mac || !safeEqual(mac, expected))
      return null
  }
  return value
}

export async function deleteSession(kv: { delete(key: string): Promise<void> }, cToken: string) {
  await kv.delete(sessionKey(cToken))
  await kv.delete(`session-mac:${cToken}`)
}
