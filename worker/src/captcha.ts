import { CAPTCHA_ALPHABET } from './env'
import { randomFrom } from './http'
import { safeEqual } from './password'
import type { RateLimitKV } from './rateLimit'

export const CAPTCHA_TTL_SECONDS = 300

export function captchaKey(id: string) {
  return `captcha:${id}`
}

export async function storeCaptcha(kv: RateLimitKV, id: string, answer: string) {
  await kv.put(captchaKey(id), answer.toLowerCase(), { expirationTtl: CAPTCHA_TTL_SECONDS })
}

export async function consumeCaptcha(kv: RateLimitKV, id: string, vcode: string) {
  const key = captchaKey(id)
  const stored = await kv.get(key)
  await kv.delete(key)
  if (!stored)
    return false
  return safeEqual(stored.toLowerCase(), vcode.trim().toLowerCase())
}

function escapeXml(value: string) {
  return value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
}

export function renderCaptchaSvg(answer: string, width: number, height: number) {
  const w = Math.min(400, Math.max(40, Math.trunc(width) || 200))
  const h = Math.min(400, Math.max(40, Math.trunc(height) || 60))
  const lines: string[] = []
  for (let i = 0; i < 4; i++) {
    const y = 8 + ((i * 17) % (h - 10))
    lines.push(`<path d="M0 ${y} C ${w / 3} ${y + 8}, ${(w * 2) / 3} ${y - 6}, ${w} ${y + 2}" stroke="#9ca3af" fill="none"/>`)
  }
  const chars = Array.from(answer)
  const glyphs = chars.map((char, index) => {
    const x = Math.round(((index + 0.7) * w) / (chars.length + 0.4))
    const y = Math.round(h * 0.68)
    const rotate = (index % 2 === 0 ? -8 : 7)
    return `<text x="${x}" y="${y}" transform="rotate(${rotate} ${x} ${y})" font-family="ui-monospace,monospace" font-size="${Math.round(h * 0.55)}" fill="#111827">${escapeXml(char)}</text>`
  }).join('')
  return `<?xml version="1.0" encoding="UTF-8"?>\n<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}" viewBox="0 0 ${w} ${h}"><rect width="100%" height="100%" fill="#f3f4f6"/>${lines.join('')}${glyphs}</svg>`
}

export function newCaptchaAnswer() {
  return randomFrom(CAPTCHA_ALPHABET, 4)
}
