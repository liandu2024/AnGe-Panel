import { ss } from '@/utils/storage'
import { PanelPanelConfigStyleEnum, PanelStateNetworkModeEnum } from '@/enums'
import defaultBackground from '@/assets/defaultBackground.webp'
import { DEFAULT_CONTROL_BG_OPACITY, clampControlBgOpacity } from '@/utils/surfaceAppearance'

const LOCAL_NAME = 'panelStorage'
export const DEFAULT_LOGO_TEXT = 'AnGe-Panel'
export const DEFAULT_BG_MASK_LIGHT = 0.1
export const DEFAULT_BG_MASK_DARK = 0.6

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
    clockShowSecond: false,
    searchBoxShow: true,
    searchBoxSearchIcon: true,
    marginBottom: 30,
    marginTop: 30,
    marginUnit: 'px',
    spacingVersion: 2,
    maxWidth: 1200,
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
    searchToBelowGapPx: 30,
    tabsToFirstGroupGapPx: 30,
    groupToGroupGapPx: 40,
    webpageListGapPx: 10,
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
  merged.globalRadiusPx = Number.isFinite(rawRadius) ? Math.max(0, Math.min(24, Math.round(rawRadius))) : 16
  if (typeof merged.cleanCanvasMode !== 'boolean')
    merged.cleanCanvasMode = false
  merged.backgroundImageSrc = resolveBackgroundImageSrc(merged.backgroundImageSrc)
  const rawBlur = Number(merged.backgroundBlur)
  merged.backgroundBlur = Number.isFinite(rawBlur) ? Math.max(0, Math.min(40, Math.round(rawBlur))) : 20
  merged.backgroundMaskLight = clampWallpaperMask(config?.backgroundMaskLight, DEFAULT_BG_MASK_LIGHT)
  merged.backgroundMaskDark = clampWallpaperMask(config?.backgroundMaskDark, DEFAULT_BG_MASK_DARK)
  merged.controlBgOpacity = clampControlBgOpacity(config?.controlBgOpacity, DEFAULT_CONTROL_BG_OPACITY)
  // 旧配置（未标记 marginUnit: 'px'）原为 % 单位，平滑迁移至默认 30px
  if (config?.marginUnit !== 'px') {
    merged.marginTop = 30
    merged.marginBottom = 30
    merged.marginUnit = 'px'
  }
  else {
    merged.marginTop = clampSpacing(merged.marginTop, 30, 0, 160)
    merged.marginBottom = clampSpacing(merged.marginBottom, 30, 0, 160)
  }

  // 合并布局后的新边距体系（spacingVersion = 2）：取消冗余上下内边距叠加，并将历史旧默认值平滑升级为 30px
  const isLegacySpacing = !config || Number(config.spacingVersion ?? 0) < 2
  merged.paddingTop = 0
  merged.paddingBottom = 0
  merged.marginX = (isLegacySpacing && (config?.marginX === undefined || config?.marginX === 8))
    ? 50
    : clampSpacing(merged.marginX, 50, 0, 100)
  merged.searchToBelowGapPx = (isLegacySpacing && (config?.searchToBelowGapPx === undefined || config?.searchToBelowGapPx === 24))
    ? 30
    : clampSpacing(merged.searchToBelowGapPx, 30, 0, 120)
  merged.tabsToFirstGroupGapPx = (isLegacySpacing && (config?.tabsToFirstGroupGapPx === undefined || config?.tabsToFirstGroupGapPx === 32))
    ? 30
    : clampSpacing(merged.tabsToFirstGroupGapPx, 30, 0, 120)
  merged.groupToGroupGapPx = (isLegacySpacing && (config?.groupToGroupGapPx === undefined || config?.groupToGroupGapPx === 32))
    ? 40
    : clampSpacing(merged.groupToGroupGapPx, 40, 0, 120)
  merged.webpageListGapPx = (isLegacySpacing && (config?.webpageListGapPx === undefined || config?.webpageListGapPx === 8))
    ? 10
    : clampSpacing(merged.webpageListGapPx, 10, 0, 28)
  merged.spacingVersion = 2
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
