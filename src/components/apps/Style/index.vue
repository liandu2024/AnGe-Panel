<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import type { UploadFileInfo } from 'naive-ui'
import { NButton, NColorPicker, NGrid, NGridItem, NInput, NInputGroup, NInputNumber, NPopconfirm, NSelect, NSlider, NSpin, NSwitch, NUpload, NUploadDragger, useMessage } from 'naive-ui'
import { getList } from '@/api/system/file'
import { RoundCardModal, SvgIcon } from '@/components/common'
import { useAuthStore, usePanelState } from '@/store'
import {
  DEFAULT_CONTROL_BG_OPACITY,
  clampControlBgOpacity,
  controlBgRgba,
  opacityToTransparency,
  transparencyToOpacity,
} from '@/utils/surfaceAppearance'
import {
  DEFAULT_HERO_DATE_SIZE_PX,
  DEFAULT_HERO_TIME_SIZE_PX,
  DEFAULT_HERO_TITLE_SIZE_PX,
  HERO_DATE_SIZE_MAX_PX,
  HERO_DATE_SIZE_MIN_PX,
  HERO_TIME_SIZE_MAX_PX,
  HERO_TIME_SIZE_MIN_PX,
  HERO_TITLE_SIZE_MAX_PX,
  HERO_TITLE_SIZE_MIN_PX,
  resolveBackgroundImageSrc,
  sanitizeHeroCssColor,
} from '@/store/modules/panel/helper'
import { toSafeCssUrl } from '@/utils/cmn'
import { t } from '@/locales'

const authStore = useAuthStore()
const panelState = usePanelState()
const ms = useMessage()

const showWallpaperInput = ref(false)
const wallpaperPickerShow = ref(false)
const wallpaperPickerLoading = ref(false)
const wallpaperList = ref<File.Info[]>([])
const saving = ref(false)

const controlTransparencyPresets = computed(() => [
  { label: t('apps.baseSettings.opacityPreset0'), value: 0 },
  { label: t('apps.baseSettings.opacityPreset30'), value: 30 },
  { label: t('apps.baseSettings.opacityPreset50'), value: 50 },
  { label: t('apps.baseSettings.opacityPreset65'), value: 65 },
  { label: t('apps.baseSettings.opacityPreset100'), value: 100 },
])

const currentControlOpacity = computed(() =>
  clampControlBgOpacity(panelState.panelConfig.controlBgOpacity, DEFAULT_CONTROL_BG_OPACITY),
)

// UI 展示为“背景透明度”（越大越透明：0% 实色 -> 100% 全透），底层 controlBgOpacity 保持不透明度语义以兼容历史配置
const currentControlTransparency = computed(() => opacityToTransparency(currentControlOpacity.value))

const lightControlPreviewBg = computed(() => controlBgRgba(false, currentControlOpacity.value))
const darkControlPreviewBg = computed(() => controlBgRgba(true, currentControlOpacity.value))

function handleUpdateControlTransparency(val: number | number[] | null) {
  const num = Array.isArray(val) ? val[0] : val
  if (typeof num !== 'number' || !Number.isFinite(num))
    return
  const clamped = Math.max(0, Math.min(100, Math.round(num)))
  panelState.panelConfig.controlBgOpacity = transparencyToOpacity(clamped)
}

const currentGlobalRadiusPx = computed(() => {
  const raw = Number(panelState.panelConfig.globalRadiusPx)
  if (!Number.isFinite(raw))
    return 16
  return Math.max(0, Math.min(30, Math.round(raw)))
})

function handleUpdateGlobalRadiusPx(val: number | number[] | null) {
  const num = Array.isArray(val) ? val[0] : val
  if (typeof num !== 'number' || !Number.isFinite(num))
    return
  panelState.panelConfig.globalRadiusPx = Math.max(0, Math.min(30, Math.round(num)))
}

const currentBackgroundBlur = computed(() => {
  const raw = Number(panelState.panelConfig.backgroundBlur)
  if (!Number.isFinite(raw))
    return 20
  return Math.max(0, Math.min(40, Math.round(raw)))
})

function handleUpdateBackgroundBlur(val: number | number[] | null) {
  const num = Array.isArray(val) ? val[0] : val
  if (typeof num !== 'number' || !Number.isFinite(num))
    return
  panelState.panelConfig.backgroundBlur = Math.max(0, Math.min(40, Math.round(num)))
}

const currentMaskLightPercent = computed(() => {
  const raw = Number(panelState.panelConfig.backgroundMaskLight)
  if (!Number.isFinite(raw))
    return 10
  return Math.max(0, Math.min(90, Math.round(raw * 100)))
})

const currentMaskDarkPercent = computed(() => {
  const raw = Number(panelState.panelConfig.backgroundMaskDark)
  if (!Number.isFinite(raw))
    return 60
  return Math.max(0, Math.min(90, Math.round(raw * 100)))
})

function handleUpdateMaskPercent(key: 'backgroundMaskLight' | 'backgroundMaskDark', val: number | number[] | null) {
  const num = Array.isArray(val) ? val[0] : val
  if (typeof num !== 'number' || !Number.isFinite(num))
    return
  const clamped = Math.max(0, Math.min(90, Math.round(num)))
  panelState.panelConfig[key] = clamped / 100
}

const wallpaperEnabled = computed({
  get: () => panelState.panelConfig.cleanCanvasMode !== true,
  set: (enabled: boolean) => {
    panelState.panelConfig.cleanCanvasMode = !enabled
  },
})

const effectiveWallpaperPreviewSrc = computed(() =>
  resolveBackgroundImageSrc(panelState.panelConfig.backgroundImageSrc),
)

const effectiveWallpaperPreviewCss = computed(() =>
  toSafeCssUrl(effectiveWallpaperPreviewSrc.value),
)

let suppressNextWatch = false
const maxWidthDraft = ref(String(panelState.panelConfig.maxWidth ?? 1300))
const maxWidthError = ref('')

const wallpaperUrlError = computed(() => {
  const raw = (panelState.panelConfig.backgroundImageSrc || '').trim()
  if (!raw)
    return ''
  return toSafeCssUrl(raw) === 'none' ? t('apps.baseSettings.invalidImageUrl') : ''
})

watch(
  () => panelState.panelConfig.maxWidth,
  (val) => {
    const nextStr = String(val ?? 1300)
    if (maxWidthDraft.value !== nextStr)
      maxWidthDraft.value = nextStr
  },
)

const wallpaperCountLabel = computed(() => wallpaperList.value.length)

const radiusPresets = computed(() => [
  { label: t('apps.baseSettings.radiusPresetSquare'), value: 0 },
  { label: t('apps.baseSettings.radiusPresetSharp'), value: 8 },
  { label: t('apps.baseSettings.radiusPresetStandard'), value: 12 },
  { label: t('apps.baseSettings.radiusPresetSoft'), value: 16 },
  { label: t('apps.baseSettings.radiusPresetRound'), value: 24 },
  { label: t('apps.baseSettings.radiusPresetMax'), value: 30 },
])

const maxWidthUnitOption = [
  { label: 'px', value: 'px' },
  { label: '%', value: '%' },
]

const SPACING_MAX_PX = 100

