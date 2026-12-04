import type { GlobalThemeOverrides } from 'naive-ui'
import { computed, onScopeDispose, ref, watch } from 'vue'
import { darkTheme, useOsTheme } from 'naive-ui'
import { useAppStore, usePanelState } from '@/store'
import { resolveBackgroundImageSrc, resolveThemeWallpaperMask } from '@/store/modules/panel/helper'
import { computeEffectiveBackgroundDark, sampleImageLuminance } from '@/utils/backgroundLuminance'
import {
  DEFAULT_CONTROL_BG_OPACITY,
  clampControlBgOpacity,
  computeControlSurfaceCssVars,
} from '@/utils/surfaceAppearance'

export interface ComputedRadiusTokens {
  base: number
  lg: number
  sm: number
  xs: number
  pill: number
}

export function computeGlobalRadiusTokens(enabled?: boolean, rawPx?: number): ComputedRadiusTokens {
  if (enabled === false)
    return { base: 0, lg: 0, sm: 0, xs: 0, pill: 0 }

  const parsed = Number(rawPx)
  const base = Number.isFinite(parsed) ? Math.max(0, Math.min(24, Math.round(parsed))) : 16
  if (base === 0)
    return { base: 0, lg: 0, sm: 0, xs: 0, pill: 0 }

  return {
    base,
    lg: Math.min(28, base + Math.min(4, Math.ceil(base * 0.2))),
    sm: base <= 4 ? base : base - 3,
    xs: base <= 6 ? Math.max(2, base - 2) : base - 5,
    pill: 999,
  }
}

