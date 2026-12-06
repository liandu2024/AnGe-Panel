import CryptoJS from 'crypto-js'
import { formatDatePattern, normalizeNavigationUrl } from '@/utils/cmn'

const VERSION = 1 // 当前配置文件版本
const ALLOW_LOW_VERSION = 1 // 最小支持的配置文件版本号
const APPNAME = 'Sun-Panel-Config'
const SUN_PANEL_APPNAME_RE = /^sun-?panel(?:-config)?$/i
const ICONIFY_NAME_RE = /^[a-z0-9-]+:[a-z0-9_-]+$/i

export class FormatError extends Error {
  constructor(message: string) {
    super(message)
    this.name = 'FormatError'
  }
}

export class ConfigVersionLowError extends Error {
  constructor(message: string) {
    super(message)
    this.name = 'ConfigVersionLowError'
  }
}

export interface JsonStructure {
  version: number
  appName: 'Sun-Panel-Config' | string
  exportTime: string
  appVersion: string
  icons?: any
  md5: string
}

export interface Icon {
  title: string
  sort: number
  icon: Panel.ItemIcon | null
  url: string
  urlTitle?: string
  lanUrl: string
  extraLinks?: Panel.ItemExtraLink[]
  description: string
  note?: string
  openMethod: number
  pinned?: boolean
}

export interface IconGroup {
  title: string
  icon?: string
  description?: string
  sort: number
  groupType?: 'website' | 'webpage'
  isPrivate?: boolean
  children: Icon[]
}

interface ExportJsonResult {
  addIconsData(datas: IconGroup[]): ExportJsonResult
  exportFile(): string
  string(): string
}

export function exportJson(appVersion?: string): ExportJsonResult {
  const now = new Date()
  const jsonData: JsonStructure = {
    version: VERSION,
    appName: APPNAME,
    exportTime: formatDatePattern(now, 'YYYY-MM-DD HH:mm:ss'),
    appVersion: appVersion || '',
    md5: '',
  }

  function generateMD5AndUpdate() {
    jsonData.md5 = generateMD5(JSON.stringify(jsonData))
  }

  return {
    addIconsData(datas: IconGroup[]) {
      jsonData.icons = datas
      return this
    },

    exportFile() {
      generateMD5AndUpdate()
      const jsonString = JSON.stringify(jsonData)
      if (jsonString) {
        const blob = new Blob([jsonString], { type: 'application/json' })
        const url = URL.createObjectURL(blob)
        const link = document.createElement('a')
        link.href = url
        link.download = `AnGePanel-Data-${formatDatePattern(new Date(), 'YYYYMMDDHHmm')}.sun-panel.json`
        link.click()
        setTimeout(() => URL.revokeObjectURL(url), 1000)
      }
      return jsonString
    },

    string() {
      generateMD5AndUpdate()
      return JSON.stringify(jsonData)
    },
  }
}

export interface ImportJsonResult {
  isPassCheckMd5: () => boolean
  isPassCheckConfigVersionOld: () => boolean
  isPassCheckConfigVersionNew: () => boolean
  isPassCheckConfigVersionBest: () => boolean
  jsonStruct: JsonStructure
  hasProperty: (key: string) => boolean
  geticons: () => IconGroup[]
}

const MAX_IMPORT_JSON_BYTES = 5 * 1024 * 1024 // 最大 5MB 配置文件

function stripUtf8Bom(raw: string): string {
  return raw.charCodeAt(0) === 0xFEFF ? raw.slice(1) : raw
}

function toFiniteNumber(value: unknown): number | null {
  if (typeof value === 'number' && Number.isFinite(value))
    return value
  if (typeof value === 'string' && value.trim() !== '') {
    const parsed = Number(value.trim())
    if (Number.isFinite(parsed))
      return parsed
  }
  return null
}

function toPositiveSort(value: unknown): number | null {
  const num = toFiniteNumber(value)
  if (num !== null && num > 0)
    return Math.floor(num)
  return null
}

function toStringSafe(value: unknown): string {
  return typeof value === 'string' ? value : ''
}