type SpacingConfigKey =
  | 'marginTop'
  | 'marginBottom'
  | 'marginX'
  | 'groupToGroupGapPx'
  | 'searchToBelowGapPx'
  | 'tabsToFirstGroupGapPx'
  | 'iconRowGapPx'
  | 'iconColGapPx'

const spacingSliderItems = computed<Array<{ key: SpacingConfigKey; label: string; defaultVal: number }>>(() => [
  { key: 'marginTop', label: t('apps.baseSettings.topMargin'), defaultVal: 35 },
  { key: 'marginBottom', label: t('apps.baseSettings.bottomMargin'), defaultVal: 35 },
  { key: 'marginX', label: t('apps.baseSettings.leftRightMargin'), defaultVal: 50 },
  { key: 'groupToGroupGapPx', label: t('apps.baseSettings.groupGap'), defaultVal: 35 },
  { key: 'searchToBelowGapPx', label: t('apps.baseSettings.headerToTopbarGap'), defaultVal: 35 },
  { key: 'tabsToFirstGroupGapPx', label: t('apps.baseSettings.topbarToFirstGroupGap'), defaultVal: 35 },
  { key: 'iconRowGapPx', label: t('apps.baseSettings.iconRowGap'), defaultVal: 15 },
  { key: 'iconColGapPx', label: t('apps.baseSettings.iconColGap'), defaultVal: 5 },
])

function getSpacingValue(key: SpacingConfigKey, defaultVal: number): number {
  const raw = Number(panelState.panelConfig[key])
  if (!Number.isFinite(raw))
    return defaultVal
  return Math.max(0, Math.min(SPACING_MAX_PX, Math.round(raw)))
}

function handleSpacingChange(key: SpacingConfigKey, val: number | number[] | null) {
  const num = Array.isArray(val) ? val[0] : val
  if (typeof num !== 'number' || !Number.isFinite(num))
    return
  panelState.panelConfig[key] = Math.max(0, Math.min(SPACING_MAX_PX, Math.round(num)))
}

const effectiveRadiusLabel = computed(() => {
  if (panelState.panelConfig.globalRadiusEnabled === false)
    return t('apps.baseSettings.radiusSquareLabel')
  const val = Number(panelState.panelConfig.globalRadiusPx ?? 16)
  return `${val}px`
})

function handleSelectRadiusPreset(px: number) {
  panelState.panelConfig.globalRadiusEnabled = px > 0
  panelState.panelConfig.globalRadiusPx = px
}

type HeroSizeKey = 'topHeaderTitleSizePx' | 'topClockTimeSizePx' | 'topClockDateSizePx'
type HeroColorKey = 'topHeaderTitleColor' | 'topHeaderSepColor' | 'topClockTimeColor' | 'topClockDateColor'

const heroColorSwatches = [
  '#FFFFFF',
  'rgba(255, 255, 255, 0.72)',
  'rgba(255, 255, 255, 0.38)',
  '#111827',
  '#4B5563',
  'rgba(17, 24, 39, 0.26)',
  '#0F766E',
  '#2DD4BF',
  '#F59E0B',
  '#EF4444',
]

function getHeroSizeValue(key: HeroSizeKey, fallback: number, min: number, max: number): number {
  const raw = Number(panelState.panelConfig[key])
  if (!Number.isFinite(raw))
    return fallback
  return Math.max(min, Math.min(max, Math.round(raw)))
}

function handleHeroSizeChange(key: HeroSizeKey, val: number | number[] | null, min: number, max: number) {
  const num = Array.isArray(val) ? val[0] : val
  if (typeof num !== 'number' || !Number.isFinite(num))
    return
  panelState.panelConfig[key] = Math.max(min, Math.min(max, Math.round(num)))
}

function handleHeroColorChange(key: HeroColorKey, val: string | null) {
  panelState.panelConfig[key] = sanitizeHeroCssColor(val)
}

function renderHeroColorLabel(color: string | null): string {
  return color || t('apps.baseSettings.colorAuto')
}

const currentHeroTitleSize = computed(() =>
  getHeroSizeValue('topHeaderTitleSizePx', DEFAULT_HERO_TITLE_SIZE_PX, HERO_TITLE_SIZE_MIN_PX, HERO_TITLE_SIZE_MAX_PX),
)
const currentHeroTimeSize = computed(() =>
  getHeroSizeValue('topClockTimeSizePx', DEFAULT_HERO_TIME_SIZE_PX, HERO_TIME_SIZE_MIN_PX, HERO_TIME_SIZE_MAX_PX),
)
const currentHeroDateSize = computed(() =>
  getHeroSizeValue('topClockDateSizePx', DEFAULT_HERO_DATE_SIZE_PX, HERO_DATE_SIZE_MIN_PX, HERO_DATE_SIZE_MAX_PX),
)

const heroTitleBold = computed({
  get: () => panelState.panelConfig.topHeaderTitleBold !== false,
  set: (v: boolean) => { panelState.panelConfig.topHeaderTitleBold = v },
})
const heroSepBold = computed({
  get: () => panelState.panelConfig.topHeaderSepBold === true,
  set: (v: boolean) => { panelState.panelConfig.topHeaderSepBold = v },
})
const heroTimeBold = computed({
  get: () => panelState.panelConfig.topClockTimeBold !== false,
  set: (v: boolean) => { panelState.panelConfig.topClockTimeBold = v },
})
const heroDateBold = computed({
  get: () => panelState.panelConfig.topClockDateBold === true,
  set: (v: boolean) => { panelState.panelConfig.topClockDateBold = v },
})

const hasCustomHeroStyle = computed(() => {
  const cfg = panelState.panelConfig
  return currentHeroTitleSize.value !== DEFAULT_HERO_TITLE_SIZE_PX
    || Boolean(cfg.topHeaderTitleColor)
    || cfg.topHeaderTitleBold === false
    || Boolean(cfg.topHeaderSepColor)
    || cfg.topHeaderSepBold === true
    || currentHeroTimeSize.value !== DEFAULT_HERO_TIME_SIZE_PX
    || Boolean(cfg.topClockTimeColor)
    || cfg.topClockTimeBold === false
    || currentHeroDateSize.value !== DEFAULT_HERO_DATE_SIZE_PX
    || Boolean(cfg.topClockDateColor)
    || cfg.topClockDateBold === true
})

function resetHeroStyles() {
  panelState.panelConfig.topHeaderTitleSizePx = DEFAULT_HERO_TITLE_SIZE_PX
  panelState.panelConfig.topHeaderTitleColor = ''
  panelState.panelConfig.topHeaderTitleBold = true
  panelState.panelConfig.topHeaderSepColor = ''
  panelState.panelConfig.topHeaderSepBold = false
  panelState.panelConfig.topClockTimeSizePx = DEFAULT_HERO_TIME_SIZE_PX
  panelState.panelConfig.topClockTimeColor = ''
  panelState.panelConfig.topClockTimeBold = true
  panelState.panelConfig.topClockDateSizePx = DEFAULT_HERO_DATE_SIZE_PX
  panelState.panelConfig.topClockDateColor = ''
  panelState.panelConfig.topClockDateBold = false
}

