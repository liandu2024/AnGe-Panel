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

export async function defaultDnsLookup(host: string) {
  const proc = (globalThis as unknown as { process?: { getBuiltinModule?: (name: string) => { lookup?: (host: string, opts: { all: boolean }) => Promise<Array<{ address: string }>> } } }).process
  const dns = proc?.getBuiltinModule?.('node:dns/promises')
  if (!dns?.lookup)
    throw new Error('dns unavailable')
  const records = await dns.lookup(host, { all: true })
  return records.map(record => record.address)
}
