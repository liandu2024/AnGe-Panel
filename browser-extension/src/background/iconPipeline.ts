import type { ItemIconInfo, PanelSession, ResolvedLang } from '@/shared/types'
import { buildTextIconInfo } from '@/shared/textIcon'
import { extractItemDomainKey } from '@/shared/url'
import {
  fetchSiteFaviconServer,
  uploadBatchIconBlobs,
  uploadSingleIconBlob,
} from './apiClient'

const SENTINEL_URL = 'https://invalid.ange-panel-sentinel.test/'
let cachedSentinelHash: string | null = null

async function sha256Hex(buffer: ArrayBuffer): Promise<string> {
  const digest = await crypto.subtle.digest('SHA-256', buffer)
  return Array.from(new Uint8Array(digest))
    .map(b => b.toString(16).padStart(2, '0'))
    .join('')
}

function blobToDataUrl(blob: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onloadend = () => resolve(typeof reader.result === 'string' ? reader.result : '')
    reader.onerror = () => reject(new Error('FileReader failed'))
    reader.readAsDataURL(blob)
  })
}

/**
 * 将任意浏览器可读图像 Blob 归一化为紧凑清晰的 PNG Blob（最大 96x96），
 * 确保 100% 通过后端 validateUploadedImageHeader 魔数校验并兼容亮暗双主题。
 */
async function normalizeToPngBlob(blob: Blob, maxDim = 96): Promise<Blob | null> {
  if (blob.size < 32 || blob.size > 2 * 1024 * 1024)
    return null

  // 已是合法小型 PNG 直接复用
  if (blob.type === 'image/png' && blob.size <= 32 * 1024)
    return blob

  if (typeof createImageBitmap !== 'function' || typeof OffscreenCanvas !== 'function')
    return blob.type === 'image/png' ? blob : null

  try {
    const bitmap = await createImageBitmap(blob)
    try {
      if (bitmap.width <= 0 || bitmap.height <= 0)
        return null
      const scale = Math.min(1, maxDim / Math.max(bitmap.width, bitmap.height))
      const w = Math.max(16, Math.round(bitmap.width * scale))
      const h = Math.max(16, Math.round(bitmap.height * scale))
      const canvas = new OffscreenCanvas(w, h)
      const ctx = canvas.getContext('2d')
      if (!ctx)
        return null
      ctx.drawImage(bitmap, 0, 0, w, h)
      return await canvas.convertToBlob({ type: 'image/png' })
    }
    finally {
      bitmap.close()
    }
  }
  catch {
    return null
  }
}

async function fetchImageBlob(url: string, timeoutMs = 4500): Promise<Blob | null> {
  if (!url)
    return null
  const lower = url.toLowerCase()
  if (
    !lower.startsWith('http://')
    && !lower.startsWith('https://')
    && !lower.startsWith('data:image/')
    && !lower.startsWith('chrome-extension://')
  ) {
    return null
  }

  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), timeoutMs)
  try {
    const resp = await fetch(url, { signal: controller.signal })
    if (!resp.ok)
      return null
    const blob = await resp.blob()
    if (!blob || blob.size < 32)
      return null
    return blob
  }
  catch {
    return null
  }
  finally {
    clearTimeout(timer)
  }
}

async function fetchLocalExtensionFavicon(pageUrl: string): Promise<{ blob: Blob; hash: string } | null> {
  try {
    const favUrl = chrome.runtime.getURL(`/_favicon/?pageUrl=${encodeURIComponent(pageUrl)}&size=64`)
    const blob = await fetchImageBlob(favUrl, 2000)
    if (!blob)
      return null
    const buf = await blob.arrayBuffer()
    if (buf.byteLength < 60)
      return null
    const hash = await sha256Hex(buf)
    return { blob, hash }
  }
  catch {
    return null
  }
}

async function getSentinelFaviconHash(): Promise<string> {
  if (cachedSentinelHash !== null)
    return cachedSentinelHash
  const res = await fetchLocalExtensionFavicon(SENTINEL_URL)
  cachedSentinelHash = res?.hash || ''
  return cachedSentinelHash
}

/**
 * 单条快捷添加三级图标落盘管线：
 * 1) 优先从浏览器侧拉取 tab.favIconUrl（或本地 _favicon）压缩为 PNG 上传至面板 /uploads/（兼容内网与需登录站点）
 * 2) 失败则调用后端 /api/panel/itemIcon/getSiteFavicon 兜底抓取落盘
 * 3) 均无法取得时，优雅降级为 AnGe-Panel 原生文字图标（itemType: 1）
 */