function handleUpdateMaxWidth(v: string) {
  maxWidthDraft.value = v
  const trimmed = v.trim()
  if (trimmed === '') {
    maxWidthError.value = t('apps.baseSettings.maxWidthInvalid')
    return
  }
  const n = Number(trimmed)
  if (Number.isFinite(n) && n > 0) {
    maxWidthError.value = ''
    panelState.panelConfig.maxWidth = n
  }
  else {
    maxWidthError.value = t('apps.baseSettings.maxWidthInvalid')
  }
}

function handleMaxWidthBlur() {
  const n = Number(maxWidthDraft.value.trim())
  if (Number.isFinite(n) && n > 0) {
    panelState.panelConfig.maxWidth = n
    maxWidthDraft.value = String(n)
    maxWidthError.value = ''
  }
  else {
    ms.warning(t('apps.baseSettings.maxWidthInvalid'))
    const cur = panelState.panelConfig.maxWidth
    const fallback = (cur && cur > 0) ? cur : 1300
    panelState.panelConfig.maxWidth = fallback
    maxWidthDraft.value = String(fallback)
    maxWidthError.value = ''
  }
}

async function loadWallpaperList() {
  wallpaperPickerLoading.value = true
  try {
    const { code, data, msg } = await getList<Common.ListResponse<File.Info[]>>('wallpaper')
    if (code === 0)
      wallpaperList.value = data.list || []
    else if (msg)
      ms.error(msg)
  }
  catch {
    ms.error(t('common.networkError'))
  }
  finally {
    wallpaperPickerLoading.value = false
  }
}

function openWallpaperPicker() {
  wallpaperPickerShow.value = true
  if (wallpaperList.value.length === 0)
    loadWallpaperList()
}

function handlePickWallpaper(src: string) {
  panelState.panelConfig.backgroundImageSrc = src
  panelState.panelConfig.cleanCanvasMode = false
  wallpaperPickerShow.value = false
}

function handleUploadBackgroundFinish({
  file,
  event,
}: {
  file: UploadFileInfo
  event?: ProgressEvent
}) {
  try {
    const raw = (event?.target as XMLHttpRequest | null)?.response
    const res = raw ? JSON.parse(raw) : null
    if (res?.code === 0 && res.data?.imageUrl) {
      panelState.panelConfig.backgroundImageSrc = res.data.imageUrl
      panelState.panelConfig.cleanCanvasMode = false
      // 刷新壁纸库缓存，使新上传壁纸在“从已上传选择”中立即可见
      wallpaperList.value = []
      if (wallpaperPickerShow.value)
        loadWallpaperList()
      ms.success(t('common.success'))
    }
    else {
      ms.error(res?.msg || t('common.uploadFail'))
    }
  }
  catch {
    ms.error(t('common.uploadFail'))
  }
  return file
}

async function uploadCloud(showToast = true) {
  saving.value = true
  try {
    const { ok, msg } = await panelState.savePanelConfigToCloud()
    if (ok) {
      if (showToast)
        ms.success(t('apps.baseSettings.configSaved'))
    }
    else {
      ms.error(t('apps.baseSettings.configFailed', { message: msg || '' }))
    }
  }
  finally {
    saving.value = false
  }
}

function resetPanelConfig() {
  suppressNextWatch = true
  panelState.resetPanelConfig()
  uploadCloud(true)
  nextTick(() => {
    suppressNextWatch = false
  })
}

// 从「直角 0px」重新开启全局圆角开关时，自动恢复默认 16px 避免界面无响应
watch(
  () => panelState.panelConfig.globalRadiusEnabled,
  (enabled, prev) => {
    if (enabled === true && prev === false && (!panelState.panelConfig.globalRadiusPx || panelState.panelConfig.globalRadiusPx <= 0))
      panelState.panelConfig.globalRadiusPx = 16
  },
)

watch(
  () => panelState.panelConfig,
  () => {
    if (suppressNextWatch) {
      suppressNextWatch = false
      return
    }
    panelState.schedulePanelConfigSave(650)
  },
  { deep: true },
)

onBeforeUnmount(() => {
  panelState.flushPendingPanelConfigSave()
})
</script>

