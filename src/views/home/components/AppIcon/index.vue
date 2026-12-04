<script setup lang="ts">
import { computed } from 'vue'
import { NEllipsis } from 'naive-ui'
import { ItemIcon } from '@/components/common'
import { PanelPanelConfigStyleEnum } from '@/enums'

interface Prop {
  itemInfo?: Panel.ItemInfo
  size?: number
  forceBackground?: string
  iconTextColor?: string
  iconTextInfoHideDescription: boolean
  iconTextIconHideTitle: boolean
  cardStyle: PanelPanelConfigStyleEnum
  cleanMode?: boolean
  eager?: boolean
}

const props = withDefaults(defineProps<Prop>(), {
  size: 60,
  cleanMode: true,
  eager: false,
})

function hasCustomSolidBg(bg?: string): boolean {
  if (!bg)
    return false
  const v = bg.trim().toLowerCase()
  if (v === '' || v === 'transparent' || v === '#00000000' || v === '#0000' || v === '#2a2a2a6b')
    return false
  if (v.startsWith('rgba(') && (v.endsWith(',0)') || v.endsWith(', 0)')))
    return false
  return true
}

const iconBoxBg = computed(() => {
  const bg = props.itemInfo?.icon?.backgroundColor
  if (props.itemInfo?.icon?.itemType === 1)
    return hasCustomSolidBg(bg) ? bg : 'var(--sp-accent)'
  return hasCustomSolidBg(bg) ? bg : 'var(--sp-icon-slot-bg)'
})

const smallTileCustomBg = computed<string | undefined>(() => {
  const bg = props.itemInfo?.icon?.backgroundColor
  if (props.itemInfo?.icon?.itemType === 1)
    return hasCustomSolidBg(bg) ? bg : 'var(--sp-accent)'
  if (hasCustomSolidBg(bg))
    return bg
  return undefined
})

const smallTileBg = computed(() => smallTileCustomBg.value ?? 'var(--sp-icon-surface-bg)')

const customTitleStyle = computed(() => {
  if (props.cleanMode)
    return undefined
  const raw = (props.iconTextColor || '').trim().toLowerCase()
  // 默认 #ffffff 交由背景明暗自适应变量 --sp-bg-text 控制（浅背景黑字 / 暗背景白字）；仅当用户显式定制非默认色时才覆盖
  if (raw && raw !== '#ffffff' && raw !== '#fff')
    return { color: props.iconTextColor }
  return undefined
})
</script>

