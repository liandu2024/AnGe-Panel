const luminanceCache = new Map<string, number | null>()

/**
 * 将壁纸按视口宽高比模拟 `background-size: cover; background-position: center` 裁剪中心可见区，
 * 绘制到 24x24 离屏 Canvas 计算平均感知亮度（0 = 纯黑，1 = 纯白）。
 * 同源壁纸（如 /uploads/...、/assets/...）可精确采样；跨域受限外链平稳回退 null。
 */
export function sampleImageLuminance(src: string, viewportAspect?: number): Promise<number | null> {
  const keyRaw = (src || '').trim()
  if (!keyRaw || typeof window === 'undefined' || typeof document === 'undefined')
    return Promise.resolve(null)

  const defaultRatio = (window.innerWidth > 0 && window.innerHeight > 0)
    ? (window.innerWidth / window.innerHeight)
    : (16 / 9)
  const ratio = (viewportAspect && Number.isFinite(viewportAspect) && viewportAspect > 0)
    ? viewportAspect
    : defaultRatio
  const ratioBucket = Math.round(ratio * 10) / 10
  const cacheKey = `${keyRaw}|${ratioBucket}`

  if (luminanceCache.has(cacheKey))
    return Promise.resolve(luminanceCache.get(cacheKey) ?? null)

  return new Promise((resolve) => {
    const img = new Image()
    if (/^https?:\/\//i.test(keyRaw))
      img.crossOrigin = 'anonymous'

    let settled = false
    const finish = (val: number | null) => {
      if (settled)
        return
      settled = true
      if (val !== null) {
        if (luminanceCache.size > 64) {
          const firstKey = luminanceCache.keys().next().value
          if (firstKey !== undefined)
            luminanceCache.delete(firstKey)
        }
        luminanceCache.set(cacheKey, val)
      }
      resolve(val)
    }

    img.onload = () => {
      try {
        const size = 24
        const canvas = document.createElement('canvas')
        canvas.width = size
        canvas.height = size
        const ctx = canvas.getContext('2d', { willReadFrequently: true })
        if (!ctx) {
          finish(null)
          return
        }
        const iw = img.naturalWidth || img.width
        const ih = img.naturalHeight || img.height
        let sx = 0
        let sy = 0
        let sw = iw
        let sh = ih
        if (iw > 0 && ih > 0) {
          const imgRatio = iw / ih
          if (imgRatio > ratio) {
            sw = ih * ratio
            sx = (iw - sw) / 2
          }
          else {
            sh = iw / ratio
            sy = (ih - sh) / 2
          }
        }
        ctx.drawImage(img, sx, sy, sw, sh, 0, 0, size, size)
        const { data } = ctx.getImageData(0, 0, size, size)
        let total = 0
        let count = 0
        for (let i = 0; i < data.length; i += 4) {
          const alpha = data[i + 3] / 255
          if (alpha <= 0.02)
            continue
          const r = (data[i] * alpha) / 255
          const g = (data[i + 1] * alpha) / 255
          const b = (data[i + 2] * alpha) / 255
          total += 0.299 * r + 0.587 * g + 0.114 * b
          count += 1
        }
        finish(count > 0 ? total / count : 0)
      }
      catch {
        finish(null)
      }
    }

    img.onerror = () => finish(null)
    img.src = keyRaw
  })
}

/**
 * 计算页面实际生效的背景是否为暗色背景：
 * - 纯净画布模式：直接跟随当前主题明暗；
 * - 壁纸模式：用壁纸平均亮度叠加黑色遮罩 luma * (1 - mask) 判断（< 0.5 为暗背景，>= 0.5 为浅背景）；
 * - 跨域无法采样时按遮罩深度与主题兜底。
 */
export function computeEffectiveBackgroundDark(
  isCleanCanvas: boolean,
  isDarkTheme: boolean,
  rawImageLuminance: number | null,
  maskAlphaRaw?: number,
): boolean {
  if (isCleanCanvas)
    return isDarkTheme

  const parsedMask = Number(maskAlphaRaw)
  const mask = Number.isFinite(parsedMask) ? Math.max(0, Math.min(1, parsedMask)) : 0.25

  if (rawImageLuminance !== null && Number.isFinite(rawImageLuminance)) {
    const effectiveLuma = rawImageLuminance * (1 - mask)
    return effectiveLuma < 0.5
  }

  return mask >= 0.35 ? true : isDarkTheme
}