export function normalizeImportedUrl(raw?: unknown): string {
  const s = toStringSafe(raw).trim()
  if (!s)
    return ''
  // 保留 http(s)://、// 或站内单斜杠路径中的空格编码，避免路径被截断；危险协议原样交由后端拒绝
  if (/^https?:\/\//i.test(s) || s.startsWith('//') || (s.startsWith('/') && !s.startsWith('/\\')))
    return normalizeNavigationUrl(s.replace(/ /g, '%20'))
  return normalizeNavigationUrl(s)
}

function normalizeImportedIconSrc(raw?: unknown): string {
  const s = toStringSafe(raw).trim()
  if (!s)
    return ''
  if (/^data:/i.test(s))
    return s
  if (s.startsWith('./') && !s.startsWith('.//') && !s.startsWith('./\\'))
    return s.slice(1).replace(/ /g, '%20')
  if (/^uploads\//i.test(s))
    return `/${s.replace(/ /g, '%20')}`
  if (s.startsWith('//'))
    return `https:${s.replace(/ /g, '%20')}`
  if (/^https?:\/\//i.test(s) || (s.startsWith('/') && !s.startsWith('/\\')))
    return s.replace(/ /g, '%20')
  return s
}

export function normalizeImportedIcon(rawIcon: unknown): Panel.ItemIcon | null {
  if (!rawIcon)
    return null

  if (typeof rawIcon === 'string') {
    const text = rawIcon.trim()
    if (!text)
      return null
    if (/^(?:https?:\/\/|\/\/|\/|\.?\/|uploads\/|data:image\/)/i.test(text)) {
      return {
        itemType: 2,
        src: normalizeImportedIconSrc(text),
      }
    }
    if (ICONIFY_NAME_RE.test(text)) {
      return {
        itemType: 3,
        text,
      }
    }
    return {
      itemType: 1,
      text: text.slice(0, 10),
    }
  }

  if (typeof rawIcon !== 'object' || Array.isArray(rawIcon))
    return null

  const obj = rawIcon as Record<string, unknown>
  const rawTypeStr = toStringSafe(obj.type).trim().toLowerCase()
  const rawSrc = toStringSafe(obj.src).trim()
  const rawText = toStringSafe(obj.text).trim()
  const backgroundColor = toStringSafe(obj.backgroundColor).trim()
  const scale = toFiniteNumber(obj.scale)

  let itemType = toFiniteNumber(obj.itemType)
  if (itemType !== 1 && itemType !== 2 && itemType !== 3) {
    if (rawTypeStr === 'iconify')
      itemType = 3
    else if (rawTypeStr === 'text')
      itemType = 1
    else if (rawTypeStr === 'link' || rawTypeStr === 'image' || rawTypeStr === 'url')
      itemType = 2
    else if (rawSrc)
      itemType = 2
    else if (rawText)
      itemType = ICONIFY_NAME_RE.test(rawText) ? 3 : 1
    else
      itemType = 0
  }

  let src = rawSrc
  let text = rawText
  if (itemType === 1) {
    src = ''
  }
  else if (itemType === 2) {
    src = normalizeImportedIconSrc(src)
    text = ''
  }
  else if (itemType === 3) {
    if (!text && rawTypeStr === 'iconify' && ICONIFY_NAME_RE.test(src)) {
      text = src
      src = ''
    }
    else if (src) {
      src = normalizeImportedIconSrc(src)
    }
  }

  const normalized: Panel.ItemIcon = {
    itemType,
  }
  if (src)
    normalized.src = src
  if (text)
    normalized.text = text
  if (backgroundColor)
    normalized.backgroundColor = backgroundColor
  if (scale !== null && scale !== 0)
    normalized.scale = Math.round(scale)
  return normalized
}

export function normalizeImportedExtraLinks(links?: unknown): Panel.ItemExtraLink[] | undefined {
  if (!Array.isArray(links))
    return undefined
  const cleaned = links
    .filter((lk): lk is Record<string, unknown> => Boolean(lk && typeof lk === 'object' && toStringSafe((lk as Record<string, unknown>).url).trim()))
    .map(lk => ({
      title: toStringSafe(lk.title).trim(),
      url: normalizeImportedUrl(lk.url),
    }))
  // 返回空数组时回退为 undefined，确保仅含 lanUrl 的旧 Sun-Panel 备份可自动转为附加链接
  return cleaned.length > 0 ? cleaned : undefined
}

export function normalizeImportGroups(rawGroups: unknown[]): IconGroup[] {
  const buckets: Record<'website' | 'webpage', Array<{ group: IconGroup; origSort: number; origIdx: number }>> = {
    website: [],
    webpage: [],
  }

  rawGroups.forEach((raw, gIdx) => {
    if (!raw || typeof raw !== 'object' || Array.isArray(raw))
      return
    const obj = raw as Record<string, unknown>
    const groupType: 'website' | 'webpage' = obj.groupType === 'webpage' ? 'webpage' : 'website'
    const rawChildren = Array.isArray(obj.children)
      ? obj.children
      : (Array.isArray(obj.items) ? obj.items : [])

    const indexedItems = rawChildren
      .filter((item): item is Record<string, unknown> => Boolean(item && typeof item === 'object' && !Array.isArray(item)))
      .map((item, iIdx) => ({
        item,
        origSort: toPositiveSort(item.sort) ?? 99999,
        origIdx: iIdx,
      }))
      .sort((a, b) => (a.origSort - b.origSort) || (a.origIdx - b.origIdx))

    const children: Icon[] = indexedItems.map(({ item }, idx) => {
      const parsedOpenMethod = toFiniteNumber(item.openMethod)
      const openMethod = (parsedOpenMethod === 1 || parsedOpenMethod === 2 || parsedOpenMethod === 3)
        ? parsedOpenMethod
        : 2
      const lanUrl = normalizeImportedUrl(item.lanUrl)
      const extraLinks = normalizeImportedExtraLinks(item.extraLinks)
      return {
        title: toStringSafe(item.title).trim(),
        sort: idx + 1,
        icon: normalizeImportedIcon(item.icon),
        url: normalizeImportedUrl(item.url),
        urlTitle: toStringSafe(item.urlTitle).trim(),
        lanUrl,
        extraLinks,
        description: toStringSafe(item.description).trim(),
        note: toStringSafe(item.note),
        openMethod,
        pinned: Boolean(item.pinned),
      }
    })

    const group: IconGroup = {
      title: toStringSafe(obj.title).trim(),
      icon: toStringSafe(obj.icon).trim() || 'lucide:folder',
      description: toStringSafe(obj.description).trim(),
      sort: toPositiveSort(obj.sort) ?? (gIdx + 1),
      groupType,
      isPrivate: Boolean(obj.isPrivate ?? obj.publicVisitHide),
      children,
    }

    buckets[groupType].push({
      group,
      origSort: toPositiveSort(obj.sort) ?? Number.MAX_SAFE_INTEGER,
      origIdx: gIdx,
    })
  })

  const result: IconGroup[] = []
  for (const gt of ['website', 'webpage'] as const) {
    buckets[gt].sort((a, b) => (a.origSort - b.origSort) || (a.origIdx - b.origIdx))
    buckets[gt].forEach(({ group }, idx) => {
      group.sort = idx + 1
      result.push(group)
    })
  }
  return result
}

export function importJsonString(jsonString: string): ImportJsonResult | null {
  if (!jsonString || jsonString.length > MAX_IMPORT_JSON_BYTES)
    throw new FormatError('file size exceeds limit')

  const cleanedJson = stripUtf8Bom(jsonString)
  let data: any
  try {
    data = JSON.parse(cleanedJson)
  }
  catch {
    throw new FormatError('file format error')
  }

  const jsonStruct = transformJson(data)
  if (!jsonStruct)
    throw new FormatError('file format error')

  const md5 = generateMD5(cleanedJson)

  if (jsonStruct.version < ALLOW_LOW_VERSION)
    throw new ConfigVersionLowError('')

  return {
    isPassCheckMd5: () => Boolean(jsonStruct.md5) && md5 === jsonStruct.md5,
    isPassCheckConfigVersionOld: () => !(jsonStruct.version < VERSION),
    isPassCheckConfigVersionNew: () => !(jsonStruct.version > VERSION),
    isPassCheckConfigVersionBest: () => jsonStruct.version === VERSION,
    jsonStruct,
    hasProperty: (key: string): boolean => key in jsonStruct,
    geticons: (): IconGroup[] => (Array.isArray(jsonStruct.icons) ? normalizeImportGroups(jsonStruct.icons) : []),
  }
}

function transformJson(jsonData: any): JsonStructure | null {
  if (!jsonData || typeof jsonData !== 'object' || Array.isArray(jsonData))
    return null

  const hasStandardKeys = (
    'version' in jsonData
    && 'appName' in jsonData
    && 'exportTime' in jsonData
    && 'appVersion' in jsonData
    && 'md5' in jsonData
  )
  const isSunPanelRelaxed = (
    typeof jsonData.appName === 'string'
    && SUN_PANEL_APPNAME_RE.test(jsonData.appName.trim())
    && Array.isArray(jsonData.icons)
  )

  if (!hasStandardKeys && !isSunPanelRelaxed)
    return null

  const parsedVersion = 'version' in jsonData ? toFiniteNumber(jsonData.version) : VERSION
  if (parsedVersion === null)
    return null
  if (typeof jsonData.appName !== 'string')
    return null
  if ('md5' in jsonData && jsonData.md5 !== undefined && typeof jsonData.md5 !== 'string')
    return null

  if (jsonData.icons !== undefined) {
    if (!Array.isArray(jsonData.icons))
      return null
    for (const grp of jsonData.icons) {
      if (!grp || typeof grp !== 'object' || Array.isArray(grp))
        return null
      if (grp.children !== undefined && grp.children !== null && !Array.isArray(grp.children))
        return null
      if (grp.items !== undefined && grp.items !== null && !Array.isArray(grp.items))
        return null
    }
  }

  return {
    ...jsonData,
    version: parsedVersion,
    appName: jsonData.appName,
    exportTime: toStringSafe(jsonData.exportTime),
    appVersion: toStringSafe(jsonData.appVersion),
    md5: toStringSafe(jsonData.md5),
  } as JsonStructure
}

function generateMD5(jsonString: string): string {
  try {
    const data: any = JSON.parse(stripUtf8Bom(jsonString))
    removeMD5Field(data)
    return CryptoJS.MD5(JSON.stringify(data)).toString()
  }
  catch {
    return ''
  }
}

function removeMD5Field(obj: any): void {
  for (const key in obj) {
    if (key === 'md5') {
      delete obj[key]
      return
    }
  }
}
