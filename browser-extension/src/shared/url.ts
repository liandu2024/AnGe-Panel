const MULTI_PART_TLDS = new Set([
  'com.cn',
  'net.cn',
  'org.cn',
  'gov.cn',
  'edu.cn',
  'ac.cn',
  'co.uk',
  'org.uk',
  'ac.uk',
  'gov.uk',
  'co.jp',
  'ne.jp',
  'or.jp',
  'com.hk',
  'com.tw',
  'com.au',
  'com.sg',
  'com.br',
  'co.kr',
])

export function capitalizeFirst(text: string): string {
  if (!text)
    return ''
  return text.charAt(0).toUpperCase() + text.slice(1)
}

export function normalizeNavigationUrl(raw?: string): string {
  const trimmed = (raw || '').trim()
  if (!trimmed)
    return ''
  const cleaned = trimmed.replace(/[\u0000-\u0020\u007F]+/g, '')
  if (!cleaned)
    return ''
  if (/^https?:\/\//i.test(cleaned))
    return cleaned
  if (cleaned.startsWith('//'))
    return `https:${cleaned}`
  return cleaned
}

export function isSupportedPageUrl(raw?: string): boolean {
  const normalized = normalizeNavigationUrl(raw)
  if (!normalized)
    return false
  try {
    const parsed = new URL(normalized)
    return (parsed.protocol === 'http:' || parsed.protocol === 'https:') && Boolean(parsed.host)
  }
  catch {
    return false
  }
}

/**
 * 精简为站点根地址（保留协议与非默认端口，去除路径、查询串与锚点）：
 * - https://github.com/vercel/next.js/issues/1420 -> https://github.com
 * - http://192.168.1.10:3005/panel/settings -> http://192.168.1.10:3005
 */
export function formatUrlToRoot(raw?: string): string {
  const normalized = normalizeNavigationUrl(raw)
  if (!normalized || !/^https?:\/\//i.test(normalized))
    return ''
  try {
    const parsed = new URL(normalized)
    if ((parsed.protocol !== 'http:' && parsed.protocol !== 'https:') || !parsed.host)
      return ''
    return parsed.origin
  }
  catch {
    return ''
  }
}

/**
 * 与主站 src/utils/cmn/index.ts extractDomainParts 100% 同构：
 * - docs.github.com -> { prefix: 'docs', domain: 'github' }
 * - www.baidu.com -> { prefix: '', domain: 'baidu' }
 */
export function extractDomainParts(rawUrl?: string): { prefix: string; domain: string } {
  const normalized = normalizeNavigationUrl(rawUrl)
  if (!normalized || normalized.startsWith('/'))
    return { prefix: '', domain: '' }

  let host = ''
  try {
    host = new URL(normalized).hostname.toLowerCase()
  }
  catch {
    return { prefix: '', domain: '' }
  }

  host = host.replace(/^\[|\]$/g, '').replace(/\.+$/, '')
  if (!host || /^(\d{1,3}\.){3}\d{1,3}$/.test(host) || host.includes(':'))
    return { prefix: '', domain: '' }

  const parts = host.split('.').filter(Boolean)
  if (parts.length === 0)
    return { prefix: '', domain: '' }
  if (parts.length === 1)
    return { prefix: '', domain: parts[0] }

  let tldLen = 1
  if (parts.length >= 3) {
    const lastTwo = `${parts[parts.length - 2]}.${parts[parts.length - 1]}`
    if (MULTI_PART_TLDS.has(lastTwo))
      tldLen = 2
  }

  const domainIdx = parts.length - tldLen - 1
  if (domainIdx < 0)
    return { prefix: '', domain: parts[0] }

  const domain = parts[domainIdx]
  const prefixParts = parts.slice(0, domainIdx)
  while (prefixParts.length > 0 && prefixParts[0] === 'www')
    prefixParts.shift()

  return { prefix: prefixParts[0] || '', domain }
}

/**
 * 提取域名前缀用于标题快捷填充：
 * 优先返回子域名前缀首字母大写；无子域名前缀时回退主域名首字母大写（IP 地址回退 host）。
 */
export function extractTitlePrefix(rawUrl?: string): string {
  const { prefix, domain } = extractDomainParts(rawUrl)
  if (prefix)
    return capitalizeFirst(prefix)
  if (domain)
    return capitalizeFirst(domain)
  try {
    const parsed = new URL(normalizeNavigationUrl(rawUrl))
    return parsed.hostname
  }
  catch {
    return ''
  }
}

/**
 * 提取链接主域名（含顶级后缀）并首字母大写（与主站 extractPrimaryDomainLabel 同构）：
 * - https://docs.github.com/zh -> "Github.com"
 * - https://news.bbc.co.uk/ -> "Bbc.co.uk"
 * - http://192.168.1.10:3005 -> "192.168.1.10:3005"
 */
export function extractPrimaryDomainLabel(rawUrl?: string): string {
  const normalized = normalizeNavigationUrl(rawUrl)
  if (!normalized || normalized.startsWith('/'))
    return ''

  let parsed: URL
  try {
    parsed = new URL(normalized)
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:')
      return ''
  }
  catch {
    return ''
  }

  const host = parsed.hostname.toLowerCase().replace(/^\[|\]$/g, '').replace(/\.+$/, '')
  if (!host)
    return ''
  if (/^(\d{1,3}\.){3}\d{1,3}$/.test(host) || host.includes(':'))
    return parsed.port ? `${host}:${parsed.port}` : host

  const parts = host.split('.').filter(Boolean)
  if (parts.length <= 1)
    return capitalizeFirst(host)

  let tldLen = 1
  if (parts.length >= 3) {
    const lastTwo = `${parts[parts.length - 2]}.${parts[parts.length - 1]}`
    if (MULTI_PART_TLDS.has(lastTwo))
      tldLen = 2
  }
  const domainIdx = Math.max(0, parts.length - tldLen - 1)
  return capitalizeFirst(parts.slice(domainIdx).join('.'))
}

/**
 * 与后端 backup.go extractItemDomainKey 100% 同构的完整域名去重键：
 * - https://www.google.com/foo -> "www.google.com"
 * - http://192.168.3.21:3005/a -> "192.168.3.21:3005"
 * - https://mail.google.com:443/mail -> "mail.google.com"
 */
export function extractItemDomainKey(rawUrl?: string): string {
  let s = (rawUrl || '').trim()
  if (!s)
    return ''
  if (s.startsWith('//')) {
    s = `https:${s}`
  }
  else if (!s.includes('://')) {
    if (s.startsWith('/'))
      return ''
    s = `https://${s}`
  }
  let parsed: URL
  try {
    parsed = new URL(s)
  }
  catch {
    return ''
  }
  const host = parsed.hostname.toLowerCase().replace(/\.+$/, '')
  if (!host)
    return ''
  const port = parsed.port.trim()
  const scheme = parsed.protocol.toLowerCase()
  if (!port || (scheme === 'http:' && port === '80') || (scheme === 'https:' && port === '443'))
    return host
  return host.includes(':') ? `[${host}]:${port}` : `${host}:${port}`
}

/**
 * 规范化 URL 用于单条精确去重比对（忽略根路径尾部斜杠与协议/域名大小写）
 */
export function normalizeUrlForExactMatch(rawUrl?: string): string {
  const normalized = normalizeNavigationUrl(rawUrl)
  if (!normalized)
    return ''
  try {
    const parsed = new URL(normalized)
    const origin = parsed.origin.toLowerCase()
    const path = parsed.pathname === '/' ? '' : parsed.pathname
    return `${origin}${path}${parsed.search}${parsed.hash}`
  }
  catch {
    return normalized.toLowerCase()
  }
}
