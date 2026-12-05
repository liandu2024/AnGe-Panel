<script setup lang="ts">
import { computed, withDefaults } from 'vue'
import { useOsTheme } from 'naive-ui'
import SvgIconOnline from '../SvgIconOnline/index.vue'
import { iconScaleFactor } from '@/utils/iconScale'
import { useAppStore } from '@/store'

interface Prop {
  itemIcon?: Panel.ItemIcon | null
  size?: number
  forceBackground?: string
  noBackground?: boolean
  eager?: boolean
}

const props = withDefaults(defineProps<Prop>(), {
  size: 56,
  noBackground: false,
  eager: false,
})
const appStore = useAppStore()
const osTheme = useOsTheme()

const isDark = computed(() => {
  if (appStore.theme === 'auto')
    return osTheme.value === 'dark'
  return appStore.theme === 'dark'
})

function isTransparentColor(bg?: string): boolean {
  if (!bg)
    return true
  const v = bg.trim().toLowerCase()
  if (v === '' || v === 'transparent' || v === '#00000000' || v === '#0000')
    return true
  if (v.startsWith('rgba(') && (v.endsWith(',0)') || v.endsWith(', 0)')))
    return true
  return false
}

function isLightColorString(color: string): boolean | null {
  const c = color.trim().toLowerCase()
  const hexMatch = /^#([0-9a-f]{3}|[0-9a-f]{6}|[0-9a-f]{8})$/i.exec(c)
  if (hexMatch) {
    let hex = hexMatch[1]
    if (hex.length === 3)
      hex = hex.split('').map(ch => ch + ch).join('')
    const r = parseInt(hex.slice(0, 2), 16)
    const g = parseInt(hex.slice(2, 4), 16)
    const b = parseInt(hex.slice(4, 6), 16)
    const luma = (0.299 * r + 0.587 * g + 0.114 * b) / 255
    return luma >= 0.60
  }
  const rgbaMatch = /^rgba?\(\s*(\d{1,3})\s*,\s*(\d{1,3})\s*,\s*(\d{1,3})(?:\s*,\s*([\d.]+))?\s*\)$/i.exec(c)
  if (rgbaMatch) {
    const r = Number(rgbaMatch[1])
    const g = Number(rgbaMatch[2])
    const b = Number(rgbaMatch[3])
    const a = rgbaMatch[4] === undefined ? 1 : Number(rgbaMatch[4])
    if (a < 0.35)
      return null
    const luma = (0.299 * r + 0.587 * g + 0.114 * b) / 255
    return luma >= 0.60
  }
  return null
}

const resolvedBackground = computed(() => {
  const raw = props.forceBackground ?? props.itemIcon?.backgroundColor
  if (!isTransparentColor(raw))
    return raw as string
  // 文字图标在透明底时自动使用品牌强调色，避免字色消失在背景里
  if (props.itemIcon?.itemType === 1)
    return 'var(--sp-accent)'
  return 'var(--sp-subtle)'
})

// 文字图标与单色 SVG 图标前景色根据底色亮度与明暗模式动态切换，确保始终 >= WCAG AA 对比度
const textGlyphColor = computed(() => {
  const bg = resolvedBackground.value.trim().toLowerCase()
  if (bg === 'var(--sp-accent)')
    return isDark.value ? '#0B0C0E' : '#FFFFFF'
  if (bg === 'var(--sp-icon-surface-bg)' || bg === 'var(--sp-icon-slot-bg)')
    return 'var(--sp-icon-surface-ink)'
  const light = isLightColorString(bg)
  if (light === true)
    return '#18181B'
  if (light === false)
    return '#FFFFFF'
  if (bg === 'var(--sp-surface)' || bg === 'var(--sp-subtle)')
    return 'var(--sp-ink)'
  return isDark.value ? '#F3F6FA' : '#18181B'
})

// 留出约 22% 单侧安全内边距（0px 缩放时图标约占卡片 56%，四周保持充裕留白不贴边）
const safePadding = computed(() => Math.max(8, Math.round(props.size * 0.22)))
const innerGlyphSize = computed(() => Math.max(16, props.size - safePadding.value * 2))

const boxStyle = computed(() => ({
  width: `${props.size}px`,
  height: `${props.size}px`,
  padding: `${safePadding.value}px`,
  backgroundColor: props.noBackground ? 'transparent' : resolvedBackground.value,
}))

const scaleFactor = computed(() => iconScaleFactor(props.itemIcon?.scale))