<template>
  <div class="sp-settings-flow">
    <!-- 1. 全局圆角与透明度 -->
    <section class="sp-section">
      <div class="sp-section-head">
        <h3 class="sp-section-title">
          {{ $t('apps.baseSettings.themeAndRadiusTitle') }}
        </h3>
        <span class="sp-section-desc">{{ $t('apps.baseSettings.themeAndRadiusDesc') }}</span>
      </div>

      <div class="sp-radius-panel !mt-0">
        <div class="sp-setting-row !border-0 !py-0">
          <div class="sp-row-meta">
            <div class="sp-row-label flex items-center gap-2">
              <span>{{ $t('apps.baseSettings.globalRadiusEnabled') }}</span>
              <span class="sp-value-chip font-mono-tabular">{{ effectiveRadiusLabel }}</span>
            </div>
            <div class="sp-row-hint">
              {{ $t('apps.baseSettings.globalRadiusHint') }}
            </div>
          </div>
          <NSwitch v-model:value="panelState.panelConfig.globalRadiusEnabled" />
        </div>

        <div class="sp-radius-controls" :class="{ 'is-disabled': panelState.panelConfig.globalRadiusEnabled === false }">
          <div class="sp-slider-row">
            <span class="sp-slider-label">{{ $t('apps.baseSettings.globalRadiusPx') }}</span>
            <NSlider
              :value="currentGlobalRadiusPx"
              :min="0"
              :max="30"
              :step="1"
              :disabled="panelState.panelConfig.globalRadiusEnabled === false"
              class="flex-1"
              @update:value="handleUpdateGlobalRadiusPx"
            />
            <NInputNumber
              :value="currentGlobalRadiusPx"
              :min="0"
              :max="30"
              :step="1"
              :precision="0"
              :show-button="false"
              :disabled="panelState.panelConfig.globalRadiusEnabled === false"
              size="tiny"
              class="sp-slider-input font-mono-tabular"
              :aria-label="$t('apps.baseSettings.globalRadiusPx')"
              @update:value="handleUpdateGlobalRadiusPx"
            >
              <template #suffix>
                <span class="sp-slider-unit">px</span>
              </template>
            </NInputNumber>
          </div>

          <div class="sp-preset-row">
            <button
              v-for="preset in radiusPresets"
              :key="preset.value"
              type="button"
              class="sp-preset-btn"
              :class="{
                'is-active':
                  (preset.value === 0 && (panelState.panelConfig.globalRadiusEnabled === false || panelState.panelConfig.globalRadiusPx === 0))
                  || (preset.value > 0 && panelState.panelConfig.globalRadiusEnabled !== false && panelState.panelConfig.globalRadiusPx === preset.value),
              }"
              @click="handleSelectRadiusPreset(preset.value)"
            >
              {{ preset.label }}
            </button>
          </div>
        </div>
      </div>

      <!-- 统一控件背景色透明度 -->
      <div class="sp-radius-panel">
        <div class="sp-setting-row !border-0 !py-0">
          <div class="sp-row-meta">
            <div class="sp-row-label flex items-center gap-2">
              <span>{{ $t('apps.baseSettings.controlBgOpacity') }}</span>
              <span class="sp-value-chip font-mono-tabular">{{ currentControlTransparency }}%</span>
            </div>
            <div class="sp-row-hint">
              {{ $t('apps.baseSettings.controlBgOpacityHint') }}
            </div>
          </div>

          <div class="sp-opacity-swatches" aria-hidden="true">
            <span class="sp-opacity-swatch-item" :title="$t('apps.baseSettings.swatchLightTitle')">
              <span class="sp-opacity-swatch sp-checkerboard">
                <span class="sp-opacity-swatch-fill" :style="{ backgroundColor: lightControlPreviewBg }" />
              </span>
              <span class="sp-opacity-swatch-tag">{{ $t('apps.baseSettings.swatchLightTag') }}</span>
            </span>
            <span class="sp-opacity-swatch-item" :title="$t('apps.baseSettings.swatchDarkTitle')">
              <span class="sp-opacity-swatch sp-checkerboard">
                <span class="sp-opacity-swatch-fill" :style="{ backgroundColor: darkControlPreviewBg }" />
              </span>
              <span class="sp-opacity-swatch-tag">{{ $t('apps.baseSettings.swatchDarkTag') }}</span>
            </span>
          </div>
        </div>

        <div class="sp-radius-controls">
          <div class="sp-slider-row">
            <span class="sp-slider-label">{{ $t('apps.baseSettings.controlBgOpacityLabel') }}</span>
            <NSlider
              :value="currentControlTransparency"
              :min="0"
              :max="100"
              :step="1"
              class="flex-1"
              @update:value="handleUpdateControlTransparency"
            />
            <NInputNumber
              :value="currentControlTransparency"
              :min="0"
              :max="100"
              :step="1"
              :precision="0"
              :show-button="false"
              size="tiny"
              class="sp-slider-input font-mono-tabular"
              :aria-label="$t('apps.baseSettings.controlBgOpacityLabel')"
              @update:value="handleUpdateControlTransparency"
            >
              <template #suffix>
                <span class="sp-slider-unit">%</span>
              </template>
            </NInputNumber>
          </div>

          <div class="sp-preset-row">
            <button
              v-for="preset in controlTransparencyPresets"
              :key="preset.value"
              type="button"
              class="sp-preset-btn"
              :class="{ 'is-active': currentControlTransparency === preset.value }"
              @click="handleUpdateControlTransparency(preset.value)"
            >
              {{ preset.label }}
            </button>
          </div>
        </div>
      </div>
    </section>

    <!-- 2. 画布与壁纸 -->
    <section class="sp-section">
      <div class="sp-section-head">
        <h3 class="sp-section-title">
          {{ $t('apps.baseSettings.canvasWallpaperTitle') }}
        </h3>
        <span class="sp-section-desc">{{ $t('apps.baseSettings.canvasWallpaperDesc') }}</span>
      </div>

      <div class="sp-setting-row">
        <div class="sp-row-meta">
          <div class="sp-row-label">
            {{ $t('apps.baseSettings.cleanCanvasMode') }}
          </div>
          <div class="sp-row-hint">
            {{ $t('apps.baseSettings.cleanCanvasHint') }}
          </div>
        </div>
        <NSwitch v-model:value="wallpaperEnabled" />
      </div>

      <div v-if="wallpaperEnabled" class="sp-wallpaper-block">
        <NUpload
          action="/api/file/uploadImg?fileType=wallpaper"
          :show-file-list="false"
          name="imgfile"
          :headers="{ token: authStore.token as string }"
          :directory-dnd="true"
          @finish="handleUploadBackgroundFinish"
        >
          <NUploadDragger class="!p-0 overflow-hidden">
            <div
              class="sp-wallpaper-preview"
              :style="{ backgroundImage: effectiveWallpaperPreviewCss }"
            >
              <span class="sp-wallpaper-overlay-text">{{ $t('apps.baseSettings.uploadOrDragText') }}</span>
            </div>
          </NUploadDragger>
        </NUpload>

        <div class="flex flex-wrap items-center justify-between gap-2 mt-2">
          <div class="flex items-center gap-2">
            <span class="text-xs" style="color: var(--sp-ink-secondary);">{{ $t('apps.baseSettings.customImageAddress') }}</span>
            <NSwitch v-model:value="showWallpaperInput" size="small" />
          </div>
          <NButton size="small" secondary @click="openWallpaperPicker">
            {{ $t('apps.baseSettings.pickUploadedWallpaper', { count: wallpaperCountLabel }) }}
          </NButton>
        </div>

        <div v-if="showWallpaperInput" class="mt-2">
          <NInput
            v-model:value="panelState.panelConfig.backgroundImageSrc"
            type="text"
            size="small"
            clearable
            :status="wallpaperUrlError ? 'error' : undefined"
            :input-props="{ 'aria-invalid': wallpaperUrlError ? 'true' : undefined }"
            @blur="() => { if (wallpaperUrlError) ms.warning(wallpaperUrlError) }"
          />
        </div>

        <div class="sp-slider-row mt-3">
          <span class="sp-slider-label">{{ $t('apps.baseSettings.vague') }}</span>
          <NSlider
            :value="currentBackgroundBlur"
            :min="0"
            :max="40"
            :step="1"
            class="flex-1"
            @update:value="handleUpdateBackgroundBlur"
          />
          <NInputNumber
            :value="currentBackgroundBlur"
            :min="0"
            :max="40"
            :step="1"
            :precision="0"
            :show-button="false"
            size="tiny"
            class="sp-slider-input font-mono-tabular"
            :aria-label="$t('apps.baseSettings.vague')"
            @update:value="handleUpdateBackgroundBlur"
          >
            <template #suffix>
              <span class="sp-slider-unit">px</span>
            </template>
          </NInputNumber>
        </div>

        <div class="sp-two-col mt-2.5">
          <div class="sp-slider-row">
            <span class="sp-slider-label">{{ $t('apps.baseSettings.maskLight') }}</span>
            <NSlider
              :value="currentMaskLightPercent"
              :min="0"
              :max="90"
              :step="1"
              class="flex-1"
              @update:value="(v: number | number[]) => handleUpdateMaskPercent('backgroundMaskLight', v)"
            />
            <NInputNumber
              :value="currentMaskLightPercent"
              :min="0"
              :max="90"
              :step="1"
              :precision="0"
              :show-button="false"
              size="tiny"
              class="sp-slider-input font-mono-tabular"
              :aria-label="$t('apps.baseSettings.maskLight')"
              @update:value="(v: number | null) => handleUpdateMaskPercent('backgroundMaskLight', v)"
            >
              <template #suffix>
                <span class="sp-slider-unit">%</span>
              </template>
            </NInputNumber>
          </div>
          <div class="sp-slider-row">
            <span class="sp-slider-label">{{ $t('apps.baseSettings.maskDark') }}</span>
            <NSlider
              :value="currentMaskDarkPercent"
              :min="0"
              :max="90"
              :step="1"
              class="flex-1"
              @update:value="(v: number | number[]) => handleUpdateMaskPercent('backgroundMaskDark', v)"
            />
            <NInputNumber
              :value="currentMaskDarkPercent"
              :min="0"
              :max="90"
              :step="1"
              :precision="0"
              :show-button="false"
              size="tiny"
              class="sp-slider-input font-mono-tabular"
              :aria-label="$t('apps.baseSettings.maskDark')"
              @update:value="(v: number | null) => handleUpdateMaskPercent('backgroundMaskDark', v)"
            >
              <template #suffix>
                <span class="sp-slider-unit">%</span>
              </template>
            </NInputNumber>
          </div>
        </div>
      </div>
    </section>

    <!-- 3. 顶栏与搜索组件 -->
    <section class="sp-section">
      <div class="sp-section-head">
        <h3 class="sp-section-title">
          {{ $t('apps.baseSettings.topbarSectionTitle') }}
        </h3>
      </div>

      <div class="sp-two-col">
        <div class="sp-compact-switch">
          <span>{{ $t('apps.baseSettings.showTopHeader') }}</span>
          <NSwitch v-model:value="panelState.panelConfig.topHeaderShow" size="small" />
        </div>
        <div class="sp-compact-switch">
          <span>{{ $t('apps.baseSettings.showTopClock') }}</span>
          <NSwitch v-model:value="panelState.panelConfig.topClockShow" size="small" />
        </div>
        <div class="sp-compact-switch">
          <span>{{ $t('apps.baseSettings.showSearchBox') }}</span>
          <NSwitch v-model:value="panelState.panelConfig.searchBoxShow" size="small" />
        </div>
        <div v-if="panelState.panelConfig.searchBoxShow" class="sp-compact-switch">
          <span>{{ $t('apps.baseSettings.searchBarSearchItem') }}</span>
          <NSwitch v-model:value="panelState.panelConfig.searchBoxSearchIcon" size="small" />
        </div>
      </div>

      <div class="mt-3">
        <div class="sp-field-label">
          {{ $t('apps.baseSettings.brandTitleLabel') }}
        </div>
        <NInput
          v-model:value="panelState.panelConfig.logoText"
          type="text"
          show-count
          :maxlength="20"
          placeholder="AnGe-Panel"
        />
      </div>

      <!-- 顶栏标题、分隔线、时间与日期字号/颜色/加粗独立定义 -->
      <div class="sp-radius-panel sp-hero-style-panel">
        <div class="sp-hero-style-head">
          <div class="sp-row-meta">
            <div class="sp-row-label">
              {{ $t('apps.baseSettings.heroStyleTitle') }}
            </div>
            <div class="sp-row-hint">
              {{ $t('apps.baseSettings.heroStyleHint') }}
            </div>
          </div>
          <NButton
            v-if="hasCustomHeroStyle"
            size="tiny"
            secondary
            @click="resetHeroStyles"
          >
            {{ $t('apps.baseSettings.heroStyleReset') }}
          </NButton>
        </div>

        <div class="sp-hero-style-list">
          <!-- 1. 标题文字 -->
          <div class="sp-hero-style-item" :class="{ 'is-disabled': panelState.panelConfig.topHeaderShow === false }">
            <div class="sp-hero-item-head">
              <span class="sp-hero-item-name">{{ $t('apps.baseSettings.heroTitleItem') }}</span>
              <div class="sp-hero-item-controls">
                <div class="sp-hero-color-group">
                  <span class="sp-hero-mini-label">{{ $t('apps.baseSettings.colorLabel') }}</span>
                  <div class="sp-hero-color-wrap" :class="{ 'is-auto': !panelState.panelConfig.topHeaderTitleColor }">
                    <NColorPicker
                      :value="panelState.panelConfig.topHeaderTitleColor || null"
                      size="small"
                      :modes="['hex', 'rgb']"
                      :show-alpha="true"
                      :actions="['clear']"
                      :swatches="heroColorSwatches"
                      :render-label="renderHeroColorLabel"
                      class="sp-hero-color-picker"
                      @update:value="(v: string | null) => handleHeroColorChange('topHeaderTitleColor', v)"
                    />
                    <span v-if="!panelState.panelConfig.topHeaderTitleColor" class="sp-hero-color-auto-hint" aria-hidden="true">
                      {{ $t('apps.baseSettings.colorAuto') }}
                    </span>
                  </div>
                  <button
                    v-if="panelState.panelConfig.topHeaderTitleColor"
                    type="button"
                    class="sp-hero-color-clear"
                    :title="$t('apps.baseSettings.colorAuto')"
                    :aria-label="$t('apps.baseSettings.colorAuto')"
                    @click="handleHeroColorChange('topHeaderTitleColor', '')"
                  >
                    <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" class="w-3 h-3" aria-hidden="true">
                      <path d="m4.5 4.5 7 7m0-7-7 7" stroke-linecap="round" />
                    </svg>
                  </button>
                </div>
                <label class="sp-hero-bold-group">
                  <span class="sp-hero-mini-label">{{ $t('apps.baseSettings.boldLabel') }}</span>
                  <NSwitch v-model:value="heroTitleBold" size="small" />
                </label>
              </div>
            </div>
            <div class="sp-slider-row">
              <span class="sp-slider-label">{{ $t('apps.baseSettings.fontSizeLabel') }}</span>
              <NSlider
                :value="currentHeroTitleSize"
                :min="HERO_TITLE_SIZE_MIN_PX"
                :max="HERO_TITLE_SIZE_MAX_PX"
                :step="1"
                class="flex-1"
                @update:value="(v: number | number[]) => handleHeroSizeChange('topHeaderTitleSizePx', v, HERO_TITLE_SIZE_MIN_PX, HERO_TITLE_SIZE_MAX_PX)"
              />
              <NInputNumber
                :value="currentHeroTitleSize"
                :min="HERO_TITLE_SIZE_MIN_PX"
                :max="HERO_TITLE_SIZE_MAX_PX"
                :step="1"
                :precision="0"
                :show-button="false"
                size="tiny"
                class="sp-slider-input font-mono-tabular"
                :aria-label="`${$t('apps.baseSettings.heroTitleItem')} ${$t('apps.baseSettings.fontSizeLabel')}`"
                @update:value="(v: number | null) => handleHeroSizeChange('topHeaderTitleSizePx', v, HERO_TITLE_SIZE_MIN_PX, HERO_TITLE_SIZE_MAX_PX)"
              >
                <template #suffix>
                  <span class="sp-slider-unit">px</span>
                </template>
              </NInputNumber>
            </div>
          </div>

          <!-- 2. 中间分隔 | -->
          <div
            class="sp-hero-style-item"
            :class="{ 'is-disabled': panelState.panelConfig.topHeaderShow === false || panelState.panelConfig.topClockShow === false }"
          >
            <div class="sp-hero-item-head">
              <span class="sp-hero-item-name">{{ $t('apps.baseSettings.heroSepItem') }}</span>
              <div class="sp-hero-item-controls">
                <div class="sp-hero-color-group">
                  <span class="sp-hero-mini-label">{{ $t('apps.baseSettings.colorLabel') }}</span>
                  <div class="sp-hero-color-wrap" :class="{ 'is-auto': !panelState.panelConfig.topHeaderSepColor }">
                    <NColorPicker
                      :value="panelState.panelConfig.topHeaderSepColor || null"
                      size="small"
                      :modes="['hex', 'rgb']"
                      :show-alpha="true"
                      :actions="['clear']"
                      :swatches="heroColorSwatches"
                      :render-label="renderHeroColorLabel"
                      class="sp-hero-color-picker"
                      @update:value="(v: string | null) => handleHeroColorChange('topHeaderSepColor', v)"
                    />
                    <span v-if="!panelState.panelConfig.topHeaderSepColor" class="sp-hero-color-auto-hint" aria-hidden="true">
                      {{ $t('apps.baseSettings.colorAuto') }}
                    </span>
                  </div>
                  <button
                    v-if="panelState.panelConfig.topHeaderSepColor"
                    type="button"
                    class="sp-hero-color-clear"
                    :title="$t('apps.baseSettings.colorAuto')"
                    :aria-label="$t('apps.baseSettings.colorAuto')"
                    @click="handleHeroColorChange('topHeaderSepColor', '')"
                  >
                    <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" class="w-3 h-3" aria-hidden="true">
                      <path d="m4.5 4.5 7 7m0-7-7 7" stroke-linecap="round" />
                    </svg>
                  </button>
                </div>
                <label class="sp-hero-bold-group">
                  <span class="sp-hero-mini-label">{{ $t('apps.baseSettings.boldLabel') }}</span>
                  <NSwitch v-model:value="heroSepBold" size="small" />
                </label>
              </div>
            </div>
          </div>

          <!-- 3. 时间 -->
          <div class="sp-hero-style-item" :class="{ 'is-disabled': panelState.panelConfig.topClockShow === false }">
            <div class="sp-hero-item-head">
              <span class="sp-hero-item-name">{{ $t('apps.baseSettings.heroClockTimeItem') }}</span>
              <div class="sp-hero-item-controls">
                <div class="sp-hero-color-group">
                  <span class="sp-hero-mini-label">{{ $t('apps.baseSettings.colorLabel') }}</span>
                  <div class="sp-hero-color-wrap" :class="{ 'is-auto': !panelState.panelConfig.topClockTimeColor }">
                    <NColorPicker
                      :value="panelState.panelConfig.topClockTimeColor || null"
                      size="small"
                      :modes="['hex', 'rgb']"
                      :show-alpha="true"
                      :actions="['clear']"
                      :swatches="heroColorSwatches"
                      :render-label="renderHeroColorLabel"
                      class="sp-hero-color-picker"
                      @update:value="(v: string | null) => handleHeroColorChange('topClockTimeColor', v)"
                    />
                    <span v-if="!panelState.panelConfig.topClockTimeColor" class="sp-hero-color-auto-hint" aria-hidden="true">
                      {{ $t('apps.baseSettings.colorAuto') }}
                    </span>
                  </div>
                  <button
                    v-if="panelState.panelConfig.topClockTimeColor"
                    type="button"
                    class="sp-hero-color-clear"
                    :title="$t('apps.baseSettings.colorAuto')"
                    :aria-label="$t('apps.baseSettings.colorAuto')"
                    @click="handleHeroColorChange('topClockTimeColor', '')"
                  >
                    <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" class="w-3 h-3" aria-hidden="true">
                      <path d="m4.5 4.5 7 7m0-7-7 7" stroke-linecap="round" />
                    </svg>
                  </button>
                </div>
                <label class="sp-hero-bold-group">
                  <span class="sp-hero-mini-label">{{ $t('apps.baseSettings.boldLabel') }}</span>
                  <NSwitch v-model:value="heroTimeBold" size="small" />
                </label>
              </div>
            </div>
            <div class="sp-slider-row">
              <span class="sp-slider-label">{{ $t('apps.baseSettings.fontSizeLabel') }}</span>
              <NSlider
                :value="currentHeroTimeSize"
                :min="HERO_TIME_SIZE_MIN_PX"
                :max="HERO_TIME_SIZE_MAX_PX"
                :step="1"
                class="flex-1"
                @update:value="(v: number | number[]) => handleHeroSizeChange('topClockTimeSizePx', v, HERO_TIME_SIZE_MIN_PX, HERO_TIME_SIZE_MAX_PX)"
              />
              <NInputNumber
                :value="currentHeroTimeSize"
                :min="HERO_TIME_SIZE_MIN_PX"
                :max="HERO_TIME_SIZE_MAX_PX"
                :step="1"
                :precision="0"
                :show-button="false"
                size="tiny"
                class="sp-slider-input font-mono-tabular"
                :aria-label="`${$t('apps.baseSettings.heroClockTimeItem')} ${$t('apps.baseSettings.fontSizeLabel')}`"
                @update:value="(v: number | null) => handleHeroSizeChange('topClockTimeSizePx', v, HERO_TIME_SIZE_MIN_PX, HERO_TIME_SIZE_MAX_PX)"
              >
                <template #suffix>
                  <span class="sp-slider-unit">px</span>
                </template>
              </NInputNumber>
            </div>
          </div>

          <!-- 4. 日期 -->
          <div class="sp-hero-style-item" :class="{ 'is-disabled': panelState.panelConfig.topClockShow === false }">
            <div class="sp-hero-item-head">
              <span class="sp-hero-item-name">{{ $t('apps.baseSettings.heroClockDateItem') }}</span>
              <div class="sp-hero-item-controls">
                <div class="sp-hero-color-group">
                  <span class="sp-hero-mini-label">{{ $t('apps.baseSettings.colorLabel') }}</span>
                  <div class="sp-hero-color-wrap" :class="{ 'is-auto': !panelState.panelConfig.topClockDateColor }">
                    <NColorPicker
                      :value="panelState.panelConfig.topClockDateColor || null"
                      size="small"
                      :modes="['hex', 'rgb']"
                      :show-alpha="true"
                      :actions="['clear']"
                      :swatches="heroColorSwatches"
                      :render-label="renderHeroColorLabel"
                      class="sp-hero-color-picker"
                      @update:value="(v: string | null) => handleHeroColorChange('topClockDateColor', v)"
                    />
                    <span v-if="!panelState.panelConfig.topClockDateColor" class="sp-hero-color-auto-hint" aria-hidden="true">
                      {{ $t('apps.baseSettings.colorAuto') }}
                    </span>
                  </div>
                  <button
                    v-if="panelState.panelConfig.topClockDateColor"
                    type="button"
                    class="sp-hero-color-clear"
                    :title="$t('apps.baseSettings.colorAuto')"
                    :aria-label="$t('apps.baseSettings.colorAuto')"
                    @click="handleHeroColorChange('topClockDateColor', '')"
                  >
                    <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" class="w-3 h-3" aria-hidden="true">
                      <path d="m4.5 4.5 7 7m0-7-7 7" stroke-linecap="round" />
                    </svg>
                  </button>
                </div>
                <label class="sp-hero-bold-group">
                  <span class="sp-hero-mini-label">{{ $t('apps.baseSettings.boldLabel') }}</span>
                  <NSwitch v-model:value="heroDateBold" size="small" />
                </label>
              </div>
            </div>
            <div class="sp-slider-row">
              <span class="sp-slider-label">{{ $t('apps.baseSettings.fontSizeLabel') }}</span>
              <NSlider
                :value="currentHeroDateSize"
                :min="HERO_DATE_SIZE_MIN_PX"
                :max="HERO_DATE_SIZE_MAX_PX"
                :step="1"
                class="flex-1"
                @update:value="(v: number | number[]) => handleHeroSizeChange('topClockDateSizePx', v, HERO_DATE_SIZE_MIN_PX, HERO_DATE_SIZE_MAX_PX)"
              />
              <NInputNumber
                :value="currentHeroDateSize"
                :min="HERO_DATE_SIZE_MIN_PX"
                :max="HERO_DATE_SIZE_MAX_PX"
                :step="1"
                :precision="0"
                :show-button="false"
                size="tiny"
                class="sp-slider-input font-mono-tabular"
                :aria-label="`${$t('apps.baseSettings.heroClockDateItem')} ${$t('apps.baseSettings.fontSizeLabel')}`"
                @update:value="(v: number | null) => handleHeroSizeChange('topClockDateSizePx', v, HERO_DATE_SIZE_MIN_PX, HERO_DATE_SIZE_MAX_PX)"
              >
                <template #suffix>
                  <span class="sp-slider-unit">px</span>
                </template>
              </NInputNumber>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- 4. 版面与间距 -->
    <section class="sp-section">
      <div class="sp-section-head">
        <h3 class="sp-section-title">
          {{ $t('apps.baseSettings.contentArea') }}
        </h3>
      </div>

      <div class="sp-two-col">
        <div class="sp-compact-switch">
          <span>{{ $t('apps.baseSettings.leftCatalogShow') }}</span>
          <NSwitch v-model:value="panelState.panelConfig.leftCatalogShow" size="small" />
        </div>
        <div class="sp-compact-switch">
          <span>{{ $t('apps.baseSettings.rightScrollBarShow') }}</span>
          <NSwitch v-model:value="panelState.panelConfig.rightScrollBarShow" size="small" />
        </div>
      </div>

      <div class="mt-3 flex items-center justify-between gap-3">
        <span class="sp-field-label !mb-0">{{ $t('apps.baseSettings.maxWidth') }}</span>
        <NInputGroup style="width: 184px;">
          <NInput
            :value="maxWidthDraft"
            size="small"
            placeholder="1300"
            :status="maxWidthError ? 'error' : undefined"
            :input-props="{ 'inputmode': 'decimal', 'aria-invalid': maxWidthError ? 'true' : undefined }"
            @update:value="handleUpdateMaxWidth"
            @blur="handleMaxWidthBlur"
          />
          <NSelect
            v-model:value="panelState.panelConfig.maxWidthUnit"
            :style="{ width: '74px' }"
            :options="maxWidthUnitOption"
            size="small"
          />
        </NInputGroup>
      </div>

      <div class="sp-sliders-grid mt-3">
        <div v-for="item in spacingSliderItems" :key="item.key" class="sp-slider-row">
          <span class="sp-slider-label">{{ item.label }}</span>
          <NSlider
            :value="getSpacingValue(item.key, item.defaultVal)"
            :min="0"
            :max="SPACING_MAX_PX"
            :step="1"
            class="flex-1"
            @update:value="(v: number | number[]) => handleSpacingChange(item.key, v)"
          />
          <NInputNumber
            :value="getSpacingValue(item.key, item.defaultVal)"
            :min="0"
            :max="SPACING_MAX_PX"
            :step="1"
            :precision="0"
            :show-button="false"
            size="tiny"
            class="sp-slider-input font-mono-tabular"
            :aria-label="item.label"
            @update:value="(v: number | null) => handleSpacingChange(item.key, v)"
          >
            <template #suffix>
              <span class="sp-slider-unit">px</span>
            </template>
          </NInputNumber>
        </div>
      </div>
    </section>

    <!-- 6. 自定义页脚 -->
    <section class="sp-section">
      <div class="sp-section-head">
        <h3 class="sp-section-title">
          {{ $t('apps.baseSettings.customFooter') }}
        </h3>
        <span class="sp-section-desc">{{ $t('apps.baseSettings.customFooterDesc') }}</span>
      </div>
      <NInput
        v-model:value="panelState.panelConfig.footerHtml"
        type="textarea"
        :rows="2"
        clearable
        :placeholder="$t('apps.baseSettings.customFooterPlaceholder')"
      />
    </section>

    <!-- 底部操作 -->
    <div class="sp-settings-footer">
      <NPopconfirm @positive-click="resetPanelConfig">
        <template #trigger>
          <NButton size="small" secondary type="error">
            {{ $t('common.reset') }}
          </NButton>
        </template>
        {{ $t('apps.baseSettings.resetWarnText') }}
      </NPopconfirm>

      <NButton size="small" type="primary" :loading="saving" @click="uploadCloud(true)">
        <template #icon>
          <SvgIcon icon="lucide:save" />
        </template>
        {{ $t('common.save') }}
      </NButton>
    </div>

    <!-- 已上传壁纸选择弹窗 -->
    <RoundCardModal v-model:show="wallpaperPickerShow" style="max-width: 960px; width: 94vw;" size="small" :title="$t('apps.baseSettings.pickWallpaperModalTitle')">
      <div class="sp-wall-picker-body">
        <div class="sp-wall-picker-toolbar">
          <span class="text-xs" style="color: var(--sp-ink-muted);">{{ $t('apps.baseSettings.pickWallpaperHint') }}</span>
          <NButton size="small" secondary :loading="wallpaperPickerLoading" @click="loadWallpaperList">
            {{ $t('common.refresh') }}
          </NButton>
        </div>

        <div v-if="wallpaperPickerLoading" class="flex justify-center py-8">
          <NSpin size="small" />
        </div>
        <div v-else-if="wallpaperList.length === 0" class="py-8 text-center text-sm" style="color: var(--sp-ink-muted);">
          {{ $t('apps.baseSettings.noUploadedWallpaper') }}
        </div>

        <div v-else class="sp-wall-picker-scroll show-native-scrollbar">
          <NGrid cols="2 500:3 800:4" :x-gap="12" :y-gap="12">
            <NGridItem v-for="it in wallpaperList" :key="it.id ?? it.src">
              <button type="button" class="sp-wall-card" @click="handlePickWallpaper(it.src)">
                <div class="sp-wall-thumb" :style="{ backgroundImage: toSafeCssUrl(it.src) }" />
                <div class="sp-wall-name">
                  {{ it.fileName }}
                </div>
              </button>
            </NGridItem>
          </NGrid>
        </div>
      </div>
    </RoundCardModal>
  </div>
