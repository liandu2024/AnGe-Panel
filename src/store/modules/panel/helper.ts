import { ss } from '@/utils/storage'
import { PanelPanelConfigStyleEnum, PanelStateNetworkModeEnum } from '@/enums'
import defaultBackground from '@/assets/defaultBackground.webp'
import { sanitizeLinkSlotNames } from '@/utils/linkSlots'
import { DEFAULT_CONTROL_BG_OPACITY, clampControlBgOpacity } from '@/utils/surfaceAppearance'

const LOCAL_NAME = 'panelStorage'
export const DEFAULT_LOGO_TEXT = 'AnGe-Panel'
export const DEFAULT_BG_MASK_LIGHT = 0.1
export const DEFAULT_BG_MASK_DARK = 0.6
export const DEFAULT_HERO_TITLE_SIZE_PX = 28
export const DEFAULT_HERO_TIME_SIZE_PX = 28
export const DEFAULT_HERO_DATE_SIZE_PX = 15
export const HERO_TITLE_SIZE_MIN_PX = 12
export const HERO_TITLE_SIZE_MAX_PX = 72
export const HERO_TIME_SIZE_MIN_PX = 12
export const HERO_TIME_SIZE_MAX_PX = 72
export const HERO_DATE_SIZE_MIN_PX = 10
export const HERO_DATE_SIZE_MAX_PX = 48

