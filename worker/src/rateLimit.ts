export const LOGIN_FAIL_WINDOW_MS = 15 * 60 * 1000
export const LOGIN_MAX_FAILS_PER_IP = 10
export const LOGIN_MAX_FAILS_PER_USER = 20

export interface RateLimitKV {
  get(key: string): Promise<string | null>
  put(key: string, value: string, opts?: { expirationTtl?: number }): Promise<void>
  delete(key: string): Promise<void>
}

interface AttemptRecord {
  fails: number
  windowEnd: number
}

export function loginIpKey(ip: string, username: string) {
  return `login:fail:${ip.trim()}|${username.trim().toLowerCase()}`
}

export function loginUserKey(username: string) {
  return `login:fail:user:${username.trim().toLowerCase()}`
}

async function readRecord(kv: RateLimitKV, key: string, now: number): Promise<AttemptRecord | null> {
  const raw = await kv.get(key)
  if (!raw)
    return null
  try {
    const parsed = JSON.parse(raw) as AttemptRecord
    if (!parsed || typeof parsed.fails !== 'number' || typeof parsed.windowEnd !== 'number')
      return null
    if (now > parsed.windowEnd)
      return null
    return parsed
  }
  catch {
    return null
  }
}

async function writeRecord(kv: RateLimitKV, key: string, record: AttemptRecord, now: number) {
  const ttl = Math.max(60, Math.ceil((record.windowEnd - now) / 1000))
  await kv.put(key, JSON.stringify(record), { expirationTtl: ttl })
}

async function bump(kv: RateLimitKV, key: string, now: number) {
  const current = await readRecord(kv, key, now)
  const next: AttemptRecord = current
    ? { fails: current.fails + 1, windowEnd: current.windowEnd }
    : { fails: 1, windowEnd: now + LOGIN_FAIL_WINDOW_MS }
  await writeRecord(kv, key, next, now)
}

export async function isLoginRateLimited(kv: RateLimitKV, ip: string, username: string, now: number) {
  const ipRecord = await readRecord(kv, loginIpKey(ip, username), now)
  const userRecord = await readRecord(kv, loginUserKey(username), now)
  return (ipRecord?.fails ?? 0) >= LOGIN_MAX_FAILS_PER_IP || (userRecord?.fails ?? 0) >= LOGIN_MAX_FAILS_PER_USER
}

export async function recordLoginFailure(kv: RateLimitKV, ip: string, username: string, now: number) {
  await bump(kv, loginIpKey(ip, username), now)
  await bump(kv, loginUserKey(username), now)
}

export async function clearLoginFailure(kv: RateLimitKV, ip: string, username: string) {
  await kv.delete(loginIpKey(ip, username))
  await kv.delete(loginUserKey(username))
}

function passwordKey(userId: number) {
  return `pwd:fail:${userId}`
}

export async function isPasswordRateLimited(kv: RateLimitKV, userId: number, now: number) {
  const record = await readRecord(kv, passwordKey(userId), now)
  return (record?.fails ?? 0) >= LOGIN_MAX_FAILS_PER_IP
}

export async function recordPasswordFailure(kv: RateLimitKV, userId: number, now: number) {
  await bump(kv, passwordKey(userId), now)
}

export async function clearPasswordFailure(kv: RateLimitKV, userId: number) {
  await kv.delete(passwordKey(userId))
}
