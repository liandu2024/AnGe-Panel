<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import type { UploadFileInfo } from 'naive-ui'
import { NButton, NColorPicker, NGrid, NGridItem, NInput, NInputGroup, NPopconfirm, NSelect, NSlider, NSpin, NSwitch, NUpload, NUploadDragger, useMessage } from 'naive-ui'
import { getList } from '@/api/system/file'
import { RoundCardModal, SvgIcon } from '@/components/common'
import { useAppStore, useAuthStore, usePanelState } from '@/store'
import { PanelPanelConfigStyleEnum } from '@/enums/panel'
import type { Theme } from '@/store/modules/app/helper'
import {
  DEFAULT_CONTROL_BG_OPACITY,
  clampControlBgOpacity,
  controlBgRgba,
  opacityToTransparency,
  transparencyToOpacity,
} from '@/utils/surfaceAppearance'
import { resolveBackgroundImageSrc } from '@/store/modules/panel/helper'
import { toSafeCssUrl } from '@/utils/cmn'
import { t } from '@/locales'

const authStore = useAuthStore()
const appStore = useAppStore()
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

function handleUpdateControlTransparency(val: number) {
  panelState.panelConfig.controlBgOpacity = transparencyToOpacity(val)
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
const maxWidthDraft = ref(String(panelState.panelConfig.maxWidth ?? 1200))

watch(
  () => panelState.panelConfig.maxWidth,
  (val) => {
    const nextStr = String(val ?? 1200)
    if (maxWidthDraft.value !== nextStr)
      maxWidthDraft.value = nextStr
  },
)

const wallpaperCountLabel = computed(() => wallpaperList.value.length)

const themeModes = computed<{ label: string; value: Theme }[]>(() => [
  { label: t('apps.userInfo.themeStyle.auto').trim(), value: 'auto' },
  { label: t('apps.userInfo.themeStyle.light').trim(), value: 'light' },
  { label: t('apps.userInfo.themeStyle.dark').trim(), value: 'dark' },
])

const radiusPresets = computed(() => [
  { label: t('apps.baseSettings.radiusPresetSquare'), value: 0 },
  { label: t('apps.baseSettings.radiusPresetSharp'), value: 8 },
  { label: t('apps.baseSettings.radiusPresetStandard'), value: 12 },
  { label: t('apps.baseSettings.radiusPresetSoft'), value: 16 },
  { label: t('apps.baseSettings.radiusPresetRound'), value: 24 },
  { label: t('apps.baseSettings.radiusPresetMax'), value: 30 },
])

const iconTypeOptions = computed(() => [
  { label: t('apps.baseSettings.detailIcon'), value: PanelPanelConfigStyleEnum.info },
  { label: t('apps.baseSettings.smallIcon'), value: PanelPanelConfigStyleEnum.icon },
])

const maxWidthUnitOption = [
  { label: 'px', value: 'px' },
  { label: '%', value: '%' },
]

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

function handleUpdateMaxWidth(v: string) {
  maxWidthDraft.value = v
  const trimmed = v.trim()
  if (trimmed === '')
    return
  const n = Number(trimmed)
  if (Number.isFinite(n) && n > 0)
    panelState.panelConfig.maxWidth = n
}

function handleMaxWidthBlur() {
  const n = Number(maxWidthDraft.value.trim())
  if (Number.isFinite(n) && n > 0) {
    panelState.panelConfig.maxWidth = n
    maxWidthDraft.value = String(n)
  }
  else {
    const cur = panelState.panelConfig.maxWidth
    const fallback = (cur && cur > 0) ? cur : 1200
    panelState.panelConfig.maxWidth = fallback
    maxWidthDraft.value = String(fallback)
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
    <!-- 1. 主题与全局圆角 -->
    <section class="sp-section">
      <div class="sp-section-head">
        <h3 class="sp-section-title">
          {{ $t('apps.baseSettings.themeAndRadiusTitle') }}
        </h3>
        <span class="sp-section-desc">{{ $t('apps.baseSettings.themeAndRadiusDesc') }}</span>
      </div>

      <div class="sp-setting-row">
        <div class="sp-row-meta">
          <div class="sp-row-label">
            {{ $t('apps.userInfo.theme') }}
          </div>
          <div class="sp-row-hint">
            {{ $t('apps.baseSettings.themeColorHint') }}
          </div>
        </div>
        <div class="sp-segment-group">
          <button
            v-for="mode in themeModes"
            :key="mode.value"
            type="button"
            class="sp-segment-btn"
            :class="{ 'is-active': appStore.theme === mode.value }"
            @click="appStore.setTheme(mode.value)"
          >
            <svg
              v-if="mode.value === 'auto'"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.85"
              stroke-linecap="round"
              stroke-linejoin="round"
              class="sp-segment-icon"
              aria-hidden="true"
            >
              <rect x="2.5" y="3.5" width="19" height="13" rx="2.2" />
              <path d="M8.5 20.5h7M12 16.5v4" />
            </svg>
            <svg
              v-else-if="mode.value === 'light'"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.85"
              stroke-linecap="round"
              stroke-linejoin="round"
              class="sp-segment-icon"
              aria-hidden="true"
            >
              <circle cx="12" cy="12" r="4" />
              <path d="M12 2.5v2.2M12 19.3v2.2M4.93 4.93l1.56 1.56M17.51 17.51l1.56 1.56M2.5 12h2.2M19.3 12h2.2M4.93 19.07l1.56-1.56M17.51 6.49l1.56-1.56" />
            </svg>
            <svg
              v-else
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.85"
              stroke-linecap="round"
              stroke-linejoin="round"
              class="sp-segment-icon"
              aria-hidden="true"
            >
              <path d="M20.4 13.4A8.5 8.5 0 1 1 10.6 3.6a6.6 6.6 0 0 0 9.8 9.8Z" />
            </svg>
            <span>{{ mode.label }}</span>
          </button>
        </div>
      </div>

      <div class="sp-radius-panel">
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
              v-model:value="panelState.panelConfig.globalRadiusPx"
              :min="0"
              :max="30"
              :step="1"
              :disabled="panelState.panelConfig.globalRadiusEnabled === false"
              class="flex-1"
            />
            <span class="sp-slider-val font-mono-tabular">{{ panelState.panelConfig.globalRadiusPx ?? 16 }}px</span>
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
            <span class="sp-slider-val font-mono-tabular">{{ currentControlTransparency }}%</span>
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
          <NInput v-model:value="panelState.panelConfig.backgroundImageSrc" type="text" size="small" clearable />
        </div>

        <div class="sp-slider-row mt-3">
          <span class="sp-slider-label">{{ $t('apps.baseSettings.vague') }}</span>
          <NSlider v-model:value="panelState.panelConfig.backgroundBlur" :step="1" :max="40" class="flex-1" />
          <span class="sp-slider-val font-mono-tabular">{{ panelState.panelConfig.backgroundBlur ?? 20 }}px</span>
        </div>

        <div class="sp-two-col mt-2.5">
          <div class="sp-slider-row">
            <span class="sp-slider-label">{{ $t('apps.baseSettings.maskLight') }}</span>
            <NSlider v-model:value="panelState.panelConfig.backgroundMaskLight" :step="0.05" :max="0.9" class="flex-1" />
            <span class="sp-slider-val font-mono-tabular">{{ Math.round((panelState.panelConfig.backgroundMaskLight ?? 0.1) * 100) }}%</span>
          </div>
          <div class="sp-slider-row">
            <span class="sp-slider-label">{{ $t('apps.baseSettings.maskDark') }}</span>
            <NSlider v-model:value="panelState.panelConfig.backgroundMaskDark" :step="0.05" :max="0.9" class="flex-1" />
            <span class="sp-slider-val font-mono-tabular">{{ Math.round((panelState.panelConfig.backgroundMaskDark ?? 0.6) * 100) }}%</span>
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
          <span>{{ $t('apps.baseSettings.clockSecondShow') }}</span>
          <NSwitch v-model:value="panelState.panelConfig.clockShowSecond" size="small" />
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
    </section>

    <!-- 4. 图标与卡片展示 -->
    <section class="sp-section">
      <div class="sp-section-head">
        <h3 class="sp-section-title">
          {{ $t('apps.baseSettings.iconCardSectionTitle') }}
        </h3>
      </div>

      <div class="sp-setting-row">
        <div class="sp-row-meta">
          <div class="sp-row-label">
            {{ $t('common.style') }}
          </div>
          <div class="sp-row-hint">
            {{ $t('apps.baseSettings.iconStyleHint') }}
          </div>
        </div>
        <div class="sp-segment-group">
          <button
            v-for="opt in iconTypeOptions"
            :key="opt.value"
            type="button"
            class="sp-segment-btn"
            :class="{ 'is-active': panelState.panelConfig.iconStyle === opt.value }"
            @click="panelState.panelConfig.iconStyle = opt.value"
          >
            {{ opt.label }}
          </button>
        </div>
      </div>

      <div class="sp-two-col mt-3">
        <div v-if="panelState.panelConfig.iconStyle === PanelPanelConfigStyleEnum.info" class="sp-compact-switch">
          <span>{{ $t('apps.baseSettings.hideDescription') }}</span>
          <NSwitch v-model:value="panelState.panelConfig.iconTextInfoHideDescription" size="small" />
        </div>
        <div v-if="panelState.panelConfig.iconStyle === PanelPanelConfigStyleEnum.icon" class="sp-compact-switch">
          <span>{{ $t('apps.baseSettings.hideTitle') }}</span>
          <NSwitch v-model:value="panelState.panelConfig.iconTextIconHideTitle" size="small" />
        </div>
        <div v-if="wallpaperEnabled" class="sp-compact-switch">
          <span>{{ $t('apps.baseSettings.wallpaperTextColor') }}</span>
          <div class="w-[96px]">
            <NColorPicker
              v-model:value="panelState.panelConfig.iconTextColor"
              :show-alpha="false"
              size="small"
              :modes="['hex']"
              :swatches="['#FFFFFF', '#18181B', '#0F766E', '#2DD4BF', '#F59E0B']"
            />
          </div>
        </div>
      </div>
    </section>

    <!-- 5. 版面与间距 -->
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
            placeholder="1200"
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
        <div class="sp-slider-row">
          <span class="sp-slider-label">{{ $t('apps.baseSettings.leftRightMargin') }}</span>
          <NSlider v-model:value="panelState.panelConfig.marginX" :step="2" :max="100" class="flex-1" />
          <span class="sp-slider-val font-mono-tabular">{{ panelState.panelConfig.marginX ?? 50 }}px</span>
        </div>
        <div class="sp-slider-row">
          <span class="sp-slider-label">{{ $t('apps.baseSettings.topMargin') }}</span>
          <NSlider v-model:value="panelState.panelConfig.marginTop" :step="2" :max="160" class="flex-1" />
          <span class="sp-slider-val font-mono-tabular">{{ panelState.panelConfig.marginTop ?? 40 }}px</span>
        </div>
        <div class="sp-slider-row">
          <span class="sp-slider-label">{{ $t('apps.baseSettings.bottomMargin') }}</span>
          <NSlider v-model:value="panelState.panelConfig.marginBottom" :step="2" :max="160" class="flex-1" />
          <span class="sp-slider-val font-mono-tabular">{{ panelState.panelConfig.marginBottom ?? 40 }}px</span>
        </div>
        <div class="sp-slider-row">
          <span class="sp-slider-label">{{ $t('apps.baseSettings.headerToTopbarGap') }}</span>
          <NSlider v-model:value="panelState.panelConfig.searchToBelowGapPx" :step="2" :max="120" class="flex-1" />
          <span class="sp-slider-val font-mono-tabular">{{ panelState.panelConfig.searchToBelowGapPx ?? 40 }}px</span>
        </div>
        <div class="sp-slider-row">
          <span class="sp-slider-label">{{ $t('apps.baseSettings.topbarToFirstGroupGap') }}</span>
          <NSlider v-model:value="panelState.panelConfig.tabsToFirstGroupGapPx" :step="2" :max="120" class="flex-1" />
          <span class="sp-slider-val font-mono-tabular">{{ panelState.panelConfig.tabsToFirstGroupGapPx ?? 40 }}px</span>
        </div>
        <div class="sp-slider-row">
          <span class="sp-slider-label">{{ $t('apps.baseSettings.groupGap') }}</span>
          <NSlider v-model:value="panelState.panelConfig.groupToGroupGapPx" :step="2" :max="120" class="flex-1" />
          <span class="sp-slider-val font-mono-tabular">{{ panelState.panelConfig.groupToGroupGapPx ?? 40 }}px</span>
        </div>
        <div class="sp-slider-row">
          <span class="sp-slider-label">{{ $t('apps.baseSettings.webpageListGap') }}</span>
          <NSlider v-model:value="panelState.panelConfig.webpageListGapPx" :step="1" :max="28" class="flex-1" />
          <span class="sp-slider-val font-mono-tabular">{{ panelState.panelConfig.webpageListGapPx ?? 10 }}px</span>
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
    <RoundCardModal v-model:show="wallpaperPickerShow" style="max-width: 780px; width: 92vw;" size="small" :title="$t('apps.baseSettings.pickWallpaperModalTitle')">
      <div class="min-h-[180px]">
        <div class="flex items-center justify-between mb-3">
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

        <NGrid v-else cols="2 500:3 800:4" :x-gap="10" :y-gap="10">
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

.sp-segment-group {
  display: inline-flex;
  padding: 2px;
  gap: 2px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  transition: border-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-segment-group:hover {
  border-color: var(--sp-hover-border);
}

.sp-segment-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 30px;
  border: none;
  background: transparent;
  padding: 0 14px;
  border-radius: var(--sp-ui-radius-xs);
  font-size: 12.5px;
  font-weight: 500;
  color: var(--sp-ink-secondary);
  cursor: pointer;
  white-space: nowrap;
  transition: background-color var(--sp-dur-fast) var(--sp-ease), color var(--sp-dur-fast) var(--sp-ease);
}

.sp-segment-icon {
  width: 13.5px;
  height: 13.5px;
  flex-shrink: 0;
  opacity: 0.86;
}

.sp-segment-btn.is-active {
  background-color: var(--sp-surface);
  color: var(--sp-accent);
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
  padding: 3px 7px 3px 4px;
  border-radius: var(--sp-ui-radius-xs);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
}

.sp-opacity-swatch {
  position: relative;
  width: 18px;
  height: 18px;
  border-radius: max(0px, calc(var(--sp-ui-radius-xs) - 2px));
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
  gap: 12px;
}

.sp-slider-label {
  font-size: 12px;
  color: var(--sp-ink-secondary);
  min-width: 86px;
  flex-shrink: 0;
}

.sp-slider-val {
  font-size: 11.5px;
  color: var(--sp-ink-muted);
  min-width: 38px;
  text-align: right;
  flex-shrink: 0;
}

.sp-settings-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-top: 16px;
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
  height: 112px;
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
