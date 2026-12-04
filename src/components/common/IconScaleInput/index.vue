<script setup lang="ts">
import { computed } from 'vue'
import { ICON_SCALE_LIMIT, clampIconScale, formatIconScale } from '@/utils/iconScale'

const props = withDefaults(defineProps<{
  modelValue?: number
}>(), {
  modelValue: 0,
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: number): void
}>()

const value = computed(() => clampIconScale(props.modelValue))
const formattedValue = computed(() => formatIconScale(value.value))

function setScale(next: number) {
  emit('update:modelValue', clampIconScale(next))
}
</script>

<template>
  <!-- 对标 Open-Box IconScaleInput：- / ±Npx / + / 重置，外框固定、居中缩放 -->
  <div class="sp-scale-input" :title="$t('iconItem.scaleHint')">
    <button
      type="button"
      class="sp-scale-btn"
      :disabled="value <= -ICON_SCALE_LIMIT"
      :aria-label="$t('iconItem.scaleDown')"
      @click="setScale(value - 1)"
    >
      <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" class="sp-scale-svg">
        <path d="M3.5 8h9" stroke-linecap="round" />
      </svg>
    </button>
    <input
      class="sp-scale-readout font-mono-tabular"
      type="text"
      readonly
      :value="formattedValue"
      aria-label="icon scale offset"
    >
    <button
      type="button"
      class="sp-scale-btn"
      :disabled="value >= ICON_SCALE_LIMIT"
      :aria-label="$t('iconItem.scaleUp')"
      @click="setScale(value + 1)"
    >
      <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" class="sp-scale-svg">
        <path d="M8 3.5v9M3.5 8h9" stroke-linecap="round" />
      </svg>
    </button>
    <button
      type="button"
      class="sp-scale-btn sp-scale-reset"
      :disabled="value === 0"
      @click="setScale(0)"
    >
      {{ $t('common.reset') }}
    </button>
  </div>
</template>

<style scoped>
.sp-scale-input {
  display: inline-flex;
  align-items: stretch;
  border: 1px solid var(--sp-border);
  border-radius: var(--sp-ui-radius-sm);
  overflow: hidden;
  background-color: var(--sp-surface);
  height: 32px;
  transition: border-color var(--sp-dur-fast) var(--sp-ease),
              box-shadow var(--sp-dur-fast) var(--sp-ease);
}

.sp-scale-input:hover {
  border-color: var(--sp-hover-border);
  box-shadow: 0 0 8px var(--sp-hover-ring);
}

.sp-scale-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0 9px;
  border: none;
  background: transparent;
  color: var(--sp-ink);
  cursor: pointer;
  font-size: 12px;
  transition: background-color var(--sp-dur-fast) var(--sp-ease), color var(--sp-dur-fast) var(--sp-ease), opacity var(--sp-dur-fast) var(--sp-ease);
}

.sp-scale-btn:hover:not(:disabled) {
  background-color: var(--sp-subtle);
}

.sp-scale-btn:active:not(:disabled) {
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
}

.sp-scale-btn:disabled {
  opacity: 0.36;
  cursor: not-allowed;
}

.sp-scale-readout {
  width: 54px;
  border: none;
  border-left: 1px solid var(--sp-border);
  border-right: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  color: var(--sp-ink);
  text-align: center;
  font-size: 12px;
  font-weight: 500;
  outline: none;
  padding: 0 4px;
  user-select: none;
}

.sp-scale-reset {
  border-left: 1px solid var(--sp-border);
  padding: 0 10px;
  color: var(--sp-ink-secondary);
}

.sp-scale-svg {
  width: 13px;
  height: 13px;
}
</style>