const glyphTransformStyle = computed(() => ({
  transform: scaleFactor.value === 1 ? undefined : `scale(${scaleFactor.value})`,
  transformOrigin: 'center center',
}))

// 判断单色离线图标（Iconify / igoutu 单色黑图）是否需要在深底色上自动反白，保证浅/深模式清晰可读
const shouldInvertMonoIcon = computed(() => {
  const src = (props.itemIcon?.src || '').toLowerCase()
  if (!src.includes('/iconify-mono--') && !src.includes('/igoutu-mono-'))
    return false
  const bg = resolvedBackground.value.trim().toLowerCase()
  const light = isLightColorString(bg)
  if (light === true)
    return false
  if (light === false)
    return true
  return isDark.value
})

const imgGlyphStyle = computed(() => ({
  ...glyphTransformStyle.value,
  filter: shouldInvertMonoIcon.value ? 'brightness(0) invert(0.95)' : undefined,
}))

// 本机落盘图标（/uploads/... 等站内路径）与首屏图标直接即时加载，确保向下滚动实时呈现不白块
const isEagerLocalImg = computed(() => {
  if (props.eager)
    return true
  const src = (props.itemIcon?.src || '').trim()
  return (src.startsWith('/') && !src.startsWith('//')) || src.startsWith('data:')
})

const textFontSize = computed(() => `${Math.max(12, Math.round(props.size * 0.31))}px`)
</script>

<template>
  <div class="sp-item-icon" :class="{ 'is-frameless': noBackground }" :style="boxStyle">
    <slot>
      <template v-if="itemIcon">
        <!-- 类型 1：文字图标 -->
        <span
          v-if="itemIcon.itemType === 1"
          class="sp-icon-glyph sp-icon-text"
          :style="[glyphTransformStyle, { fontSize: textFontSize, color: textGlyphColor }]"
        >
          {{ itemIcon.text }}
        </span>

        <!-- 类型 2：图片 / igoutu / Iconify 下载落盘图标 -->
        <img
          v-else-if="itemIcon.itemType === 2 && itemIcon.src"
          :src="itemIcon.src"
          :width="innerGlyphSize"
          :height="innerGlyphSize"
          :loading="isEagerLocalImg ? 'eager' : 'lazy'"
          :decoding="isEagerLocalImg ? 'auto' : 'async'"
          class="sp-icon-glyph sp-icon-img"
          :style="imgGlyphStyle"
          alt=""
        >

        <!-- 类型 3：兼容历史 Iconify 在线图标 -->
        <span
          v-else-if="itemIcon.itemType === 3 && itemIcon.text"
          class="sp-icon-glyph sp-icon-online"
          :style="[glyphTransformStyle, { color: textGlyphColor }]"
        >
          <SvgIconOnline :icon="itemIcon.text" />
        </span>

        <!-- 兜底占位 -->
        <span v-else class="sp-icon-placeholder">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" class="sp-placeholder-svg">
            <rect x="4" y="4" width="16" height="16" rx="3" />
            <circle cx="9.5" cy="9.5" r="1.5" />
            <path d="M20 15.5 15.5 11 7 19.5" stroke-linecap="round" stroke-linejoin="round" />
          </svg>
        </span>
      </template>

      <template v-else>
        <span class="sp-icon-placeholder">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" class="sp-placeholder-svg">
            <circle cx="12" cy="12" r="8" />
            <path d="M12 8v8M8 12h8" stroke-linecap="round" />
          </svg>
        </span>
      </template>
    </slot>
  </div>
</template>

<style scoped>
.sp-item-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  overflow: hidden;
  border-radius: var(--sp-ui-radius);
  box-sizing: border-box;
  user-select: none;
}

.sp-item-icon.is-frameless {
  overflow: visible;
  border-radius: 0;
}

.sp-icon-glyph {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: transform var(--sp-dur-fast) var(--sp-ease);
}

.sp-icon-img {
  width: 100%;
  height: 100%;
  max-width: 100%;
  max-height: 100%;
  object-fit: contain;
  display: block;
}

.sp-icon-text {
  font-weight: 600;
  line-height: 1;
  white-space: nowrap;
  letter-spacing: -0.02em;
}

.sp-icon-online {
  width: 100%;
  height: 100%;
  line-height: 1;
}

.sp-icon-online :deep(svg) {
  width: 100% !important;
  height: 100% !important;
  max-width: 100%;
  max-height: 100%;
  display: block;
}

.sp-icon-placeholder {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--sp-ink-muted);
  opacity: 0.7;
}

.sp-placeholder-svg {
  width: 20px;
  height: 20px;
}
</style>
