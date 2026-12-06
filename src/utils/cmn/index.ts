import { h } from 'vue'
import type { NotificationReactive } from 'naive-ui'
import { NButton, createDiscreteApi, darkTheme, lightTheme } from 'naive-ui'
import { useAuthStore, useNoticeStore, useUserStore } from '@/store'
import { getAuthInfo } from '@/api/system/user'
import type { VisitMode } from '@/enums/auth'
import { getListByDisplayType as getListByDisplayTypeApi } from '@/api/notice'

const ALLOWED_FOOTER_TAGS = new Set([
  'a', 'span', 'p', 'div', 'br', 'strong', 'b', 'em', 'i', 'small', 'code', 'hr',
])

function createThemedNotification() {
  const isDark = typeof document !== 'undefined' && document.documentElement.classList.contains('dark')
  return createDiscreteApi(['notification'], {
    configProviderProps: {
      theme: isDark ? darkTheme : lightTheme,
    },
  }).notification
}

function pad2(n: number): string {
  return String(n).padStart(2, '0')
}

export function formatDatePattern(date: Date, pattern = 'YYYY-MM-DD HH:mm:ss'): string {
  if (Number.isNaN(date.getTime()))
    return ''
  return pattern
    .replace(/YYYY/g, String(date.getFullYear()))
    .replace(/MM/g, pad2(date.getMonth() + 1))
    .replace(/DD/g, pad2(date.getDate()))
    .replace(/HH/g, pad2(date.getHours()))
    .replace(/mm/g, pad2(date.getMinutes()))
    .replace(/ss/g, pad2(date.getSeconds()))
}

/**
 * 生成指定时间格式
 * @param format 时间格式 默认：'YYYY-MM-DD HH:mm:ss'
 */
export function buildTimeString(format?: string): string {
  return formatDatePattern(new Date(), format || 'YYYY-MM-DD HH:mm:ss')
}

export function timeFormat(timeString?: string): string {
  if (!timeString)
    return ''
  return formatDatePattern(new Date(timeString), 'YYYY-MM-DD HH:mm:ss')
}

/**
 * 归一化用户输入网址：若未显式输入 http://、https:// 或站内单斜杠 / 路径，且不包含其他协议前缀，则默认补上 https://
 */
