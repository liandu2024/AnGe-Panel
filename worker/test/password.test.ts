import { createHash } from 'node:crypto'
import { describe, expect, test } from 'vitest'
import { PBKDF2_ITERATIONS, hashPassword, verifyPassword } from '../src/password'

function tripleMd5(password: string) {
  const md5 = (value: string) => createHash('md5').update(value).digest('hex')
  return md5(md5(md5(password)))
}

describe('password hashing', () => {
  test('new hashes are PBKDF2-SHA256 with a random salt and reject the wrong password', async () => {
    const a = await hashPassword('correct horse')
    const b = await hashPassword('correct horse')
    expect(a).toMatch(/^pbkdf2\$sha256\$\d+\$[A-Za-z0-9_-]+\$[A-Za-z0-9_-]+$/)
    expect(a.split('$')[2]).toBe(String(PBKDF2_ITERATIONS))
    expect(PBKDF2_ITERATIONS).toBe(10_000)
    expect(a.length).toBeLessThanOrEqual(128)
    expect(a).not.toBe(b)
    const ok = await verifyPassword(a, 'correct horse')
    expect(ok).toEqual({ matched: true, needsUpgrade: false, overBudget: false })
    const bad = await verifyPassword(a, 'wrong horse')
    expect(bad).toEqual({ matched: false, needsUpgrade: false, overBudget: false })
    expect(await verifyPassword('', 'x')).toEqual({ matched: false, needsUpgrade: false, overBudget: false })
  })

  test('a stored PBKDF2 hash above the free-plan budget is rejected without running it', async () => {
    const stored = 'pbkdf2$sha256$400000$aaaaaaaaaaaaaaaaaaaaaa$bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb'
    const started = performance.now()
    const result = await verifyPassword(stored, 'secret')
    expect(performance.now() - started).toBeLessThan(25)
    expect(result).toEqual({ matched: false, needsUpgrade: false, overBudget: true })
  })

  test('bcrypt hashes are rejected before a cost-10 compare', async () => {
    for (const prefix of ['$2a$', '$2b$', '$2y$']) {
      const stored = `${prefix}10$abcdefghijklmnopqrstuu0123456789ABCDEFGHIJKLMNOPQRSTU`
      const started = performance.now()
      const result = await verifyPassword(stored, 's3cret')
      expect(performance.now() - started).toBeLessThan(25)
      expect(result).toEqual({ matched: false, needsUpgrade: false, overBudget: true })
    }
  })

  test('legacy triple-MD5 matches and requests an upgrade', async () => {
    const stored = tripleMd5('admin')
    expect(await verifyPassword(stored, 'admin')).toEqual({ matched: true, needsUpgrade: true, overBudget: false })
    expect((await verifyPassword(stored, 'admin2')).matched).toBe(false)
    expect((await verifyPassword('0'.repeat(32), 'admin')).matched).toBe(false)
  })
})
