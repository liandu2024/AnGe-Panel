<script setup lang="ts">
import { computed } from 'vue'
import { NSlider } from 'naive-ui'
import { NumberStepper } from '@/components/common'

const props = withDefaults(defineProps<{
  label: string
  value: number
  min: number
  max: number
  step?: number
  unit?: string
  disabled?: boolean
  ariaLabel?: string
}>(), {
  step: 1,
  unit: 'px',
  disabled: false,
  ariaLabel: '',
})

const emit = defineEmits<{
  (e: 'update:value', value: number): void
}>()

const effectiveAriaLabel = computed(() => props.ariaLabel || props.label)

function handleSliderUpdate(raw: number | number[]) {
  const num = Array.isArray(raw) ? raw[0] : raw
  if (typeof num !== 'number' || !Number.isFinite(num))
    return
  emit('update:value', Math.max(props.min, Math.min(props.max, Math.round(num))))
}

function handleStepperUpdate(val: number) {
  emit('update:value', val)
}
</script>

<template>
  <div class="sp-slider-row" :class="{ 'is-disabled': disabled }">
    <span class="sp-slider-label">{{ label }}</span>
    <NSlider
      :value="value"
      :min="min"
      :max="max"
      :step="step"
      :disabled="disabled"
      class="sp-slider-track"
      @update:value="handleSliderUpdate"
    />
    <NumberStepper
      :value="value"
      :min="min"
      :max="max"
      :step="step"
      :unit="unit"
      :disabled="disabled"
      :aria-label="effectiveAriaLabel"
      @update:value="handleStepperUpdate"
    />
  </div>
</template>

<style scoped>
.sp-slider-row {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.sp-slider-label {
  font-size: 12px;
  color: var(--sp-ink-secondary);
  min-width: 76px;
  flex-shrink: 0;
  white-space: nowrap;
}

.sp-slider-track {
  flex: 1 1 0%;
  min-width: 68px;
}
</style>
