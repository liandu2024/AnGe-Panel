import type { D1Database, Fetcher, KVNamespace, R2Bucket } from '@cloudflare/workers-types'

export interface Env {
  DB: D1Database
  KV: KVNamespace
  BUCKET: R2Bucket
  ASSETS: Fetcher
  ADMIN_USERNAME?: string
  ADMIN_PASSWORD?: string
  SESSION_SECRET?: string
  RESEND_API_KEY?: string
  RESEND_FROM?: string
  /** Test/runtime override. Production uses global fetch. */
  ICON_FETCH?: typeof fetch
  /** Test/runtime override for DNS answers used by SSRF checks. */
  DNS_LOOKUP?: (host: string) => Promise<string[]>
}

export interface UserRow {
  id: number
  created_at: string
  updated_at: string
  deleted_at: string | null
  username: string
  password: string
  name: string
  head_image: string
  status: number
  role: number
  mail: string
  referral_code: string
  token: string
}

export interface AppVariables {
  user: UserRow
  cToken: string
  visitMode: number
}

export const VERSION_NAME = '2.34'
export const VERSION_CODE = 234

export const MODE1 = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789'
export const MODE2 = 'abcdefghijklmnopqrstuvwxyz0123456789'
export const CAPTCHA_ALPHABET = '1234567890qwertyuipkjhgfdsazxcvbnm'
