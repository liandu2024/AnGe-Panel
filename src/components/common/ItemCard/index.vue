<script setup lang="ts">
import { ref } from 'vue'
import { PanelPanelConfigStyleEnum } from '@/enums'

interface Prop {
  cardTypeStyle: PanelPanelConfigStyleEnum
  class?: string
  backgroundColor?: string
  iconTextIconHideTitle?: boolean
  iconTextColor?: string
  iconText?: string
}

const props = withDefaults(defineProps<Prop>(), {})
const defaultBackground = 'var(--sp-surface)'
const propClass = ref(props.class)
</script>

<template>
  <div class="item-card w-full">
    <div
      v-if="cardTypeStyle === PanelPanelConfigStyleEnum.info"
      class="item-card-info w-full flex"
      :class="propClass"
      :style="{ backgroundColor: backgroundColor ?? defaultBackground }"
    >
      <slot name="info" />
    </div>

    <div v-if="cardTypeStyle === PanelPanelConfigStyleEnum.icon" class="item-card-small">
      <div
        class="item-card-small-icon overflow-hidden sunpanel w-[70px] h-[70px] mx-auto"
        :class="propClass"
        :style="{ backgroundColor: backgroundColor ?? defaultBackground }"
      >
        <slot name="small" />
      </div>

      <div
        v-if="!iconTextIconHideTitle"
        class="item-card-small-title text-center cursor-pointer mt-[2px]"
        :style="{ color: iconTextColor }"
      >
        {{ iconText }}
      </div>
    </div>
  </div>
</template>

<style scoped>
.item-card-info,
.item-card-small-icon {
  border-radius: var(--sp-ui-radius);
  transition: transform var(--sp-dur-fast) var(--sp-ease),
              border-color var(--sp-dur-fast) var(--sp-ease);
}
</style>
