export const CONTROL_BG_LIGHT = '#FFFFFF'
export const CONTROL_BG_DARK = '#1E2530'
// 底层字段 controlBgOpacity 存储不透明度（0 = 全透，100 = 实色）；默认 35% 不透明 = 65% 透明度
export const DEFAULT_CONTROL_BG_OPACITY = 35
export const DEFAULT_CONTROL_BG_TRANSPARENCY = 100 - DEFAULT_CONTROL_BG_OPACITY
export const HOVER_OPACITY_BOOST = 20

// 动态悬停双色系统：沉稳主题深松石绿（#0F5E57，边框采用半透明柔化）与极浅暖黄（#FEF3C7）
export const HOVER_DEEP_TEAL = '#0F5E57'
export const HOVER_DEEP_TEAL_BORDER = 'rgba(15, 118, 110, 0.56)'
export const HOVER_DEEP_BLUE = HOVER_DEEP_TEAL
export const HOVER_DEEP_BLUE_BORDER = HOVER_DEEP_TEAL_BORDER
export const HOVER_SOFT_YELLOW = '#FEF3C7'
export const HOVER_SOFT_YELLOW_BORDER = 'rgba(254, 243, 199, 0.45)'

export function clampControlBgOpacity(raw: unknown, fallback = DEFAULT_CONTROL_BG_OPACITY): number {
  const n = Number(raw)
  if (!Number.isFinite(n))
    return fallback
  return Math.max(0, Math.min(100, Math.round(n)))
}

export function opacityToTransparency(opacityPercent: number): number {
  return 100 - clampControlBgOpacity(opacityPercent)
}

export function transparencyToOpacity(transparencyPercent: number): number {
  return 100 - clampControlBgOpacity(transparencyPercent, DEFAULT_CONTROL_BG_TRANSPARENCY)
}

function formatAlpha(alpha: number): string {
  const clamped = Math.max(0, Math.min(1, alpha))
  if (clamped === 0 || clamped === 1)
    return String(clamped)
  return clamped.toFixed(2).replace(/0$/, '')
}

export function controlBgRgba(isDark: boolean, opacityPercent: number): string {
  const alpha = formatAlpha(clampControlBgOpacity(opacityPercent) / 100)
  return isDark ? `rgba(30, 37, 48, ${alpha})` : `rgba(255, 255, 255, ${alpha})`
}

export interface ComputedSurfaceCssVars {
  '--sp-control-bg': string
  '--sp-control-bg-hover': string
  '--sp-control-blur': string
  '--sp-control-border': string
  '--sp-control-ink': string
  '--sp-control-ink-secondary': string
  '--sp-control-subtle': string
  '--sp-control-rest-shadow': string
  '--sp-control-hover-glow': string
  '--sp-control-focus-glow': string
  '--sp-hover-border-color': string
  '--sp-hover-text-on-bg': string
  '--sp-hover-text-on-surface': string
  '--sp-hover-text-glow': string
  '--sp-bg-text': string
  '--sp-bg-text-muted': string
  '--sp-bg-sep': string
  '--sp-tooltip-bg': string
  '--sp-tooltip-ink': string
  '--sp-tooltip-border': string

  '--sp-icon-surface-bg': string
  '--sp-icon-surface-bg-hover': string
  '--sp-icon-surface-blur': string
  '--sp-icon-surface-ink': string
  '--sp-icon-surface-ink-secondary': string
  '--sp-icon-slot-bg': string
  '--sp-icon-skeleton-bg': string
  '--sp-icon-skeleton-bg-end': string

  '--sp-search-surface-bg': string
  '--sp-search-surface-bg-hover': string
  '--sp-search-surface-blur': string
  '--sp-search-surface-ink': string
  '--sp-search-surface-ink-muted': string
  '--sp-search-surface-border': string
  '--sp-search-surface-subtle': string

  '--sp-tabs-surface-bg': string
  '--sp-tabs-surface-bg-hover': string
  '--sp-tabs-surface-blur': string
  '--sp-tabs-surface-border': string
  '--sp-tabs-surface-ink': string
  '--sp-tabs-surface-ink-hover': string
  '--sp-tabs-active-bg': string
  '--sp-tabs-active-ink': string
  '--sp-tabs-active-shadow': string
}