</template>

<style scoped>
.sp-settings-flow {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.sp-section {
  padding: 16px 0;
  border-bottom: 1px solid var(--sp-border);
}

.sp-section:first-child {
  padding-top: 0;
}

.sp-section-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
  flex-wrap: wrap;
}

.sp-section-title {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
  line-height: 1.4;
  color: var(--sp-ink);
}

.sp-section-desc {
  font-size: 12px;
  line-height: 1.45;
  color: var(--sp-ink-muted);
}

.sp-setting-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 8px 0;
  flex-wrap: wrap;
}

.sp-row-meta {
  flex: 1;
  min-width: 180px;
}

.sp-row-label {
  font-size: 13px;
  font-weight: 500;
  line-height: 1.45;
  color: var(--sp-ink);
}

.sp-row-hint {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--sp-ink-muted);
}

.sp-value-chip {
  font-size: 11.5px;
  padding: 2px 10px;
  border-radius: var(--sp-ui-radius-pill);
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
  font-weight: 600;
}

.sp-radius-panel {
  margin-top: 12px;
  padding: 12px 16px;
  border-radius: var(--sp-ui-radius);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
}

.sp-radius-controls {
  margin-top: 12px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  transition: opacity var(--sp-dur-fast) var(--sp-ease);
}

.sp-radius-controls.is-disabled {
  opacity: 0.5;
}

