import CryptoJS from 'crypto-js'
import { formatDatePattern } from '@/utils/cmn'

const VERSION = 1 // 当前配置文件版本
const ALLOW_LOW_VERSION = 1 // 最小支持的配置文件版本号
const APPNAME = 'Sun-Panel-Config'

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
  appName: 'Sun-Panel-Config'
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
  lanUrl: string
  extraLinks?: Panel.ItemExtraLink[]
  description: string
  note?: string
  openMethod: number
  pinned?: boolean
}

export interface IconGroup {
  title: string
  sort: number
  groupType?: 'website' | 'webpage'
  children: Icon[]
}

interface ExportJsonResult {
  addIconsData(datas: IconGroup[]): ExportJsonResult
  exportFile(): void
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

export function importJsonString(jsonString: string): ImportJsonResult | null {
  let data: any
  try {
    data = JSON.parse(jsonString)
  }
  catch {
    throw new FormatError('file format error')
  }

  const jsonStruct = transformJson(data)
  const md5 = generateMD5(jsonString)

  if (!jsonStruct)
    throw new FormatError('file format error')

  if (data.version < ALLOW_LOW_VERSION)
    throw new ConfigVersionLowError('')

  return {
    isPassCheckMd5: () => md5 === jsonStruct.md5,
    isPassCheckConfigVersionOld: () => !(jsonStruct.version < VERSION),
    isPassCheckConfigVersionNew: () => !(jsonStruct.version > VERSION),
    isPassCheckConfigVersionBest: () => jsonStruct.version === VERSION,
    jsonStruct,
    hasProperty: (key: string): boolean => key in jsonStruct,
    geticons: (): IconGroup[] => jsonStruct.icons || [],
  }
}

function transformJson(jsonData: any): JsonStructure | null {
  const requiredKeys: Array<keyof JsonStructure> = ['version', 'appName', 'exportTime', 'appVersion', 'md5']
  for (const key of requiredKeys) {
    if (!(key in jsonData))
      return null
  }
  return jsonData as JsonStructure
}

function generateMD5(jsonString: string): string {
  try {
    const data: any = JSON.parse(jsonString)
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
