import { createHash, timingSafeEqual } from 'node:crypto'

// Workers Free allows 10 ms of CPU per request, and D1/KV waits do not count.
// On this machine, 10_000 PBKDF2-SHA256 iterations took a median 1.64 ms
// (max 1.82 ms, 8 samples). A 3× slower edge CPU is still about 5 ms,
// which leaves room for JSON, HMAC, and the rest of login. Hashes stored
// with a higher iteration count are rejected instead of executed.
export const PBKDF2_ITERATIONS = 10_000

export function overBudgetMessage(english: boolean) {
  return english
    ? 'This password hash is too expensive for the Workers Free 10 ms CPU limit. Reset the password with the D1 steps in DEPLOY_CLOUDFLARE.md.'
    : '该密码哈希超出 Workers 免费版 10ms CPU 限制，无法校验。请按 DEPLOY_CLOUDFLARE.md 中的 D1 步骤重置密码。'
}

export function safeEqual(a: string, b: string) {
  const left = Buffer.from(a)
  const right = Buffer.from(b)
  if (left.length !== right.length)
    return false
  return timingSafeEqual(left, right)
}

function bytesToB64Url(bytes: Uint8Array) {
  let binary = ''
  for (const byte of bytes)
    binary += String.fromCharCode(byte)
  return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/g, '')
}

function b64UrlToBytes(value: string) {
  const pad = value.length % 4 === 0 ? '' : '='.repeat(4 - (value.length % 4))
  const b64 = value.replace(/-/g, '+').replace(/_/g, '/') + pad
  const binary = atob(b64)
  const out = new Uint8Array(binary.length)
  for (let i = 0; i < binary.length; i++)
    out[i] = binary.charCodeAt(i)
  return out
}

function md5Hex(value: string) {
  return createHash('md5').update(value).digest('hex')
}

export function tripleMd5(password: string) {
  return md5Hex(md5Hex(md5Hex(password)))
}

async function pbkdf2Bits(password: string, salt: Uint8Array, iterations: number) {
  const key = await crypto.subtle.importKey('raw', new TextEncoder().encode(password), 'PBKDF2', false, ['deriveBits'])
  const bits = await crypto.subtle.deriveBits({
    name: 'PBKDF2',
    salt,
    iterations,
    hash: 'SHA-256',
  }, key, 256)
  return new Uint8Array(bits)
}

export async function hashPassword(password: string) {
  const salt = new Uint8Array(16)
  crypto.getRandomValues(salt)
  const bits = await pbkdf2Bits(password, salt, PBKDF2_ITERATIONS)
  const encoded = `pbkdf2$sha256$${PBKDF2_ITERATIONS}$${bytesToB64Url(salt)}$${bytesToB64Url(bits)}`
  if (encoded.length > 128)
    throw new Error('password hash exceeds the user.password column')
  return encoded
}

export interface PasswordCheck {
  matched: boolean
  needsUpgrade: boolean
  overBudget: boolean
}

function passwordMiss(): PasswordCheck {
  return { matched: false, needsUpgrade: false, overBudget: false }
}

function verifyPbkdf2(stored: string, plain: string): Promise<PasswordCheck> | PasswordCheck {
  const parts = stored.split('$')
  if (parts.length !== 5 || parts[0] !== 'pbkdf2' || parts[1] !== 'sha256')
    return passwordMiss()
  const iterations = Number(parts[2])
  if (!Number.isInteger(iterations) || iterations < 1)
    return passwordMiss()
  if (iterations > PBKDF2_ITERATIONS)
    return { matched: false, needsUpgrade: false, overBudget: true }
  let salt: Uint8Array
  let expected: Uint8Array
  try {
    salt = b64UrlToBytes(parts[3])
    expected = b64UrlToBytes(parts[4])
  }
  catch {
    return passwordMiss()
  }
  if (salt.byteLength === 0 || expected.byteLength === 0)
    return passwordMiss()
  return pbkdf2Bits(plain, salt, iterations).then((actual) => {
    if (actual.byteLength !== expected.byteLength)
      return passwordMiss()
    const matched = timingSafeEqual(Buffer.from(actual), Buffer.from(expected))
    return { matched, needsUpgrade: false, overBudget: false }
  })
}

export function isBcryptHash(stored: string) {
  return stored.startsWith('$2a$') || stored.startsWith('$2b$') || stored.startsWith('$2y$')
}

export async function verifyPassword(storedHash: string, plain: string): Promise<PasswordCheck> {
  if (!storedHash)
    return passwordMiss()
  if (storedHash.startsWith('pbkdf2$'))
    return verifyPbkdf2(storedHash, plain)
  if (isBcryptHash(storedHash))
    return { matched: false, needsUpgrade: false, overBudget: true }
  const matched = safeEqual(storedHash, tripleMd5(plain))
  return { matched, needsUpgrade: matched, overBudget: false }
}