export function computeControlSurfaceCssVars(
  opacityPercent: number,
  isDark: boolean,
  isCleanCanvas: boolean,
  isDarkBackground = isDark,
): ComputedSurfaceCssVars {
  const opacity = clampControlBgOpacity(opacityPercent)
  // 纯净画布模式无背景图，低不透明度叠在纯色画布上会导致前景与背景难以区分；
  // 非全透档位在纯净画布下平滑映射到 78%–100% 实感表面，保留全透 (0) 选项与顺滑可调性
  const effectiveOpacity = (isCleanCanvas && opacity > 0)
    ? Math.round(78 + (opacity / 100) * 22)
    : opacity
  const alpha = effectiveOpacity / 100
  const hoverEffectiveOpacity = Math.min(100, effectiveOpacity + HOVER_OPACITY_BOOST)
  const bg = (isCleanCanvas && isDark)
    ? `rgba(34, 42, 56, ${formatAlpha(alpha)})`
    : controlBgRgba(isDark, effectiveOpacity)
  const bgHover = (isCleanCanvas && isDark)
    ? `rgba(42, 52, 68, ${formatAlpha(hoverEffectiveOpacity / 100)})`
    : controlBgRgba(isDark, hoverEffectiveOpacity)
  // 纯净画布模式为纯色背景，开启 backdrop-filter 无视觉增益却消耗大量 GPU 合成层；仅壁纸态半透明时启用模糊
  const blur = (!isCleanCanvas && opacity > 0 && opacity < 100) ? 'blur(12px)' : 'none'

  // 高透明（低不透明度）时以底层画布明暗决定前景色；中高不透明度下浅色配深字、深色(#1E2530)配浅字
  const useLightSurfaceText = effectiveOpacity < 35
    ? !isDarkBackground
    : !isDark

  const ink = useLightSurfaceText ? '#111827' : '#F3F6FA'
  const inkSecondary = useLightSurfaceText ? '#4B5563' : 'rgba(243, 246, 250, 0.76)'
  const inkMuted = useLightSurfaceText ? '#6B7280' : 'rgba(243, 246, 250, 0.62)'
  const border = useLightSurfaceText
    ? (isCleanCanvas ? '#D5DCE6' : 'rgba(15, 23, 42, 0.14)')
    : 'rgba(255, 255, 255, 0.18)'
  const subtle = useLightSurfaceText ? 'rgba(15, 23, 42, 0.06)' : 'rgba(255, 255, 255, 0.10)'

  // 选中页签严格跟随统一透明度缩放，并在浅/深、透明/实色下均保持清晰区分
  let tabsActiveBg: string
  let tabsActiveInk: string
  if (alpha === 0) {
    tabsActiveBg = 'transparent'
    tabsActiveInk = ink
  }
  else if (isDark) {
    tabsActiveBg = isCleanCanvas
      ? `rgba(255, 255, 255, ${formatAlpha(Math.max(0.14, alpha * 0.16))})`
      : `rgba(255, 255, 255, ${formatAlpha(alpha * 0.24)})`
    tabsActiveInk = '#FFFFFF'
  }
  else if (effectiveOpacity >= 78) {
    // 浅色接近不透明纯白外轨时，使用淡冷灰胶囊凸显选中态，避免白叠白不可见
    tabsActiveBg = `rgba(15, 23, 42, ${formatAlpha(Math.max(0.075, alpha * 0.09))})`
    tabsActiveInk = '#111827'
  }
  else if (effectiveOpacity < 35 && !isCleanCanvas && isDarkBackground) {
    tabsActiveBg = `rgba(255, 255, 255, ${formatAlpha(alpha * 0.9)})`
    tabsActiveInk = '#FFFFFF'
  }
  else {
    tabsActiveBg = `rgba(255, 255, 255, ${formatAlpha(alpha * 0.9)})`
    tabsActiveInk = '#111827'
  }

  const tooltipAlpha = formatAlpha(Math.max(isDark ? 0.88 : 0.86, alpha))
  const tooltipBg = isDark
    ? `rgba(30, 37, 48, ${tooltipAlpha})`
    : `rgba(255, 255, 255, ${tooltipAlpha})`
  const tooltipInk = isDark ? '#F3F6FA' : '#111827'
  const tooltipBorder = isDark
    ? 'rgba(255, 255, 255, 0.18)'
    : (isCleanCanvas ? '#D5DCE6' : 'rgba(15, 23, 42, 0.14)')

  // 四象限动态悬停体系：
  // - 1px 内边框色按组件主题反色（浅色主题 -> 柔和主题绿，暗色主题 -> 极浅淡黄）
  // - 外光晕与背景上的悬停文字按背景明暗反色（暗色背景 -> 极浅淡黄，浅色背景 -> 柔和主题绿暗光晕）
  // - 组件内部的悬停文字按实际视觉底色反色（低透明度透底时按背景明暗，否则按组件主题明暗）
  // - 背景常态文字无光晕/阴影：暗色背景用白色，浅色背景用深黑色
  const hoverBorderColor = isDark ? HOVER_SOFT_YELLOW_BORDER : HOVER_DEEP_TEAL_BORDER
  const hoverHalo = isDarkBackground
    ? '0 0 12px rgba(254, 243, 199, 0.18), 0 0 4px rgba(254, 243, 199, 0.12)'
    : '0 0 14px rgba(15, 118, 110, 0.24), 0 0 4px rgba(15, 118, 110, 0.16)'
  const focusHalo = isDarkBackground
    ? '0 0 14px rgba(254, 243, 199, 0.24), 0 0 5px rgba(254, 243, 199, 0.16)'
    : '0 0 16px rgba(15, 118, 110, 0.32), 0 0 5px rgba(15, 118, 110, 0.20)'

  const hoverGlow = `inset 0 0 0 1px ${hoverBorderColor}, ${hoverHalo}`
  const focusGlow = `inset 0 0 0 1px ${hoverBorderColor}, ${focusHalo}`
  const restShadow = (isCleanCanvas && opacity > 0)
    ? (isDark ? 'inset 0 0 0 1px rgba(255, 255, 255, 0.09)' : 'inset 0 0 0 1px rgba(15, 23, 42, 0.08)')
    : 'none'
  const hoverTextOnBg = isDarkBackground ? HOVER_SOFT_YELLOW : HOVER_DEEP_TEAL
  const hoverTextGlow = isDarkBackground
    ? '0 0 8px rgba(254, 243, 199, 0.22)'
    : '0 0 7px rgba(15, 118, 110, 0.20)'
  const isTransparentOnWallpaper = !isCleanCanvas && opacity < 35
  const hoverTextOnSurface = isTransparentOnWallpaper
    ? hoverTextOnBg
    : (isDark ? HOVER_SOFT_YELLOW : HOVER_DEEP_TEAL)

  const bgText = isDarkBackground ? '#FFFFFF' : '#111827'
  const bgTextMuted = isDarkBackground ? 'rgba(255, 255, 255, 0.82)' : 'rgba(17, 24, 39, 0.72)'
  const bgSep = isDarkBackground ? 'rgba(255, 255, 255, 0.38)' : 'rgba(17, 24, 39, 0.26)'

  // 骨架屏复用当前图标背景色并在同色系更柔和的不透明度之间呼吸，避免刺眼纯白
  const skeletonEndAlpha = formatAlpha(alpha * 0.6)
  const skeletonBg = effectiveOpacity > 0
    ? bg
    : isCleanCanvas
      ? (isDark ? 'rgba(255, 255, 255, 0.08)' : 'rgba(15, 23, 42, 0.08)')
      : (isDark ? 'rgba(30, 37, 48, 0.22)' : 'rgba(255, 255, 255, 0.16)')
  const skeletonBgEnd = effectiveOpacity > 0
    ? ((isCleanCanvas && isDark)
        ? `rgba(34, 42, 56, ${skeletonEndAlpha})`
        : (isDark ? `rgba(30, 37, 48, ${skeletonEndAlpha})` : `rgba(255, 255, 255, ${skeletonEndAlpha})`))
    : isCleanCanvas
      ? (isDark ? 'rgba(255, 255, 255, 0.04)' : 'rgba(15, 23, 42, 0.04)')
      : (isDark ? 'rgba(30, 37, 48, 0.12)' : 'rgba(255, 255, 255, 0.08)')

  return {
    '--sp-control-bg': bg,
    '--sp-control-bg-hover': bgHover,
    '--sp-control-blur': blur,
    '--sp-control-border': border,
    '--sp-control-ink': ink,
    '--sp-control-ink-secondary': inkSecondary,
    '--sp-control-subtle': subtle,
    '--sp-control-rest-shadow': restShadow,
    '--sp-control-hover-glow': hoverGlow,
    '--sp-control-focus-glow': focusGlow,
    '--sp-hover-border-color': hoverBorderColor,
    '--sp-hover-text-on-bg': hoverTextOnBg,
    '--sp-hover-text-on-surface': hoverTextOnSurface,
    '--sp-hover-text-glow': hoverTextGlow,
    '--sp-bg-text': bgText,
    '--sp-bg-text-muted': bgTextMuted,
    '--sp-bg-sep': bgSep,
    '--sp-tooltip-bg': tooltipBg,
    '--sp-tooltip-ink': tooltipInk,
    '--sp-tooltip-border': tooltipBorder,

    '--sp-icon-surface-bg': bg,
    '--sp-icon-surface-bg-hover': bgHover,
    // 高密度滚动列表项禁用逐项 backdrop-filter，避免上百个并发 GPU RenderPass 阻塞滚动光栅化导致文字/图标延迟显现
    '--sp-icon-surface-blur': 'none',
    '--sp-icon-surface-ink': ink,
    '--sp-icon-surface-ink-secondary': inkSecondary,
    '--sp-icon-slot-bg': opacity === 0
      ? 'transparent'
      : (useLightSurfaceText ? 'rgba(15, 23, 42, 0.05)' : 'rgba(255, 255, 255, 0.08)'),
    '--sp-icon-skeleton-bg': skeletonBg,
    '--sp-icon-skeleton-bg-end': skeletonBgEnd,

    '--sp-search-surface-bg': bg,
    '--sp-search-surface-bg-hover': bgHover,
    '--sp-search-surface-blur': blur,
    '--sp-search-surface-ink': ink,
    '--sp-search-surface-ink-muted': inkMuted,
    '--sp-search-surface-border': border,
    '--sp-search-surface-subtle': subtle,

    '--sp-tabs-surface-bg': bg,
    '--sp-tabs-surface-bg-hover': bgHover,
    '--sp-tabs-surface-blur': blur,
    '--sp-tabs-surface-border': border,
    '--sp-tabs-surface-ink': inkSecondary,
    '--sp-tabs-surface-ink-hover': hoverTextOnSurface,
    '--sp-tabs-active-bg': tabsActiveBg,
    '--sp-tabs-active-ink': tabsActiveInk,
    '--sp-tabs-active-shadow': 'none',
  }
}