export function useTheme() {
  const appStore = useAppStore()
  const panelState = usePanelState()
  const OsTheme = useOsTheme()

  const isDark = computed(() => {
    if (appStore.theme === 'auto')
      return OsTheme.value === 'dark'
    return appStore.theme === 'dark'
  })

  const radiusTokens = computed(() =>
    computeGlobalRadiusTokens(
      panelState.panelConfig.globalRadiusEnabled,
      panelState.panelConfig.globalRadiusPx,
    ),
  )

  const theme = computed(() => (isDark.value ? darkTheme : undefined))

  const themeOverrides = computed<GlobalThemeOverrides>(() => {
    const r = radiusTokens.value
    const dark = isDark.value

    const accent = dark ? '#2DD4BF' : '#0F766E'
    const accentHover = dark ? '#5EEAD4' : '#115E59'
    const accentPressed = dark ? '#14B8A6' : '#134E4A'
    const surface = dark ? '#1E2530' : '#FFFFFF'
    const subtle = dark ? '#283140' : '#E3E7EF'
    const border = dark ? 'rgba(255, 255, 255, 0.14)' : '#D5DCE6'
    const textPrimary = dark ? '#F3F6FA' : '#111827'
    const textSecondary = dark ? '#A8B3C4' : '#4B5563'
    const textMuted = dark ? '#7B8798' : '#6B7280'

    const radiusSm = `${r.sm}px`
    const radiusXs = `${r.xs}px`
    const radiusBase = `${r.base}px`
    const radiusLg = `${r.lg}px`
    const radiusPill = `${r.pill}px`

    return {
      common: {
        fontFamily: 'Geist, Satoshi, -apple-system, BlinkMacSystemFont, "PingFang SC", "Hiragino Sans GB", "Noto Sans SC", sans-serif',
        fontFamilyMono: '"Geist Mono", "JetBrains Mono", ui-monospace, SFMono-Regular, monospace',
        primaryColor: accent,
        primaryColorHover: accentHover,
        primaryColorPressed: accentPressed,
        primaryColorSuppl: accentHover,
        infoColor: accent,
        infoColorHover: accentHover,
        infoColorPressed: accentPressed,
        successColor: dark ? '#4ADE80' : '#15803D',
        warningColor: dark ? '#FBBF24' : '#B45309',
        errorColor: dark ? '#F87171' : '#B91C1C',
        bodyColor: dark ? '#0D1117' : '#EEF1F6',
        cardColor: surface,
        modalColor: surface,
        popoverColor: surface,
        tableColor: surface,
        inputColor: surface,
        actionColor: subtle,
        borderColor: border,
        dividerColor: border,
        textColorBase: textPrimary,
        textColor1: textPrimary,
        textColor2: textSecondary,
        textColor3: textMuted,
        placeholderColor: textMuted,
        borderRadius: radiusSm,
        borderRadiusSmall: radiusXs,
      },
      Button: {
        borderRadiusTiny: radiusXs,
        borderRadiusSmall: radiusSm,
        borderRadiusMedium: radiusSm,
        borderRadiusLarge: radiusSm,
        borderHover: `1px solid ${dark ? 'rgba(45, 212, 191, 0.55)' : 'rgba(15, 118, 110, 0.56)'}`,
        borderPressed: `1px solid ${accentPressed}`,
        borderFocus: `1px solid ${accent}`,
        textColorHover: accent,
        textColorPressed: accentPressed,
        textColorFocus: accent,
        textColorPrimary: dark ? '#0B0C0E' : '#FFFFFF',
        textColorHoverPrimary: dark ? '#0B0C0E' : '#FFFFFF',
        textColorPressedPrimary: dark ? '#0B0C0E' : '#FFFFFF',
        textColorFocusPrimary: dark ? '#0B0C0E' : '#FFFFFF',
      },
      Card: {
        borderRadius: radiusBase,
        borderColor: border,
        color: surface,
        colorModal: surface,
        paddingSmall: '16px 16px 16px',
        paddingMedium: '16px 16px 16px',
        titleFontSizeSmall: '16px',
        titleFontSizeMedium: '16px',
        closeSize: '28px',
        closeIconSize: '16px',
        closeBorderRadius: radiusXs,
        closeColorHover: dark ? 'rgba(45, 212, 191, 0.15)' : 'rgba(15, 118, 110, 0.10)',
        closeColorPressed: dark ? 'rgba(45, 212, 191, 0.24)' : 'rgba(15, 118, 110, 0.18)',
        closeIconColor: textSecondary,
        closeIconColorHover: accent,
        closeIconColorPressed: accentPressed,
      },
      Dialog: {
        borderRadius: radiusLg,
        color: surface,
        padding: '16px 16px 16px 16px',
        titleFontSize: '16px',
        iconSize: '22px',
        iconMargin: '0 8px 0 0',
        contentMargin: '12px 0 18px 0',
        actionSpace: '10px',
        closeSize: '28px',
        closeIconSize: '16px',
        closeMargin: '14px 16px 0 0',
        closeBorderRadius: radiusXs,
        closeColorHover: dark ? 'rgba(45, 212, 191, 0.15)' : 'rgba(15, 118, 110, 0.10)',
        closeColorPressed: dark ? 'rgba(45, 212, 191, 0.24)' : 'rgba(15, 118, 110, 0.18)',
        closeIconColor: textSecondary,
        closeIconColorHover: accent,
        closeIconColorPressed: accentPressed,
      },
      Input: {
        borderRadius: radiusSm,
        color: surface,
        colorFocus: surface,
        border: `1px solid ${border}`,
        borderHover: `1px solid ${dark ? 'rgba(45, 212, 191, 0.55)' : 'rgba(15, 118, 110, 0.56)'}`,
        borderFocus: `1px solid ${accent}`,
        boxShadowFocus: `0 0 0 2px ${dark ? 'rgba(45, 212, 191, 0.24)' : 'rgba(15, 118, 110, 0.18)'}`,
      },
      Select: {
        peers: {
          InternalSelection: {
            borderRadius: radiusSm,
            color: surface,
            border: `1px solid ${border}`,
            borderHover: `1px solid ${dark ? 'rgba(45, 212, 191, 0.55)' : 'rgba(15, 118, 110, 0.56)'}`,
            borderActive: `1px solid ${accent}`,
            borderFocus: `1px solid ${accent}`,
            boxShadowActive: `0 0 0 2px ${dark ? 'rgba(45, 212, 191, 0.24)' : 'rgba(15, 118, 110, 0.18)'}`,
            boxShadowFocus: `0 0 0 2px ${dark ? 'rgba(45, 212, 191, 0.24)' : 'rgba(15, 118, 110, 0.18)'}`,
          },
          InternalSelectMenu: {
            borderRadius: radiusSm,
            color: surface,
          },
        },
      },
      Dropdown: {
        borderRadius: radiusSm,
        color: surface,
      },
      Popover: {
        borderRadius: radiusSm,
        color: surface,
      },
      Tooltip: {
        borderRadius: radiusSm,
        color: surface,
        textColor: textPrimary,
      },
      Alert: {
        borderRadius: radiusSm,
      },
      Tag: {
        borderRadius: radiusXs,
      },
      Tabs: {
        tabBorderRadius: radiusXs,
      },
      Switch: {
        railBorderRadiusSmall: radiusPill,
        railBorderRadiusMedium: radiusPill,
        railBorderRadiusLarge: radiusPill,
      },
      DataTable: {
        borderRadius: radiusSm,
        thColor: subtle,
        tdColor: surface,
        borderColor: border,
      },
    }
  })

  const wallpaperLuma = ref<number | null>(null)
  let wallpaperSampleSeq = 0
  let wallpaperSampleTimer: ReturnType<typeof setTimeout> | null = null

  function clearWallpaperSampleTimer() {
    if (wallpaperSampleTimer !== null) {
      clearTimeout(wallpaperSampleTimer)
      wallpaperSampleTimer = null
    }
  }

  onScopeDispose(() => {
    clearWallpaperSampleTimer()
  })

  watch(
    [
      () => panelState.panelConfig.cleanCanvasMode,
      () => panelState.panelConfig.backgroundImageSrc,
    ],
    ([cleanCanvas, rawSrc], prev) => {
      const seq = ++wallpaperSampleSeq
      clearWallpaperSampleTimer()
      if (cleanCanvas === true) {
        wallpaperLuma.value = null
        return
      }
      const effectiveSrc = resolveBackgroundImageSrc(rawSrc)
      const runSample = () => {
        sampleImageLuminance(effectiveSrc).then((luma) => {
          if (seq === wallpaperSampleSeq)
            wallpaperLuma.value = luma
        })
      }
      // 首次加载立即采样；后续编辑背景地址时做 250ms 防抖避免逐字符发图请求
      if (!prev) {
        runSample()
      }
      else {
        wallpaperSampleTimer = setTimeout(() => {
          wallpaperSampleTimer = null
          runSample()
        }, 250)
      }
    },
    { immediate: true },
  )

  const effectiveBackgroundMask = computed(() =>
    resolveThemeWallpaperMask(panelState.panelConfig, isDark.value),
  )

  const isDarkBackground = computed(() => {
    const clean = panelState.panelConfig.cleanCanvasMode === true
    return computeEffectiveBackgroundDark(
      clean,
      isDark.value,
      wallpaperLuma.value,
      effectiveBackgroundMask.value,
    )
  })

  const surfaceCssVars = computed(() => {
    const dark = isDark.value
    const clean = panelState.panelConfig.cleanCanvasMode === true
    const opacity = clampControlBgOpacity(panelState.panelConfig.controlBgOpacity, DEFAULT_CONTROL_BG_OPACITY)
    return computeControlSurfaceCssVars(opacity, dark, clean, isDarkBackground.value)
  })

  watch(
    isDark,
    (dark) => {
      const root = document.documentElement
      if (dark)
        root.classList.add('dark')
      else
        root.classList.remove('dark')
      root.style.colorScheme = dark ? 'dark' : 'light'
    },
    { immediate: true },
  )

  watch(
    radiusTokens,
    (r) => {
      const root = document.documentElement.style
      root.setProperty('--sp-ui-radius', `${r.base}px`)
      root.setProperty('--sp-ui-radius-lg', `${r.lg}px`)
      root.setProperty('--sp-ui-radius-sm', `${r.sm}px`)
      root.setProperty('--sp-ui-radius-xs', `${r.xs}px`)
      root.setProperty('--sp-ui-radius-pill', `${r.pill}px`)
    },
    { immediate: true },
  )

  watch(
    surfaceCssVars,
    (vars) => {
      const root = document.documentElement.style
      for (const [key, value] of Object.entries(vars))
        root.setProperty(key, value)
    },
    { immediate: true },
  )

  watch(
    effectiveBackgroundMask,
    (mask) => {
      document.documentElement.style.setProperty('--sp-wallpaper-mask-bg', `rgba(0, 0, 0, ${mask})`)
    },
    { immediate: true },
  )

  return { isDark, isDarkBackground, effectiveBackgroundMask, theme, themeOverrides, radiusTokens, surfaceCssVars }
}
