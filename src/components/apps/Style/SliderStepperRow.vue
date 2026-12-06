<script setup lang="ts">
import { computed, onBeforeUnmount, watch } from 'vue'
import { NInputNumber, NSlider } from 'naive-ui'

const props = withDefaults(defineProps<{
  label: string
  value: number
  min: number
  max: number
  step?: number
  unit?: string
  disabled?: boolean
  ariaLabel?: string
  compact?: boolean
}>(), {
  step: 1,
  unit: 'px',
  disabled: false,
  ariaLabel: '',
  compact: false,
})

const emit = defineEmits<{
  (e: 'update:value', value: number): void
}>()

const effectiveAriaLabel = computed(() => props.ariaLabel || props.label)
const canDecrement = computed(() => !props.disabled && props.value > props.min)
const canIncrement = computed(() => !props.disabled && props.value < props.max)

function normalizeValue(raw: number | number[] | null): number | null {
  const num = Array.isArray(raw) ? raw[0] : raw
  if (typeof num !== 'number' || !Number.isFinite(num))
    return null
  return Math.max(props.min, Math.min(props.max, Math.round(num)))
}

function handleValueUpdate(raw: number | number[] | null) {
  const next = normalizeValue(raw)
  if (next === null)
    return
  emit('update:value', next)
}

function stepBy(delta: number) {
  if (props.disabled)
    return
  const next = Math.max(props.min, Math.min(props.max, Math.round(props.value + delta)))
  if (next !== props.value)
    emit('update:value', next)
}

let holdDelayTimer: ReturnType<typeof setTimeout> | null = null
let holdRepeatTimer: ReturnType<typeof setInterval> | null = null

function stopHold() {
  if (holdDelayTimer !== null) {
    clearTimeout(holdDelayTimer)
    holdDelayTimer = null
  }
  if (holdRepeatTimer !== null) {
    clearInterval(holdRepeatTimer)
    holdRepeatTimer = null
  }
  window.removeEventListener('pointerup', stopHold)
  window.removeEventListener('pointercancel', stopHold)
}

function startHold(direction: -1 | 1, event: PointerEvent) {
  if (event.button !== 0 || props.disabled)
    return
  if ((direction < 0 && !canDecrement.value) || (direction > 0 && !canIncrement.value))
    return

  stopHold()
  const delta = direction * props.step
  stepBy(delta)
  window.addEventListener('pointerup', stopHold, { once: true })
  window.addEventListener('pointercancel', stopHold, { once: true })
  holdDelayTimer = setTimeout(() => {
    holdRepeatTimer = setInterval(() => {
      if ((direction < 0 && !canDecrement.value) || (direction > 0 && !canIncrement.value)) {
        stopHold()
        return
      }
      stepBy(delta)
    }, 75)
  }, 360)
}

function handleStepperClick(direction: -1 | 1, event: MouseEvent) {
  if (event.detail !== 0)
    return
  stepBy(direction * props.step)
}

watch(() => props.disabled, (isDisabled) => {
  if (isDisabled)
    stopHold()
})

onBeforeUnmount(stopHold)
</script>

<template>
  <div class="sp-slider-row" :class="{ 'is-compact': compact, 'is-disabled': disabled }">
    <span class="sp-slider-label">{{ label }}</span>
    <NSlider
      :value="value"
      :min="min"
      :max="max"
      :step="step"
      :disabled="disabled"
      class="sp-slider-track"
      @update:value="handleValueUpdate"
    />
    <div class="sp-slider-stepper">
      <button
        type="button"
        class="sp-stepper-btn"
        :disabled="!canDecrement"
        :aria-label="`${effectiveAriaLabel} -`"
        @pointerdown="startHold(-1, $event)"
        @pointerup="stopHold"
        @pointerleave="stopHold"
        @pointercancel="stopHold"
        @blur="stopHold"
        @click="handleStepperClick(-1, $event)"
      >
        <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" class="sp-stepper-svg" aria-hidden="true">
          <path d="M3.5 8h9" stroke-linecap="round" />
        </svg>
      </button>
      <NInputNumber
        :value="value"
        :min="min"
        :max="max"
        :step="step"
        :precision="0"
        :show-button="false"
        :disabled="disabled"
        size="tiny"
        class="sp-slider-input font-mono-tabular"
        :aria-label="effectiveAriaLabel"
        @update:value="handleValueUpdate"
      >
        <template #suffix>
          <span class="sp-slider-unit">{{ unit }}</span>
        </template>
      </NInputNumber>
      <button
        type="button"
        class="sp-stepper-btn"
        :disabled="!canIncrement"
        :aria-label="`${effectiveAriaLabel} +`"
        @pointerdown="startHold(1, $event)"
        @pointerup="stopHold"
        @pointerleave="stopHold"
        @pointercancel="stopHold"
        @blur="stopHold"
        @click="handleStepperClick(1, $event)"
      >
        <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" class="sp-stepper-svg" aria-hidden="true">
          <path d="M8 3.5v9M3.5 8h9" stroke-linecap="round" />
        </svg>
      </button>
    </div>
  </div>
</template>

<style scoped>
.sp-slider-row {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.sp-slider-row.is-compact {
  gap: 8px;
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

.sp-slider-stepper {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}

.sp-slider-row.is-compact .sp-slider-stepper {
  gap: 3px;
}

.sp-stepper-btn {
  width: 28px;
  height: 28px;
  padding: 0;
  border: 1px solid var(--sp-border);
  border-radius: var(--sp-ui-radius-xs);
  background-color: var(--sp-surface);
  color: var(--sp-ink-secondary);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  flex-shrink: 0;
  user-select: none;
  touch-action: manipulation;
  transition: border-color var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease),
              transform var(--sp-dur-fast) var(--sp-ease),
              opacity var(--sp-dur-fast) var(--sp-ease);
}

.sp-slider-row.is-compact .sp-stepper-btn {
  width: 24px;
}

.sp-stepper-btn:hover:not(:disabled) {
  border-color: var(--sp-hover-border);
  color: var(--sp-accent);
}

.sp-stepper-btn:active:not(:disabled) {
  border-color: var(--sp-accent);
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
  transform: scale(0.95);
}

.sp-stepper-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.sp-stepper-svg {
  width: 12px;
  height: 12px;
}

.sp-slider-input {
  width: 66px;
  flex-shrink: 0;
}

.sp-slider-row.is-compact .sp-slider-input {
  width: 62px;
}

.sp-slider-input :deep(.n-input),
.sp-slider-input :deep(.n-input .n-input-wrapper) {
  border-radius: var(--sp-ui-radius-xs) !important;
}

.sp-slider-input :deep(.n-input .n-input-wrapper) {
  padding-left: 8px;
  padding-right: 8px;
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
</style>
