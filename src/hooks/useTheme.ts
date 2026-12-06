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
  const base = Number.isFinite(parsed) ? Math.max(0, Math.min(30, Math.round(parsed))) : 16
  if (base === 0)
    return { base: 0, lg: 0, sm: 0, xs: 0, pill: 0 }

  return {
    base,
    lg: Math.min(34, base + Math.min(4, Math.ceil(base * 0.2))),
    sm: base <= 4 ? base : Math.min(26, base - 3),
    xs: base <= 6 ? Math.max(2, base - 2) : Math.min(22, base - 5),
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
    const fieldWarnColor = dark ? '#FB923C' : '#EA6A15'
    const fieldWarnBg = dark ? '#282018' : '#FFF8F1'
    const fieldWarnRing = dark ? 'rgba(251, 146, 60, 0.26)' : 'rgba(234, 106, 21, 0.20)'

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
        bodyColor: dark ? '#0A0D12' : '#E2E8F0',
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
        heightTiny: '28px',
        heightSmall: '34px',
        heightMedium: '38px',
        heightLarge: '44px',
      },
      Button: {
        fontWeight: '500',
        heightTiny: '28px',
        heightSmall: '34px',
        heightMedium: '38px',
        heightLarge: '44px',
        paddingTiny: '0 12px',
        paddingSmall: '0 16px',
        paddingMedium: '0 18px',
        paddingLarge: '0 22px',
        paddingRoundTiny: '0 14px',
        paddingRoundSmall: '0 18px',
        paddingRoundMedium: '0 20px',
        paddingRoundLarge: '0 24px',
        fontSizeTiny: '12.5px',
        fontSizeSmall: '13.5px',
        fontSizeMedium: '14px',
        fontSizeLarge: '15px',
        iconSizeTiny: '14px',
        iconSizeSmall: '16px',
        iconSizeMedium: '17px',
        iconSizeLarge: '18px',
        iconMarginTiny: '6px',
        iconMarginSmall: '6px',
        iconMarginMedium: '7px',
        iconMarginLarge: '8px',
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
        colorPrimary: '#0F766E',
        colorHoverPrimary: dark ? '#138A80' : '#115E59',
        colorPressedPrimary: dark ? '#0D645D' : '#134E4A',
        colorFocusPrimary: dark ? '#138A80' : '#115E59',
        colorDisabledPrimary: '#0F766E',
        borderPrimary: dark ? '1px solid rgba(255, 255, 255, 0.08)' : '1px solid rgba(15, 118, 110, 0.24)',
        borderHoverPrimary: dark ? '1px solid rgba(45, 212, 191, 0.28)' : '1px solid rgba(15, 118, 110, 0.42)',
        borderPressedPrimary: dark ? '1px solid rgba(255, 255, 255, 0.08)' : '1px solid rgba(15, 118, 110, 0.42)',
        borderFocusPrimary: dark ? '1px solid rgba(45, 212, 191, 0.36)' : '1px solid rgba(15, 118, 110, 0.52)',
        borderDisabledPrimary: dark ? '1px solid rgba(255, 255, 255, 0.06)' : '1px solid rgba(15, 118, 110, 0.2)',
        rippleColorPrimary: dark ? 'rgba(45, 212, 191, 0.22)' : 'rgba(15, 118, 110, 0.22)',
        textColorPrimary: dark ? '#F4F4F5' : '#FFFFFF',
        textColorHoverPrimary: '#FFFFFF',
        textColorPressedPrimary: dark ? '#F4F4F5' : '#FFFFFF',
        textColorFocusPrimary: '#FFFFFF',
        textColorDisabledPrimary: dark ? '#F4F4F5' : '#FFFFFF',
        textColorTextPrimary: accent,
        textColorTextHoverPrimary: accentHover,
        textColorTextPressedPrimary: accentPressed,
        textColorTextFocusPrimary: accentHover,
        textColorGhostPrimary: accent,
        textColorGhostHoverPrimary: accentHover,
        textColorGhostPressedPrimary: accentPressed,
        textColorGhostFocusPrimary: accentHover,
        colorInfo: '#0F766E',
        colorHoverInfo: dark ? '#138A80' : '#115E59',
        colorPressedInfo: dark ? '#0D645D' : '#134E4A',
        colorFocusInfo: dark ? '#138A80' : '#115E59',
        colorDisabledInfo: '#0F766E',
        borderInfo: dark ? '1px solid rgba(255, 255, 255, 0.08)' : '1px solid rgba(15, 118, 110, 0.24)',
        borderHoverInfo: dark ? '1px solid rgba(45, 212, 191, 0.28)' : '1px solid rgba(15, 118, 110, 0.42)',
        borderPressedInfo: dark ? '1px solid rgba(255, 255, 255, 0.08)' : '1px solid rgba(15, 118, 110, 0.42)',
        borderFocusInfo: dark ? '1px solid rgba(45, 212, 191, 0.36)' : '1px solid rgba(15, 118, 110, 0.52)',
        borderDisabledInfo: dark ? '1px solid rgba(255, 255, 255, 0.06)' : '1px solid rgba(15, 118, 110, 0.2)',
        rippleColorInfo: dark ? 'rgba(45, 212, 191, 0.22)' : 'rgba(15, 118, 110, 0.22)',
        textColorInfo: dark ? '#F4F4F5' : '#FFFFFF',
        textColorHoverInfo: '#FFFFFF',
        textColorPressedInfo: dark ? '#F4F4F5' : '#FFFFFF',
        textColorFocusInfo: '#FFFFFF',
        textColorDisabledInfo: dark ? '#F4F4F5' : '#FFFFFF',
        textColorTextInfo: accent,
        textColorTextHoverInfo: accentHover,
        textColorTextPressedInfo: accentPressed,
        textColorTextFocusInfo: accentHover,
        textColorGhostInfo: accent,
        textColorGhostHoverInfo: accentHover,
        textColorGhostPressedInfo: accentPressed,
        textColorGhostFocusInfo: accentHover,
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
        heightTiny: '28px',
        heightSmall: '34px',
        heightMedium: '38px',
        heightLarge: '44px',
        paddingTiny: '0 12px',
        paddingSmall: '0 14px',
        paddingMedium: '0 15px',
        paddingLarge: '0 16px',
        fontSizeTiny: '12.5px',
        fontSizeSmall: '13.5px',
        fontSizeMedium: '14px',
        fontSizeLarge: '14.5px',
        color: surface,
        colorFocus: surface,
        border: `1px solid ${border}`,
        borderHover: `1px solid ${dark ? 'rgba(45, 212, 191, 0.55)' : 'rgba(15, 118, 110, 0.56)'}`,
        borderFocus: `1px solid ${accent}`,
        boxShadowFocus: `0 0 0 2px ${dark ? 'rgba(45, 212, 191, 0.24)' : 'rgba(15, 118, 110, 0.18)'}`,
        colorFocusError: fieldWarnBg,
        borderError: `1.5px solid ${fieldWarnColor}`,
        borderHoverError: `1.5px solid ${fieldWarnColor}`,
        borderFocusError: `1.5px solid ${fieldWarnColor}`,
        boxShadowFocusError: `0 0 0 3px ${fieldWarnRing}`,
        caretColorError: fieldWarnColor,
      },
      Select: {
        peers: {
          InternalSelection: {
            borderRadius: radiusSm,
            heightTiny: '28px',
            heightSmall: '34px',
            heightMedium: '38px',
            heightLarge: '44px',
            paddingSingle: '0 30px 0 14px',
            paddingMultiple: '3px 30px 0 12px',
            fontSizeTiny: '12.5px',
            fontSizeSmall: '13.5px',
            fontSizeMedium: '14px',
            fontSizeLarge: '14.5px',
            color: surface,
            border: `1px solid ${border}`,
            borderHover: `1px solid ${dark ? 'rgba(45, 212, 191, 0.55)' : 'rgba(15, 118, 110, 0.56)'}`,
            borderActive: `1px solid ${accent}`,
            borderFocus: `1px solid ${accent}`,
            boxShadowActive: `0 0 0 2px ${dark ? 'rgba(45, 212, 191, 0.24)' : 'rgba(15, 118, 110, 0.18)'}`,
            boxShadowFocus: `0 0 0 2px ${dark ? 'rgba(45, 212, 191, 0.24)' : 'rgba(15, 118, 110, 0.18)'}`,
            colorActiveError: fieldWarnBg,
            borderError: `1.5px solid ${fieldWarnColor}`,
            borderHoverError: `1.5px solid ${fieldWarnColor}`,
            borderActiveError: `1.5px solid ${fieldWarnColor}`,
            borderFocusError: `1.5px solid ${fieldWarnColor}`,
            boxShadowActiveError: `0 0 0 3px ${fieldWarnRing}`,
            boxShadowFocusError: `0 0 0 3px ${fieldWarnRing}`,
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
        padding: '7px 14px',
        color: surface,
        textColor: textPrimary,
      },
      Alert: {
        borderRadius: radiusSm,
      },
      Tag: {
        borderRadius: radiusXs,
        heightTiny: '22px',
        heightSmall: '26px',
        heightMedium: '30px',
        heightLarge: '34px',
        padding: '0 11px',
        fontSizeTiny: '11.5px',
        fontSizeSmall: '12.5px',
        fontSizeMedium: '13.5px',
        fontSizeLarge: '14px',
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
      Pagination: {
        itemSizeSmall: '30px',
        itemSizeMedium: '32px',
        itemFontSizeSmall: '12.5px',
        itemFontSizeMedium: '13px',
        itemBorderRadius: radiusXs,
        itemBorder: `1px solid ${border}`,
        itemBorderHover: `1px solid ${dark ? 'rgba(45, 212, 191, 0.55)' : 'rgba(15, 118, 110, 0.56)'}`,
        itemBorderActive: `1px solid ${accent}`,
        itemBorderDisabled: `1px solid ${border}`,
        itemColor: surface,
        itemColorHover: surface,
        itemColorActive: dark ? 'rgba(45, 212, 191, 0.15)' : 'rgba(15, 118, 110, 0.10)',
        itemColorActiveHover: dark ? 'rgba(45, 212, 191, 0.22)' : 'rgba(15, 118, 110, 0.15)',
        itemColorDisabled: subtle,
        itemTextColor: textSecondary,
        itemTextColorHover: textPrimary,
        itemTextColorActive: accent,
        itemTextColorDisabled: textMuted,
        buttonColor: surface,
        buttonColorHover: surface,
        buttonColorPressed: subtle,
        buttonBorder: `1px solid ${border}`,
        buttonBorderHover: `1px solid ${dark ? 'rgba(45, 212, 191, 0.55)' : 'rgba(15, 118, 110, 0.56)'}`,
        buttonBorderPressed: `1px solid ${accentPressed}`,
        buttonIconColor: textSecondary,
        buttonIconColorHover: accent,
        buttonIconColorPressed: accentPressed,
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