.sp-preset-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.sp-preset-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 30px;
  border: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
  color: var(--sp-ink-secondary);
  font-size: 12.5px;
  padding: 0 14px;
  border-radius: var(--sp-ui-radius-xs);
  cursor: pointer;
  transition: border-color var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease);
}

.sp-preset-btn:hover {
  border-color: var(--sp-hover-border);
  color: var(--sp-ink);
}

.sp-preset-btn.is-active {
  border-color: var(--sp-accent);
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
  font-weight: 600;
}

.sp-opacity-swatches {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.sp-opacity-swatch-item {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 8px 4px 4px;
  border-radius: var(--sp-ui-radius-xs);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
}

.sp-opacity-swatch {
  position: relative;
  width: 18px;
  height: 18px;
  border-radius: max(0px, calc(var(--sp-ui-radius-xs) - 5px));
  border: 1px solid var(--sp-border-strong);
  overflow: hidden;
  flex-shrink: 0;
}

.sp-opacity-swatch-fill {
  position: absolute;
  inset: 0;
}

.sp-opacity-swatch-tag {
  font-size: 11px;
  color: var(--sp-ink-secondary);
}

.sp-wallpaper-block {
  margin-top: 8px;
}

.sp-wallpaper-preview {
  height: 148px;
  width: 100%;
  background-size: cover;
  background-position: center;
  background-repeat: no-repeat;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}

.sp-wallpaper-overlay-text {
  padding: 6px 14px;
  border-radius: var(--sp-ui-radius-pill);
  background-color: rgba(11, 12, 14, 0.62);
  color: #FFFFFF;
  font-size: 12.5px;
}

.sp-two-col {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px 16px;
}

.sp-compact-switch {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 8px 12px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  font-size: 12.5px;
  line-height: 1.4;
  color: var(--sp-ink);
  transition: border-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-compact-switch:hover {
  border-color: var(--sp-hover-border);
}

.sp-field-label {
  font-size: 12.5px;
  font-weight: 500;
  line-height: 1.4;
  color: var(--sp-ink-secondary);
  margin-bottom: 6px;
}

.sp-sliders-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px 16px;
}

.sp-slider-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.sp-slider-label {
  font-size: 12px;
  color: var(--sp-ink-secondary);
  min-width: 76px;
  flex-shrink: 0;
}

.sp-slider-val {
  font-size: 11.5px;
  color: var(--sp-ink-muted);
  min-width: 38px;
  text-align: right;
  flex-shrink: 0;
}

.sp-slider-input {
  width: 68px;
  flex-shrink: 0;
}

.sp-slider-input :deep(.n-input) {
  border-radius: var(--sp-ui-radius-xs);
}

.sp-slider-input :deep(.n-input__input-el) {
  text-align: right;
  font-size: 12px;
  padding-right: 2px;
}

.sp-slider-unit {
  font-size: 11px;
  color: var(--sp-ink-muted);
  user-select: none;
}

.sp-hero-style-panel {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.sp-hero-style-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.sp-hero-style-list {
  display: flex;
  flex-direction: column;
}

.sp-hero-style-item {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px 0;
  border-top: 1px solid var(--sp-border);
  transition: opacity var(--sp-dur-fast) var(--sp-ease);
}

.sp-hero-style-item:last-child {
  padding-bottom: 2px;
}

.sp-hero-style-item.is-disabled {
  opacity: 0.52;
}

.sp-hero-item-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px 14px;
  flex-wrap: wrap;
}

.sp-hero-item-name {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--sp-ink);
  white-space: nowrap;
}