export function normalizeNavigationUrl(raw?: string): string {
  if (!raw || typeof raw !== 'string')
    return ''
  const trimmed = raw.trim()
  if (!trimmed)
    return ''
  if (trimmed.startsWith('/') && !trimmed.startsWith('//'))
    return trimmed
  if (trimmed.startsWith('//'))
    return `https:${trimmed}`
  if (/^https?:\/\//i.test(trimmed))
    return trimmed
  // 含空白或已显式带其他协议（如 ftp://、javascript:、data:、mailto:）时不强行补全，交由安全校验拦截
  if (/\s/.test(trimmed))
    return trimmed
  if (/^[a-z][a-z0-9+.-]*:\/\//i.test(trimmed))
    return trimmed
  // 排除 host:port 形态（冒号后紧跟端口数字），拦截其余 scheme: 形态
  if (/^[a-z][a-z0-9+.-]*:(?!\d+(?:[/?#]|$))/i.test(trimmed))
    return trimmed
  return `https://${trimmed}`
}

/**
 * 校验导航跳转 / iframe 链接协议：仅允许 http:、https: 或站内相对路径（以单斜杠 / 开头），拒绝 javascript:/data:/vbscript:
 */
export function isSafeNavigationUrl(raw?: string): boolean {
  if (!raw || typeof raw !== 'string')
    return false
  // 剥离所有 ASCII 控制字符与空白（防止 java\tscript: / \x01javascript: 实体编码绕过）
  let cleaned = ''
  for (let i = 0; i < raw.length; i++) {
    const code = raw.charCodeAt(i)
    if (code > 0x20 && code !== 0x7F)
      cleaned += raw[i]
  }
  if (!cleaned)
    return false
  if (cleaned.startsWith('/') && !cleaned.startsWith('//') && !cleaned.startsWith('/\\'))
    return true
  try {
    const parsed = new URL(cleaned)
    return (parsed.protocol === 'http:' || parsed.protocol === 'https:') && Boolean(parsed.host)
  }
  catch {
    return false
  }
}

/**
 * 将背景图地址安全格式化为 CSS `background-image` 值，拒绝引号/括号/反斜杠等 CSS 注入字符并采用双引号包裹
 */
export function toSafeCssUrl(raw?: string | null): string {
  if (!raw || typeof raw !== 'string')
    return 'none'
  const trimmed = raw.trim()
  if (!trimmed || trimmed.length > 2048)
    return 'none'
  for (let i = 0; i < trimmed.length; i++) {
    const code = trimmed.charCodeAt(i)
    if (code <= 0x20 || code === 0x7F)
      return 'none'
  }
  if (/["'()\\;]/.test(trimmed))
    return 'none'
  if (trimmed.startsWith('/')) {
    if (trimmed.startsWith('//') || trimmed.startsWith('/\\'))
      return 'none'
    return `url("${trimmed}")`
  }
  try {
    const parsed = new URL(trimmed)
    if ((parsed.protocol === 'http:' || parsed.protocol === 'https:') && parsed.host)
      return `url("${trimmed}")`
  }
  catch {
    return 'none'
  }
  return 'none'
}

function isSafeFooterHref(raw?: string | null): string | null {
  if (!raw)
    return null
  let cleaned = ''
  for (let i = 0; i < raw.length; i++) {
    const code = raw.charCodeAt(i)
    if (code > 0x20 && code !== 0x7F)
      cleaned += raw[i]
  }
  if (!cleaned)
    return null
  if (cleaned.startsWith('#') || (cleaned.startsWith('/') && !cleaned.startsWith('//')))
    return cleaned
  try {
    const parsed = new URL(cleaned)
    if (parsed.protocol === 'http:' || parsed.protocol === 'https:' || parsed.protocol === 'mailto:')
      return parsed.href
  }
  catch {
    return null
  }
  return null
}

function cloneSafeNode(node: Node, outDoc: Document): Node | null {
  if (node.nodeType === Node.TEXT_NODE)
    return outDoc.createTextNode(node.textContent || '')

  if (node.nodeType !== Node.ELEMENT_NODE)
    return null

  const el = node as Element
  const tag = el.tagName.toLowerCase()

  // 彻底丢弃脚本、样式、svg、math、表单、内嵌框架、noscript 等所有高危容器及其内容
  if (
    tag === 'script' || tag === 'style' || tag === 'svg' || tag === 'math'
    || tag === 'iframe' || tag === 'object' || tag === 'embed' || tag === 'noscript'
    || tag === 'template' || tag === 'form' || tag === 'input' || tag === 'textarea'
    || tag === 'button' || tag === 'meta' || tag === 'link' || tag === 'base'
  )
    return null

  if (!ALLOWED_FOOTER_TAGS.has(tag)) {
    const frag = outDoc.createDocumentFragment()
    el.childNodes.forEach((child) => {
      const safeChild = cloneSafeNode(child, outDoc)
      if (safeChild)
        frag.appendChild(safeChild)
    })
    return frag
  }

  const safeEl = outDoc.createElement(tag)
  const titleAttr = el.getAttribute('title')
  if (titleAttr)
    safeEl.setAttribute('title', titleAttr.slice(0, 120))

  if (tag === 'a') {
    const safeHref = isSafeFooterHref(el.getAttribute('href'))
    if (safeHref)
      safeEl.setAttribute('href', safeHref)
    if (el.getAttribute('target') === '_blank') {
      safeEl.setAttribute('target', '_blank')
      safeEl.setAttribute('rel', 'noopener noreferrer')
    }
  }

  el.childNodes.forEach((child) => {
    const safeChild = cloneSafeNode(child, outDoc)
    if (safeChild)
      safeEl.appendChild(safeChild)
  })
  return safeEl
}

/**
 * 严格白名单重建用户自定义页脚 HTML（免疫控制字符伪协议、SVG/MathML、内联 style 与 mXSS）
 */
export function sanitizeFooterHtml(raw?: string): string {
  if (!raw || typeof raw !== 'string')
    return ''
  if (typeof window === 'undefined' || typeof DOMParser === 'undefined')
    return ''

  const parsed = new DOMParser().parseFromString(raw, 'text/html')
  const outDoc = document.implementation.createHTMLDocument('')
  const container = outDoc.createElement('div')
  parsed.body.childNodes.forEach((child) => {
    const safeChild = cloneSafeNode(child, outDoc)
    if (safeChild)
      container.appendChild(safeChild)
  })
  return container.innerHTML
}

export function noticeCreate(info: Notice.NoticeInfo) {
  const noticeStore = useNoticeStore()
  const userStore = useUserStore()
  const notification = createThemedNotification()

  const option: any = {
    title: info.title,
    content: info.content,
    meta: info.createTime ? timeFormat(info.createTime) : '',
  }

  const btns: any = []
  let n: NotificationReactive

  if (info.url && isSafeNavigationUrl(info.url)) {
    btns.push(
      h(
        NButton,
        {
          text: true,
          type: 'info',
          onClick: () => {
            window.open(info.url, '_blank', 'noopener,noreferrer')
            n.destroy()
          },
        },
        {
          default: () => '打开链接',
        },
      ),
    )
  }
  if (info.oneRead === 1) {
    btns.push(
      h(
        NButton,
        {
          text: true,
          type: 'primary',
          style: { marginLeft: '20px' },
          onClick: () => {
            if (info.id) {
              if (info.isLogin === 1 && userStore.userInfo.username)
                noticeStore.setReadByUsername(userStore.userInfo.username, info.id)
              else
                noticeStore.setReadByGlobal(info.id)
            }
            n.destroy()
          },
        },
        {
          default: () => '不再提醒',
        },
      ),
    )
  }
  option.action = () => btns
  n = notification.create(option)
}

export function setTitle(title: string) {
  document.title = title
}

export function getTitle(title: string) {
  document.title = title
}

export async function updateLocalUserInfo() {
  const userStore = useUserStore()
  const authStore = useAuthStore()

  interface Req {
    user: User.Info
    visitMode: VisitMode
  }

  const { code, data } = await getAuthInfo<Req>()
  if (code === 0 && data?.user) {
    userStore.updateUserInfo({ headImage: data.user.headImage, name: data.user.name })
    authStore.setUserInfo(data.user)
    authStore.setVisitMode(data.visitMode)
  }
}

export async function getNotice(displayType: number | number[]) {
  const noticeStore = useNoticeStore()
  const userStore = useUserStore()
  const param = typeof displayType === 'number' ? [displayType] : displayType
  const { data } = await getListByDisplayTypeApi<Common.ListResponse<Notice.NoticeInfo[]>>(param)

  for (let i = 0; i < data.list.length; i++) {
    const element = data.list[i]
    if (element.id && !noticeStore.getReadByNoticeId(element.id, userStore.userInfo.username))
      noticeCreate(element)
  }
}

export function getFaviconUrl(url: string): string {
  const { protocol, host } = new URL(url)
  return `${protocol}//${host}/favicon.ico`
}

/**
 * 判断键盘事件是否处于 IME（中/日/韩等输入法）组合态，兼容 Safari compositionend 乱序问题（keyCode === 229）
 */
export function isImeComposing(e?: KeyboardEvent | Event | null): boolean {
  if (!e)
    return false
  const ke = e as KeyboardEvent
  return Boolean(ke.isComposing || ke.keyCode === 229)
}

export async function copyToClipboard(text: string): Promise<boolean> {
  if (navigator.clipboard) {
    try {
      await navigator.clipboard.writeText(text)
      return true
    }
    catch {
      // fallback below
    }
  }
  const textArea = document.createElement('textarea')
  textArea.value = text
  textArea.style.position = 'fixed'
  textArea.style.top = '-9999px'
  document.body.appendChild(textArea)
  textArea.select()

  try {
    return document.execCommand('copy')
  }
  catch {
    return false
  }
  finally {
    document.body.removeChild(textArea)
  }
}

export function bytesToSize(bytes: number) {
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB', 'PB', 'EB']
  if (bytes === 0)
    return '0B'
  const i = parseInt(String(Math.floor(Math.log(bytes) / Math.log(1024))))
  return `${(bytes / 1024 ** i).toFixed(1)} ${sizes[i]}`
}

const MULTI_PART_TLDS = new Set([
  'com.cn',
  'net.cn',
  'org.cn',
  'gov.cn',
  'edu.cn',
  'ac.cn',
  'com.hk',
  'com.tw',
  'com.sg',
  'com.au',
  'com.br',
  'com.mx',
  'co.uk',
  'org.uk',
  'ac.uk',
  'co.jp',
  'ne.jp',
  'or.jp',
  'co.kr',
])

export function capitalizeFirst(text: string): string {
  if (!text)
    return ''
  return text.charAt(0).toUpperCase() + text.slice(1)
}

/**
 * 从 URL 中解析主域名与子域名前缀（均为小写）：
 * - antigravity.google.com -> { prefix: 'antigravity', domain: 'google' }
 * - https://ai.opendoor.cn -> { prefix: 'ai', domain: 'opendoor' }
 * - www.baidu.com -> { prefix: '', domain: 'baidu' }
 * - www.antigravity.google.com -> { prefix: 'antigravity', domain: 'google' }
 */
export function extractDomainParts(rawUrl?: string): { prefix: string; domain: string } {
  const trimmed = (rawUrl || '').trim()
  if (!trimmed)
    return { prefix: '', domain: '' }

  const normalized = normalizeNavigationUrl(trimmed)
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

  const prefix = prefixParts[0] || ''
  return { prefix, domain }
}

/**
 * 提取链接主域名（含顶级后缀）并首字母大写，用于回填链接简短名称：
 * - https://fast.com/zh/cn -> "Fast.com"
 * - https://speed.cloudflare.com/ -> "Cloudflare.com"
 * - https://www.speedcheck.org/ -> "Speedcheck.org"
 * - https://news.bbc.co.uk/ -> "Bbc.co.uk"
 */
export function extractPrimaryDomainLabel(rawUrl?: string): string {
  const trimmed = (rawUrl || '').trim()
  if (!trimmed)
    return ''

  const normalized = normalizeNavigationUrl(trimmed)
  if (!normalized || normalized.startsWith('/'))
    return ''

  let host = ''
  try {
    const parsed = new URL(normalized)
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:')
      return ''
    host = parsed.hostname.toLowerCase()
  }
  catch {
    return ''
  }

  host = host.replace(/^\[|\]$/g, '').replace(/\.+$/, '')
  if (!host)
    return ''
  if (/^(\d{1,3}\.){3}\d{1,3}$/.test(host) || host.includes(':'))
    return host

  const parts = host.split('.').filter(Boolean)
  if (parts.length === 0)
    return ''
  if (parts.length === 1)
    return capitalizeFirst(parts[0])

  let tldLen = 1
  if (parts.length >= 3) {
    const lastTwo = `${parts[parts.length - 2]}.${parts[parts.length - 1]}`
    if (MULTI_PART_TLDS.has(lastTwo))
      tldLen = 2
  }

  const domainIdx = Math.max(0, parts.length - tldLen - 1)
  return capitalizeFirst(parts.slice(domainIdx).join('.'))
}

const DEFAULT_VIEWPORT_CONTENT = 'width=device-width, initial-scale=1.0, viewport-fit=cover'

// 移动端登录或路由切换后复原浏览器最佳 1.0 视口缩放，防止输入框残留放大状态
export function resetMobileViewportScale(force = false) {
  if (typeof window === 'undefined' || typeof document === 'undefined')
    return

  const active = document.activeElement as HTMLElement | null
  if (active && typeof active.blur === 'function' && (active.tagName === 'INPUT' || active.tagName === 'TEXTAREA' || active.tagName === 'SELECT'))
    active.blur()

  const scale = window.visualViewport?.scale ?? 1
  if (!force && scale <= 1.01)
    return

  const meta = document.querySelector<HTMLMetaElement>('meta[name="viewport"]')
  if (meta) {
    const prev = meta.getAttribute('content') || DEFAULT_VIEWPORT_CONTENT
    meta.setAttribute('content', 'width=device-width, initial-scale=1.0, maximum-scale=1.0, minimum-scale=1.0, viewport-fit=cover')
    window.requestAnimationFrame(() => {
      window.scrollTo(0, 0)
      window.setTimeout(() => {
        meta.setAttribute('content', prev.includes('maximum-scale') ? DEFAULT_VIEWPORT_CONTENT : prev)
      }, 120)
    })
  }
  else {
    window.scrollTo(0, 0)
  }
}
