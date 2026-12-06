import type { ItemIconInfo } from './types'
import { extractDomainParts, extractItemDomainKey } from './url'

/** 符合 AnGe-Panel Swiss Editorial 克制审美的 8 色低饱和文字图标色板（禁用 AI 紫） */
const TEXT_ICON_PALETTE = [
  '#0F766E', // Architectural Deep Teal
  '#1E3A5F', // Slate Navy
  '#334155', // Charcoal Slate
  '#0369A1', // Deep Cerulean
  '#3F6212', // Moss Olive
  '#B45309', // Warm Ochre
  '#9F1239', // Muted Crimson
  '#475569', // Cool Graphite
] as const

function fnv1aHash(input: string): number {
  let hash = 0x811C9DC5
  for (let i = 0; i < input.length; i++) {
    hash ^= input.charCodeAt(i)
    hash = Math.imul(hash, 0x01000193)
  }
  return hash >>> 0
}

export function pickStableIconBgColor(url: string, title = ''): string {
  const seed = extractItemDomainKey(url) || title.trim().toLowerCase() || 'ange-panel'
  const idx = fnv1aHash(seed) % TEXT_ICON_PALETTE.length
  return TEXT_ICON_PALETTE[idx]
}

/**
 * 提取紧凑清晰的文字图标字符（1~2 字符）：
 * - 中文/CJK 标题取前 2 个有效汉字
 * - 英文/数字标题优先取首字母或前 2 个字母
 * - 标题为空时回退至主域名前 2 字母
 */
export function extractTextIconGlyph(title: string, url: string): string {
  const cleanTitle = (title || '')
    .trim()
    .replace(/^[\s\-_|·•【】\[\]()（）《》"'“”‘’]+/, '')

  const cjkMatch = cleanTitle.match(/[\u4E00-\u9FFF\u3400-\u4DBF]{1,2}/)
  if (cjkMatch && cleanTitle.indexOf(cjkMatch[0]) === 0)
    return cjkMatch[0]

  const latinWords = cleanTitle.match(/[A-Za-z0-9]+/g)
  if (latinWords && latinWords.length > 0) {
    const first = latinWords[0]
    if (first.length >= 2)
      return first.slice(0, 2).toUpperCase()
    if (latinWords.length >= 2)
      return `${first[0]}${latinWords[1][0]}`.toUpperCase()
    return first.toUpperCase()
  }

  if (cjkMatch)
    return cjkMatch[0]

  const { prefix, domain } = extractDomainParts(url)
  const fallback = domain || prefix || extractItemDomainKey(url) || 'AP'
  const cleanFallback = fallback.replace(/[^A-Za-z0-9]/g, '')
  return (cleanFallback.slice(0, 2) || 'AP').toUpperCase()
}

export function buildTextIconInfo(title: string, url: string): ItemIconInfo {
  return {
    itemType: 1,
    src: '',
    text: extractTextIconGlyph(title, url),
    backgroundColor: pickStableIconBgColor(url, title),
  }
}