.sp-hero-item-controls {
  display: inline-flex;
  align-items: center;
  gap: 14px;
  flex-wrap: wrap;
}

.sp-hero-color-group,
.sp-hero-bold-group {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.sp-hero-bold-group {
  cursor: pointer;
  user-select: none;
}

.sp-hero-mini-label {
  font-size: 12px;
  color: var(--sp-ink-secondary);
  white-space: nowrap;
}

.sp-hero-color-wrap {
  position: relative;
  display: inline-flex;
  align-items: center;
}

.sp-hero-color-wrap.is-auto :deep(.n-color-picker-checkboard) {
  opacity: 0;
}

.sp-hero-color-auto-hint {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 11.5px;
  color: var(--sp-ink-secondary);
  pointer-events: none;
  user-select: none;
}

.sp-hero-color-picker {
  width: 118px;
}

.sp-hero-color-picker :deep(.n-color-picker-trigger) {
  height: 28px;
  border-radius: var(--sp-ui-radius-xs) !important;
}

.sp-hero-color-picker :deep(.n-color-picker-trigger__value) {
  font-size: 11.5px;
}

.sp-hero-color-clear {
  width: 24px;
  height: 24px;
  padding: 0;
  border: 1px solid var(--sp-border);
  border-radius: var(--sp-ui-radius-xs);
  background-color: var(--sp-surface);
  color: var(--sp-ink-muted);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  flex-shrink: 0;
  transition: border-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-hero-color-clear:hover {
  border-color: var(--sp-hover-border);
  color: var(--sp-ink);
}

.sp-settings-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-top: 16px;
}

.sp-wall-picker-body {
  display: flex;
  flex-direction: column;
  min-height: 180px;
}

.sp-wall-picker-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
  flex-shrink: 0;
}

.sp-wall-picker-scroll {
  max-height: min(calc(100vh - 180px), 680px);
  max-height: min(calc(100dvh - 180px), 680px);
  overflow-y: auto;
  overflow-x: hidden;
  margin-right: -6px;
  padding: 2px 6px 2px 0;
  overscroll-behavior: contain;
}

.sp-wall-card {
  width: 100%;
  padding: 0;
  text-align: left;
  border: 1px solid var(--sp-border);
  border-radius: var(--sp-ui-radius-sm);
  overflow: hidden;
  cursor: pointer;
  background-color: var(--sp-surface);
  transition: border-color var(--sp-dur-fast) var(--sp-ease),
              transform var(--sp-dur-fast) var(--sp-ease);
}

.sp-wall-card:hover {
  border-color: var(--sp-accent);
  transform: translateY(-1px);
}

.sp-wall-thumb {
  height: 126px;
  width: 100%;
  background-size: cover;
  background-position: center;
}

.sp-wall-name {
  padding: 6px 8px;
  font-size: 12px;
  color: var(--sp-ink-secondary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

@media (max-width: 640px) {
  .sp-two-col,
  .sp-sliders-grid {
    grid-template-columns: 1fr;
  }
}
</style>
