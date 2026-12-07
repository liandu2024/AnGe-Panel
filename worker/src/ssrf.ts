export interface SafeUrl {
  ok: true
  url: URL
}

export interface UnsafeUrl {
  ok: false
  reason: string
}

const IPV4_BLOCKS = [
  '0.0.0.0/8',
  '10.0.0.0/8',
  '127.0.0.0/8',
  '169.254.0.0/16',
  '172.16.0.0/12',
  '192.168.0.0/16',
  '100.64.0.0/10',
  '224.0.0.0/4',
  '240.0.0.0/4',
]

function ipv4ToInt(ip: string) {
  const parts = ip.split('.')
  if (parts.length !== 4)
    return null
  let value = 0
  for (const part of parts) {
    if (!/^\d{1,3}$/.test(part))
      return null
    const n = Number(part)
    if (n > 255)
      return null
    value = (value * 256) + n
  }
  return value >>> 0
}

function inCidr(ip: string, cidr: string) {
  const [base, bitsRaw] = cidr.split('/')
  const addr = ipv4ToInt(ip)
  const network = ipv4ToInt(base)
  if (addr == null || network == null)
    return false
  const bits = Number(bitsRaw)
  const mask = bits === 0 ? 0 : (0xFFFFFFFF << (32 - bits)) >>> 0
  return (addr & mask) === (network & mask)
}

export function isBlockedIp(ip: string) {
  const value = ip.trim().toLowerCase().replace(/^\[|\]$/g, '')
  if (value.startsWith('::ffff:')) {
    const mapped = value.slice('::ffff:'.length)
    if (mapped.includes('.'))
      return IPV4_BLOCKS.some(block => inCidr(mapped, block))
  }
  if (value.includes('.'))
    return IPV4_BLOCKS.some(block => inCidr(value, block))
  if (value === '::1' || value === '::')
    return true
  if (value.startsWith('fc') || value.startsWith('fd') || value.startsWith('fe80'))
    return true
  if (value.startsWith('ff'))
    return true
  return false
}

export async function assertSafeTargetURL(raw: string, lookup: (host: string) => Promise<string[]>): Promise<SafeUrl | UnsafeUrl> {
  let parsed: URL
  try {
    parsed = new URL(raw.trim())
  }
  catch {
    return { ok: false, reason: 'invalid url' }
  }
  if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:')
    return { ok: false, reason: 'scheme' }
  const host = parsed.hostname.toLowerCase()
  if (!host || host === 'localhost' || host.endsWith('.localhost') || host.endsWith('.local'))
    return { ok: false, reason: 'host' }
  if (isBlockedIp(host))
    return { ok: false, reason: 'ip' }
  const literal = ipv4ToInt(host) != null || host.includes(':')
  if (!literal) {
    let addresses: string[] = []
    try {
      addresses = await lookup(host)
    }
    catch {
      return { ok: false, reason: 'dns' }
    }
    if (addresses.length === 0 || addresses.some(address => isBlockedIp(address)))
      return { ok: false, reason: 'dns-ip' }
  }
  return { ok: true, url: parsed }
}

const DNS_TIMEOUT_MS = 3000
const DNS_CACHE_TTL_MS = 60_000
const dnsCache = new Map<string, { addresses: string[], expiresAt: number }>()

interface DohAnswer {
  type?: number
  data?: string
}

interface DohResponse {
  Status?: number
  Answer?: DohAnswer[]
}

async function queryDohRecord(host: string, rrtype: 'A' | 'AAAA', fetcher: typeof fetch): Promise<string[]> {
  const url = `https://cloudflare-dns.com/dns-query?name=${encodeURIComponent(host)}&type=${rrtype}`
  const response = await fetcher(url, {
    headers: { accept: 'application/dns-json' },
    signal: AbortSignal.timeout(DNS_TIMEOUT_MS),
  })
  if (!response.ok)
    throw new Error(`doh ${response.status}`)
  const body = await response.json() as DohResponse
  if (body.Status !== 0 && body.Status !== 3)
    throw new Error(`doh status ${body.Status}`)
  const expectedType = rrtype === 'A' ? 1 : 28
  return (body.Answer ?? [])
    .filter(item => item.type === expectedType && typeof item.data === 'string' && item.data.trim() !== '')
    .map(item => item.data!.trim())
}

export async function dohDnsLookup(host: string, fetcher: typeof fetch = fetch): Promise<string[]> {
  const key = host.trim().toLowerCase()
  const cached = dnsCache.get(key)
  if (cached && cached.expiresAt > Date.now())
    return cached.addresses

  const [aResult, aaaaResult] = await Promise.allSettled([
    queryDohRecord(key, 'A', fetcher),
    queryDohRecord(key, 'AAAA', fetcher),
  ])
  const addresses: string[] = []
  if (aResult.status === 'fulfilled')
    addresses.push(...aResult.value)
  if (aaaaResult.status === 'fulfilled')
    addresses.push(...aaaaResult.value)

  if (addresses.length > 0) {
    if (dnsCache.size > 256)
      dnsCache.clear()
    dnsCache.set(key, { addresses, expiresAt: Date.now() + DNS_CACHE_TTL_MS })
    return addresses
  }
  if (aResult.status === 'rejected' && aaaaResult.status === 'rejected')
    throw aResult.reason
  return []
}

export async function defaultDnsLookup(host: string) {
  try {
    const doh = await dohDnsLookup(host)
    if (doh.length > 0)
      return doh
  }
  catch {
    // Fallback to node:dns/promises when available (e.g. local Node.js runtime).
  }
  const proc = (globalThis as unknown as { process?: { getBuiltinModule?: (name: string) => { lookup?: (host: string, opts: { all: boolean }) => Promise<Array<{ address: string }>> } } }).process
  const dns = proc?.getBuiltinModule?.('node:dns/promises')
  if (!dns?.lookup)
    throw new Error('dns unavailable')
  const records = await dns.lookup(host, { all: true })
  return records.map(record => record.address)
}