<template>
  <div class="sp-app-icon w-full">
    <!-- 详情卡片模式 -->
    <div
      v-if="cardStyle === PanelPanelConfigStyleEnum.info"
      class="sp-detail-card"
      :class="cleanMode ? 'is-clean' : 'is-wallpaper'"
    >
      <div class="sp-detail-icon-wrap">
        <ItemIcon
          :item-icon="itemInfo?.icon"
          :force-background="iconBoxBg"
          :eager="eager"
          :size="46"
        />
      </div>

      <div class="sp-detail-text">
        <div class="sp-detail-title">
          <NEllipsis :tooltip="false">
            {{ itemInfo?.title }}
          </NEllipsis>
        </div>
        <div v-if="!iconTextInfoHideDescription && itemInfo?.description" class="sp-detail-desc">
          <NEllipsis :line-clamp="1" :tooltip="false">
            {{ itemInfo?.description }}
          </NEllipsis>
        </div>
      </div>
    </div>

    <!-- 极简宫格小图标模式 -->
    <div v-else class="sp-compact-tile">
      <div
        class="sp-compact-box"
        :class="cleanMode ? 'is-clean' : 'is-wallpaper'"
        :style="smallTileCustomBg ? { backgroundColor: smallTileCustomBg } : undefined"
      >
        <div class="sp-compact-inner">
          <ItemIcon
            :item-icon="itemInfo?.icon"
            :force-background="smallTileBg"
            :no-background="true"
            :eager="eager"
            :size="size"
          />
        </div>
      </div>
      <div
        v-if="!iconTextIconHideTitle"
        class="sp-compact-title"
        :class="cleanMode ? 'is-clean' : 'is-wallpaper'"
        :style="customTitleStyle"
      >
        <span>{{ itemInfo?.title }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.sp-detail-card {
  position: relative;
  z-index: 0;
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  min-height: 70px;
  padding: 11px 13px;
  border-radius: var(--sp-ui-radius);
  border: none;
  background-color: var(--sp-icon-surface-bg);
  color: var(--sp-icon-surface-ink);
  box-shadow: var(--sp-control-rest-shadow, none);
  box-sizing: border-box;
  transition: background-color var(--sp-dur-fast) var(--sp-ease),
              box-shadow var(--sp-dur-fast) var(--sp-ease);
}

.sp-detail-card:hover {
  z-index: 2;
  background-color: var(--sp-icon-surface-bg-hover);
  box-shadow: var(--sp-control-hover-glow);
}

.sp-detail-card:hover .sp-detail-title {
  color: var(--sp-hover-text-on-surface);
}

.sp-detail-card:hover .sp-detail-desc {
  color: var(--sp-hover-text-on-surface);
  opacity: 0.84;
}

.sp-detail-icon-wrap {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
}

.sp-detail-text {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.sp-detail-title {
  font-size: 14.5px;
  font-weight: 500;
  line-height: 1.35;
  letter-spacing: -0.01em;
  transition: color var(--sp-dur-fast) var(--sp-ease);
}

.sp-detail-desc {
  font-size: 12.5px;
  line-height: 1.4;
  color: var(--sp-icon-surface-ink-secondary);
  transition: color var(--sp-dur-fast) var(--sp-ease), opacity var(--sp-dur-fast) var(--sp-ease);
}

.sp-compact-tile {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  width: 100%;
}

.sp-compact-box {
  position: relative;
  border-radius: var(--sp-ui-radius);
  border: none;
  background-color: var(--sp-icon-surface-bg);
  box-shadow: var(--sp-control-rest-shadow, none);
  overflow: visible;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: box-shadow var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-compact-inner {
  width: 100%;
  height: 100%;
  border-radius: inherit;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
}

.sp-compact-tile:hover .sp-compact-box {
  background-color: var(--sp-icon-surface-bg-hover);
  box-shadow: var(--sp-control-hover-glow);
}

.sp-compact-tile:hover .sp-compact-title {
  color: var(--sp-hover-text-on-bg) !important;
  text-shadow: var(--sp-hover-text-glow);
}

@media (hover: none) {
  .sp-detail-card:hover,
  .sp-compact-tile:hover .sp-compact-box {
    background-color: var(--sp-icon-surface-bg);
    box-shadow: var(--sp-control-rest-shadow, none);
  }

  .sp-detail-card:hover .sp-detail-title {
    color: inherit;
  }

  .sp-detail-card:hover .sp-detail-desc {
    color: var(--sp-icon-surface-ink-secondary);
    opacity: 1;
  }

  .sp-compact-tile:hover .sp-compact-title {
    text-shadow: none;
  }

  .sp-compact-tile:hover .sp-compact-title.is-clean {
    color: var(--sp-ink) !important;
  }

  .sp-compact-tile:hover .sp-compact-title.is-wallpaper {
    color: var(--sp-bg-text) !important;
  }
}

.sp-compact-title {
  width: 100%;
  text-align: center;
  font-size: 13px;
  font-weight: 500;
  line-height: 1.35;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  padding: 0 2px;
  text-shadow: none;
  transition: color var(--sp-dur-fast) var(--sp-ease), text-shadow var(--sp-dur-fast) var(--sp-ease);
}

.sp-compact-title.is-clean {
  color: var(--sp-ink);
}

.sp-compact-title.is-wallpaper {
  color: var(--sp-bg-text);
  text-shadow: none;
}

@media (max-width: 640px) {
  .sp-compact-tile {
    gap: 7px;
  }

  .sp-compact-title {
    font-size: 13.5px;
  }
}
</style>