export async function resolveSingleItemIcon(
  session: PanelSession,
  params: { title: string; url: string; favIconUrl?: string; lang: ResolvedLang },
): Promise<ItemIconInfo> {
  const domainKey = extractItemDomainKey(params.url) || 'site'
  const safeBase = domainKey.replace(/[^a-zA-Z0-9._-]+/g, '_').slice(0, 60) || 'site'

  // Tier 1: 浏览器当前标签页 favIconUrl
  if (params.favIconUrl) {
    const rawBlob = await fetchImageBlob(params.favIconUrl)
    if (rawBlob) {
      const pngBlob = await normalizeToPngBlob(rawBlob, 96)
      if (pngBlob) {
        const uploadedUrl = await uploadSingleIconBlob(session, pngBlob, `${safeBase}.png`, params.lang)
        if (uploadedUrl) {
          return { itemType: 2, src: uploadedUrl, text: '', backgroundColor: '' }
        }
      }
    }
  }

  // Tier 1b: MV3 本地 _favicon 缓存（通过哨兵排除默认地球占位图）
  const sentinel = await getSentinelFaviconHash()
  const localFav = await fetchLocalExtensionFavicon(params.url)
  if (localFav && (!sentinel || localFav.hash !== sentinel)) {
    const pngBlob = await normalizeToPngBlob(localFav.blob, 96)
    if (pngBlob) {
      const uploadedUrl = await uploadSingleIconBlob(session, pngBlob, `${safeBase}.png`, params.lang)
      if (uploadedUrl) {
        return { itemType: 2, src: uploadedUrl, text: '', backgroundColor: '' }
      }
    }
  }

  // Tier 2: 服务端兜底抓取落盘
  const serverFav = await fetchSiteFaviconServer(session, params.url, params.lang)
  if (serverFav?.iconUrl) {
    return { itemType: 2, src: serverFav.iconUrl, text: '', backgroundColor: '' }
  }

  // Tier 3: 自动降级文字图标
  return buildTextIconInfo(params.title, params.url)
}

/**
 * 批量同步收藏夹图标管线：
 * - 离线毫秒级读取 MV3 _favicon 缓存，按域名去重避免重复上传
 * - 通过哨兵地球占位图哈希精准识别无图标站点，立即降级文字图标
 * - 命中真实图标按每批 20 张经 /api/file/uploadFiles?fileType=icon 批量落盘
 */
export async function resolveBatchIconsForSync(
  session: PanelSession,
  items: Array<{ title: string; url: string }>,
  lang: ResolvedLang,
): Promise<{
  iconsByUrl: Map<string, ItemIconInfo>
  uploadedCount: number
  textFallbackCount: number
}> {
  const sentinelHash = await getSentinelFaviconHash()
  const uniqueByDomain = new Map<string, { url: string; title: string }>()
  for (const it of items) {
    const dk = extractItemDomainKey(it.url) || it.url
    if (!uniqueByDomain.has(dk))
      uniqueByDomain.set(dk, it)
  }

  const uploadEntries: Array<{ key: string; blob: Blob; filename: string }> = []
  const blobByDomain = new Map<string, Blob>()

  let idx = 0
  const domainEntries = Array.from(uniqueByDomain.entries())
  const CONCURRENCY = 12

  const workers = Array.from({ length: Math.min(CONCURRENCY, domainEntries.length) }, async () => {
    while (idx < domainEntries.length) {
      const myIdx = idx++
      const [dk, sample] = domainEntries[myIdx]
      const fav = await fetchLocalExtensionFavicon(sample.url)
      if (!fav || (sentinelHash && fav.hash === sentinelHash))
        continue
      const pngBlob = await normalizeToPngBlob(fav.blob, 64)
      if (!pngBlob)
        continue
      const safeName = `${myIdx}_${dk.replace(/[^a-zA-Z0-9._-]+/g, '_').slice(0, 48)}.png`
      blobByDomain.set(dk, pngBlob)
      uploadEntries.push({ key: dk, blob: pngBlob, filename: safeName })
    }
  })
  await Promise.all(workers)

  const uploadedMap = uploadEntries.length > 0
    ? await uploadBatchIconBlobs(session, uploadEntries, lang)
    : new Map<string, string>()

  const iconsByUrl = new Map<string, ItemIconInfo>()
  let uploadedCount = 0
  let textFallbackCount = 0

  for (const it of items) {
    const dk = extractItemDomainKey(it.url) || it.url
    const serverPath = uploadedMap.get(dk)
    if (serverPath) {
      iconsByUrl.set(it.url, { itemType: 2, src: serverPath, text: '', backgroundColor: '' })
      uploadedCount++
      continue
    }
    // 上传失败但本地有紧凑 PNG（≤16KB）时安全回退为标准 base64 data URI
    const localBlob = blobByDomain.get(dk)
    if (localBlob && localBlob.size <= 16 * 1024) {
      try {
        const dataUrl = await blobToDataUrl(localBlob)
        if (dataUrl.startsWith('data:image/png;base64,')) {
          iconsByUrl.set(it.url, { itemType: 2, src: dataUrl, text: '', backgroundColor: '' })
          uploadedCount++
          continue
        }
      }
      catch {
        // fall through to text icon
      }
    }
    iconsByUrl.set(it.url, buildTextIconInfo(it.title, it.url))
    textFallbackCount++
  }

  return { iconsByUrl, uploadedCount, textFallbackCount }
}