const SAFE_CSS_COLOR_RE = /^(?:#(?:[0-9a-f]{3}|[0-9a-f]{4}|[0-9a-f]{6}|[0-9a-f]{8})|rgba?\(\s*\d{1,3}(?:\.\d+)?\s*(?:,\s*\d{1,3}(?:\.\d+)?\s*){2}(?:,\s*(?:0|1|0?\.\d+)\s*)?\)|hsla?\(\s*\d{1,3}(?:\.\d+)?(?:deg)?\s*(?:,\s*\d{1,3}(?:\.\d+)?%\s*){2}(?:,\s*(?:0|1|0?\.\d+)\s*)?\))$/i

export function sanitizeHeroCssColor(raw?: unknown): string {
  if (typeof raw !== 'string')
    return ''
  const trimmed = raw.trim()
  if (!trimmed)
    return ''
  return SAFE_CSS_COLOR_RE.test(trimmed) ? trimmed : ''
}

export function clampWallpaperMask(raw: unknown, fallback: number): number {
  const n = Number(raw)
  if (!Number.isFinite(n))
    return fallback
  return Math.max(0, Math.min(0.9, Math.round(n * 100) / 100))
}

export function resolveThemeWallpaperMask(
  config: Pick<Panel.panelConfig, 'backgroundMaskLight' | 'backgroundMaskDark'> | null | undefined,
  isDark: boolean,
): number {
  if (isDark)
    return clampWallpaperMask(config?.backgroundMaskDark, DEFAULT_BG_MASK_DARK)
  return clampWallpaperMask(config?.backgroundMaskLight, DEFAULT_BG_MASK_LIGHT)
}

// Default footer is empty (no branding) unless user sets it.
const defaultFooterHtml = ''

export function resolveBackgroundImageSrc(raw?: string | null): string {
  const trimmed = (raw || '').trim()
  if (!trimmed || trimmed.startsWith('/assets/defaultBackground'))
    return defaultBackground
  return trimmed
}

export function defaultStatePanelConfig(): Panel.panelConfig {
  return {
    backgroundImageSrc: defaultBackground,
    backgroundBlur: 20,
    backgroundMaskNumber: DEFAULT_BG_MASK_LIGHT,
    backgroundMaskLight: DEFAULT_BG_MASK_LIGHT,
    backgroundMaskDark: DEFAULT_BG_MASK_DARK,
    cleanCanvasMode: false,
    globalRadiusEnabled: true,
    globalRadiusPx: 16,
    controlBgOpacity: DEFAULT_CONTROL_BG_OPACITY,
    iconStyle: PanelPanelConfigStyleEnum.icon,
    iconTextColor: '#ffffff',
    iconTextInfoHideDescription: false,
    iconTextIconHideTitle: false,
    logoText: DEFAULT_LOGO_TEXT,
    logoImageSrc: '',
    topHeaderShow: true,
    topClockShow: true,
    topHeaderTitleSizePx: DEFAULT_HERO_TITLE_SIZE_PX,
    topHeaderTitleColor: '',
    topHeaderTitleBold: true,
    topHeaderSepColor: '',
    topHeaderSepBold: false,
    topClockTimeSizePx: DEFAULT_HERO_TIME_SIZE_PX,
    topClockTimeColor: '',
    topClockTimeBold: true,
    topClockDateSizePx: DEFAULT_HERO_DATE_SIZE_PX,
    topClockDateColor: '',
    topClockDateBold: false,
    clockShowSecond: false,
    searchBoxShow: true,
    searchBoxSearchIcon: true,
    marginBottom: 35,
    marginTop: 35,
    marginUnit: 'px',
    spacingVersion: 4,
    maxWidth: 1300,
    maxWidthUnit: 'px',
    marginX: 50,
    paddingTop: 0,
    paddingBottom: 0,
    footerHtml: defaultFooterHtml,
    netModeChangeButtonShow: true,
    floatingToolsPosition: 'right-top',
    leftCatalogShow: true,
    rightScrollBarShow: true,

    // Spacing (px)
    searchToBelowGapPx: 35,
    tabsToFirstGroupGapPx: 35,
    groupToGroupGapPx: 35,
    webpageListGapPx: 10,
    iconRowGapPx: 15,
    iconColGapPx: 5,
    linkSlotNames: {},
  }
}

function clampSpacing(raw: unknown, fallback: number, min: number, max: number): number {
  const n = Number(raw)
  return Number.isFinite(n) ? Math.max(min, Math.min(max, Math.round(n))) : fallback
}

export function normalizePanelConfig(config?: Partial<Panel.panelConfig> | null): Panel.panelConfig {
  const defaults = defaultStatePanelConfig()
  const merged: Panel.panelConfig = { ...defaults, ...(config || {}) }
  if (!merged.logoText)
    merged.logoText = DEFAULT_LOGO_TEXT
  if (typeof merged.globalRadiusEnabled !== 'boolean')
    merged.globalRadiusEnabled = true
  const rawRadius = Number(merged.globalRadiusPx)
  merged.globalRadiusPx = Number.isFinite(rawRadius) ? Math.max(0, Math.min(30, Math.round(rawRadius))) : 16
  if (typeof merged.cleanCanvasMode !== 'boolean')
    merged.cleanCanvasMode = false
  if (typeof merged.topHeaderShow !== 'boolean')
    merged.topHeaderShow = true
  if (typeof config?.topClockShow !== 'boolean')
    merged.topClockShow = merged.topHeaderShow
  merged.topHeaderTitleSizePx = clampSpacing(config?.topHeaderTitleSizePx, DEFAULT_HERO_TITLE_SIZE_PX, HERO_TITLE_SIZE_MIN_PX, HERO_TITLE_SIZE_MAX_PX)
  merged.topHeaderTitleColor = sanitizeHeroCssColor(config?.topHeaderTitleColor)
  merged.topHeaderTitleBold = typeof config?.topHeaderTitleBold === 'boolean' ? config.topHeaderTitleBold : true
  merged.topHeaderSepColor = sanitizeHeroCssColor(config?.topHeaderSepColor)
  merged.topHeaderSepBold = typeof config?.topHeaderSepBold === 'boolean' ? config.topHeaderSepBold : false
  merged.topClockTimeSizePx = clampSpacing(config?.topClockTimeSizePx, DEFAULT_HERO_TIME_SIZE_PX, HERO_TIME_SIZE_MIN_PX, HERO_TIME_SIZE_MAX_PX)
  merged.topClockTimeColor = sanitizeHeroCssColor(config?.topClockTimeColor)
  merged.topClockTimeBold = typeof config?.topClockTimeBold === 'boolean' ? config.topClockTimeBold : true
  merged.topClockDateSizePx = clampSpacing(config?.topClockDateSizePx, DEFAULT_HERO_DATE_SIZE_PX, HERO_DATE_SIZE_MIN_PX, HERO_DATE_SIZE_MAX_PX)
  merged.topClockDateColor = sanitizeHeroCssColor(config?.topClockDateColor)
  merged.topClockDateBold = typeof config?.topClockDateBold === 'boolean' ? config.topClockDateBold : false
  merged.clockShowSecond = false
  merged.iconStyle = PanelPanelConfigStyleEnum.icon
  merged.iconTextColor = '#ffffff'
  merged.iconTextIconHideTitle = false
  merged.iconTextInfoHideDescription = false
  merged.backgroundImageSrc = resolveBackgroundImageSrc(merged.backgroundImageSrc)
  const rawBlur = Number(merged.backgroundBlur)
  merged.backgroundBlur = Number.isFinite(rawBlur) ? Math.max(0, Math.min(40, Math.round(rawBlur))) : 20
  merged.backgroundMaskLight = clampWallpaperMask(config?.backgroundMaskLight, DEFAULT_BG_MASK_LIGHT)
  merged.backgroundMaskDark = clampWallpaperMask(config?.backgroundMaskDark, DEFAULT_BG_MASK_DARK)
  merged.controlBgOpacity = clampControlBgOpacity(config?.controlBgOpacity, DEFAULT_CONTROL_BG_OPACITY)
  const prevSpacingVersion = Number(config?.spacingVersion ?? 0)
  const isLegacyV1 = !config || prevSpacingVersion < 2
  const isLegacyV2 = !config || prevSpacingVersion < 3
  const isLegacyV3 = !config || prevSpacingVersion < 4

  if (isLegacyV3 && (config?.maxWidth === undefined || (config?.maxWidth === 1200 && (config?.maxWidthUnit || 'px') === 'px'))) {
    merged.maxWidth = 1300
    merged.maxWidthUnit = 'px'
  }

  // 旧配置（未标记 marginUnit: 'px'）原为 % 单位，平滑迁移至默认 35px
  if (config?.marginUnit !== 'px') {
    merged.marginTop = 35
    merged.marginBottom = 35
    merged.marginUnit = 'px'
  }
  else {
    merged.marginTop = (
      (isLegacyV2 && (config?.marginTop === undefined || config?.marginTop === 30))
      || (isLegacyV3 && (config?.marginTop === undefined || config?.marginTop === 40))
    )
      ? 35
      : clampSpacing(merged.marginTop, 35, 0, 100)
    merged.marginBottom = (
      (isLegacyV2 && (config?.marginBottom === undefined || config?.marginBottom === 30))
      || (isLegacyV3 && (config?.marginBottom === undefined || config?.marginBottom === 40))
    )
      ? 35
      : clampSpacing(merged.marginBottom, 35, 0, 100)
  }

  // 新版默认边距体系（spacingVersion = 4）：最大宽度 1300px，纵向间距 35px，图标列间距 5px，保留用户自定义值
  merged.paddingTop = 0
  merged.paddingBottom = 0
  merged.marginX = (isLegacyV1 && (config?.marginX === undefined || config?.marginX === 8))
    ? 50
    : clampSpacing(merged.marginX, 50, 0, 100)
  merged.searchToBelowGapPx = (
    (isLegacyV1 && (config?.searchToBelowGapPx === undefined || config?.searchToBelowGapPx === 24))
    || (isLegacyV2 && (config?.searchToBelowGapPx === undefined || config?.searchToBelowGapPx === 30))
    || (isLegacyV3 && (config?.searchToBelowGapPx === undefined || config?.searchToBelowGapPx === 40))
  )
    ? 35
    : clampSpacing(merged.searchToBelowGapPx, 35, 0, 100)
  merged.tabsToFirstGroupGapPx = (
    (isLegacyV1 && (config?.tabsToFirstGroupGapPx === undefined || config?.tabsToFirstGroupGapPx === 32))
    || (isLegacyV2 && (config?.tabsToFirstGroupGapPx === undefined || config?.tabsToFirstGroupGapPx === 30))
    || (isLegacyV3 && (config?.tabsToFirstGroupGapPx === undefined || config?.tabsToFirstGroupGapPx === 40))
  )
    ? 35
    : clampSpacing(merged.tabsToFirstGroupGapPx, 35, 0, 100)
  merged.groupToGroupGapPx = (
    (isLegacyV1 && (config?.groupToGroupGapPx === undefined || config?.groupToGroupGapPx === 32))
    || (isLegacyV2 && (config?.groupToGroupGapPx === undefined || config?.groupToGroupGapPx === 30))
    || (isLegacyV3 && (config?.groupToGroupGapPx === undefined || config?.groupToGroupGapPx === 40))
  )
    ? 35
    : clampSpacing(merged.groupToGroupGapPx, 35, 0, 100)
  merged.webpageListGapPx = (isLegacyV1 && (config?.webpageListGapPx === undefined || config?.webpageListGapPx === 8))
    ? 10
    : clampSpacing(merged.webpageListGapPx, 10, 0, 28)
  merged.iconRowGapPx = clampSpacing(config?.iconRowGapPx, 15, 0, 100)
  merged.iconColGapPx = (isLegacyV3 && (config?.iconColGapPx === undefined || config?.iconColGapPx === 15))
    ? 5
    : clampSpacing(config?.iconColGapPx, 5, 0, 100)
  merged.spacingVersion = 4
  merged.linkSlotNames = sanitizeLinkSlotNames(config?.linkSlotNames)
  return merged
}

export function defaultState(): Panel.State {
  return {
    rightSiderCollapsed: false,
    leftSiderCollapsed: false,
    networkMode: PanelStateNetworkModeEnum.wan,
    panelConfig: defaultStatePanelConfig(),
    groupsVersion: 0,
  }
}

export function getLocalState(): Panel.State {
  const localState = ss.get(LOCAL_NAME) as Partial<Panel.State> | null
  const base = defaultState()
  if (!localState)
    return base
  return {
    ...base,
    ...localState,
    panelConfig: normalizePanelConfig(localState.panelConfig),
    groupsVersion: 0,
  }
}

export function setLocalState(state: Panel.State) {
  ss.set(LOCAL_NAME, {
    rightSiderCollapsed: state.rightSiderCollapsed,
    leftSiderCollapsed: state.leftSiderCollapsed,
    networkMode: state.networkMode,
    panelConfig: state.panelConfig,
  })
}

export function removeLocalState() {
  ss.remove(LOCAL_NAME)
}
