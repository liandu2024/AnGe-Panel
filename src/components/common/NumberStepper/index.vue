<script setup lang="ts">
import { computed, onBeforeUnmount, watch } from 'vue'
import { NInputNumber } from 'naive-ui'

const props = withDefaults(defineProps<{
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

const canDecrement = computed(() => !props.disabled && props.value > props.min)
const canIncrement = computed(() => !props.disabled && props.value < props.max)

function normalizeValue(raw: number | null): number | null {
  if (typeof raw !== 'number' || !Number.isFinite(raw))
    return null
  return Math.max(props.min, Math.min(props.max, Math.round(raw)))
}

function handleInputUpdate(raw: number | null) {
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
  <div class="sp-number-stepper" :class="{ 'is-disabled': disabled }">
    <button
      type="button"
      class="sp-number-stepper-btn is-minus"
      :disabled="!canDecrement"
      :aria-label="ariaLabel ? `${ariaLabel} -` : '-'"
      @pointerdown="startHold(-1, $event)"
      @pointerup="stopHold"
      @pointerleave="stopHold"
      @pointercancel="stopHold"
      @blur="stopHold"
      @click="handleStepperClick(-1, $event)"
    >
      <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" class="sp-number-stepper-svg" aria-hidden="true">
        <path d="M3.5 8h9" stroke-linecap="round" />
      </svg>
    </button>

    <NInputNumber
      :value="value"
      :min="min"
      :max="max"
      :step="step"
      :precision="0"
      :bordered="false"
      :show-button="false"
      :disabled="disabled"
      size="tiny"
      class="sp-number-stepper-input font-mono-tabular"
      :aria-label="ariaLabel || undefined"
      @update:value="handleInputUpdate"
    >
      <template v-if="unit" #suffix>
        <span class="sp-number-stepper-unit">{{ unit }}</span>
      </template>
    </NInputNumber>

    <button
      type="button"
      class="sp-number-stepper-btn is-plus"
      :disabled="!canIncrement"
      :aria-label="ariaLabel ? `${ariaLabel} +` : '+'"
      @pointerdown="startHold(1, $event)"
      @pointerup="stopHold"
      @pointerleave="stopHold"
      @pointercancel="stopHold"
      @blur="stopHold"
      @click="handleStepperClick(1, $event)"
    >
      <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" class="sp-number-stepper-svg" aria-hidden="true">
        <path d="M8 3.5v9M3.5 8h9" stroke-linecap="round" />
      </svg>
    </button>
  </div>
</template>

<style scoped>
.sp-number-stepper {
  display: inline-flex;
  align-items: stretch;
  height: 28px;
  border: 1px solid var(--sp-border);
  border-radius: var(--sp-ui-radius-sm);
  background-color: var(--sp-surface);
  overflow: hidden;
  flex-shrink: 0;
  box-sizing: border-box;
  transition: border-color var(--sp-dur-fast) var(--sp-ease),
              opacity var(--sp-dur-fast) var(--sp-ease);
}

.sp-number-stepper:hover:not(.is-disabled) {
  border-color: var(--sp-hover-border);
}

.sp-number-stepper:focus-within:not(.is-disabled) {
  border-color: var(--sp-accent);
}

.sp-number-stepper.is-disabled {
  opacity: 0.55;
}

.sp-number-stepper-btn {
  width: 28px;
  height: 100%;
  padding: 0;
  border: none;
  border-radius: 0;
  background-color: transparent;
  color: var(--sp-ink);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  flex-shrink: 0;
  user-select: none;
  touch-action: manipulation;
  transition: background-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease),
              opacity var(--sp-dur-fast) var(--sp-ease);
}

.sp-number-stepper-btn.is-minus {
  border-right: 1px solid var(--sp-border);
}

.sp-number-stepper-btn.is-plus {
  border-left: 1px solid var(--sp-border);
}

.sp-number-stepper-btn:hover:not(:disabled) {
  background-color: var(--sp-subtle);
  color: var(--sp-accent);
}

.sp-number-stepper-btn:active:not(:disabled) {
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
}

.sp-number-stepper-btn:focus-visible {
  outline: none;
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
}

.sp-number-stepper-btn:disabled {
  opacity: 0.36;
  cursor: not-allowed;
}

.sp-number-stepper-svg {
  width: 12px;
  height: 12px;
}

.sp-number-stepper-input {
  width: 64px;
  height: 100%;
  flex-shrink: 0;
}

.sp-number-stepper-input :deep(.n-input),
.sp-number-stepper-input :deep(.n-input .n-input-wrapper) {
  height: 100%;
  border-radius: 0 !important;
  background-color: transparent !important;
  box-shadow: none !important;
  --n-height: 26px !important;
  --n-color: transparent !important;
  --n-color-focus: transparent !important;
  --n-color-disabled: transparent !important;
  --n-border: none !important;
  --n-border-hover: none !important;
  --n-border-focus: none !important;
  --n-box-shadow-focus: none !important;
}

.sp-number-stepper-input :deep(.n-input .n-input-wrapper) {
  padding-left: 8px;
  padding-right: 10px;
}

.sp-number-stepper-input :deep(.n-input__input-el) {
  height: 26px;
  line-height: 26px;
  text-align: right;
  font-size: 12.5px;
  padding-right: 4px;
  color: var(--sp-ink);
}

.sp-number-stepper-input :deep(.n-input__suffix) {
  margin-left: 0;
}

.sp-number-stepper-unit {
  font-size: 11.5px;
  color: var(--sp-ink-secondary);
  user-select: none;
}
</style>
