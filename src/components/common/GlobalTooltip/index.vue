<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'

const IGNORED_TAGS = new Set(['HTML', 'HEAD', 'BODY', 'IFRAME', 'LINK', 'STYLE', 'SCRIPT', 'META', 'TITLE'])
const TOOLTIP_ID = 'sp-global-tooltip'
const SHOW_DELAY_COLD = 300
const SHOW_DELAY_WARM = 60
const FOCUS_SHOW_DELAY = 80
const HIDE_DELAY_MS = 110
const WARM_WINDOW_MS = 280
const VIEWPORT_PADDING = 12
const OFFSET_GAP = 8

const visible = ref(false)
const tipText = ref('')
const placement = ref<'top' | 'bottom'>('top')
const posX = ref(0)
const posY = ref(0)
const tipRef = ref<HTMLElement | null>(null)

let activeEl: Element | null = null
let describedEl: Element | null = null
let triggerSource: 'pointer' | 'focus' | null = null
let showTimer: ReturnType<typeof setTimeout> | null = null
let hideTimer: ReturnType<typeof setTimeout> | null = null
let pointerInsideTooltip = false
let lastHiddenAt = 0
let observer: MutationObserver | null = null

function clearShowTimer() {
  if (showTimer !== null) {
    clearTimeout(showTimer)
    showTimer = null
  }
}

function clearHideTimer() {
  if (hideTimer !== null) {
    clearTimeout(hideTimer)
    hideTimer = null
  }
}

function normalizeLabel(text?: string | null): string {
  return (text || '').replace(/\s+/g, ' ').trim().toLowerCase()
}

function detachDescribedBy() {
  if (!describedEl)
    return
  if (describedEl.getAttribute('aria-describedby') === TOOLTIP_ID)
    describedEl.removeAttribute('aria-describedby')
  describedEl = null
}

function attachDescribedBy(target: Element, text: string) {
  detachDescribedBy()
  if (target.hasAttribute('aria-describedby'))
    return
  // 提示文本与元素自身可读名称一致时不重复关联 aria-describedby，避免读屏器重复朗读
  const existingName = normalizeLabel(target.getAttribute('aria-label') || target.textContent)
  if (existingName && existingName === normalizeLabel(text))
    return
  target.setAttribute('aria-describedby', TOOLTIP_ID)
  describedEl = target
}

function isTooltipSuppressed(el: Element | null): boolean {
  if (!el)
    return false
  return Boolean(el.closest('[data-sp-no-tooltip], .n-modal.n-card:has(.sp-starter-shell)'))
}

function absorbElementTitle(el: Element) {
  if (IGNORED_TAGS.has(el.tagName))
    return
  if (!el.hasAttribute('title'))
    return
  const raw = (el.getAttribute('title') || '').trim()
  el.removeAttribute('title')
  const isInteractive = el.tagName === 'BUTTON' || el.tagName === 'A'
  const hasAutoAria = el.getAttribute('data-sp-auto-aria') === '1'
  if (isTooltipSuppressed(el)) {
    el.removeAttribute('data-sp-tip')
    if (raw && isInteractive && !normalizeLabel(el.textContent) && (!el.hasAttribute('aria-label') || hasAutoAria)) {
      el.setAttribute('aria-label', raw)
      el.setAttribute('data-sp-auto-aria', '1')
    }
    if (el === activeEl)
      hideTooltip()
    return
  }
  if (raw) {
    el.setAttribute('data-sp-tip', raw)
    if (isInteractive && !normalizeLabel(el.textContent) && (!el.hasAttribute('aria-label') || hasAutoAria)) {
      el.setAttribute('aria-label', raw)
      el.setAttribute('data-sp-auto-aria', '1')
    }
    if (el === activeEl && visible.value) {
      tipText.value = raw
      nextTick(() => {
        if (activeEl === el && visible.value)
          updatePosition(el)
      })
    }
  }
  else {
    el.removeAttribute('data-sp-tip')
    if (hasAutoAria) {
      el.removeAttribute('aria-label')
      el.removeAttribute('data-sp-auto-aria')
    }
    if (el === activeEl)
      hideTooltip()
  }
}

function absorbAncestorTitles(startEl: Element): Element | null {
  const suppressed = isTooltipSuppressed(startEl)
  let curr: Element | null = startEl
  let nearest: Element | null = null
  while (curr && curr !== document.body && curr !== document.documentElement) {
    if (curr.hasAttribute('title'))
      absorbElementTitle(curr)
    if (!suppressed && !nearest) {
      const tip = (curr.getAttribute('data-sp-tip') || '').trim()
      if (tip)
        nearest = curr
    }
    curr = curr.parentElement
  }
  return suppressed ? null : nearest
}

function updatePosition(target: Element): boolean {
  const tipEl = tipRef.value
  if (!tipEl || !target.isConnected) {
    hideTooltip(false)
    return false
  }

  const rect = target.getBoundingClientRect()
  if (rect.width === 0 && rect.height === 0) {
    hideTooltip(false)
    return false
  }

  const tipWidth = tipEl.offsetWidth
  const tipHeight = tipEl.offsetHeight
  const vw = window.innerWidth
  const vh = window.innerHeight

  let nextPlacement: 'top' | 'bottom' = 'top'
  let top = rect.top - tipHeight - OFFSET_GAP
  if (top < VIEWPORT_PADDING) {
    nextPlacement = 'bottom'
    top = rect.bottom + OFFSET_GAP
  }
  if (top + tipHeight > vh - VIEWPORT_PADDING)
    top = Math.max(VIEWPORT_PADDING, vh - tipHeight - VIEWPORT_PADDING)

  let left = rect.left + rect.width / 2 - tipWidth / 2
  left = Math.max(VIEWPORT_PADDING, Math.min(vw - tipWidth - VIEWPORT_PADDING, left))

  placement.value = nextPlacement
  posX.value = Math.round(left)
  posY.value = Math.round(top)
  return true
}

function hideTooltip(recordTime = true) {
  clearShowTimer()
  clearHideTimer()
  pointerInsideTooltip = false
  if (visible.value && recordTime)
    lastHiddenAt = Date.now()
  visible.value = false
  activeEl = null
  triggerSource = null
  detachDescribedBy()
}

function scheduleHide() {
  clearShowTimer()
  clearHideTimer()
  hideTimer = setTimeout(() => {
    hideTimer = null
    if (!pointerInsideTooltip)
      hideTooltip()
  }, HIDE_DELAY_MS)
}

function scheduleShow(target: Element, text: string, source: 'pointer' | 'focus', customDelay?: number) {
  clearShowTimer()
  clearHideTimer()
  activeEl = target
  triggerSource = source
  const isWarm = visible.value || (Date.now() - lastHiddenAt) <= WARM_WINDOW_MS
  const delay = customDelay ?? (isWarm ? SHOW_DELAY_WARM : SHOW_DELAY_COLD)

  showTimer = setTimeout(() => {
    showTimer = null
    if (activeEl !== target || !target.isConnected)
      return
    if (document.body.classList.contains('sp-is-sorting'))
      return
    tipText.value = text
    attachDescribedBy(target, text)
    nextTick(() => {
      if (activeEl !== target || !target.isConnected)
        return
      if (updatePosition(target))
        visible.value = true
    })
  }, delay)
}

function handlePointerOver(e: PointerEvent) {
  if (e.pointerType === 'touch')
    return
  if (document.body.classList.contains('sp-is-sorting')) {
    hideTooltip(false)
    return
  }
  const target = e.target
  if (!(target instanceof Element))
    return
  if (tipRef.value && tipRef.value.contains(target)) {
    clearHideTimer()
    pointerInsideTooltip = true
    return
  }

  const tipEl = absorbAncestorTitles(target)
  if (!tipEl) {
    if (activeEl && triggerSource === 'pointer' && !pointerInsideTooltip)
      scheduleHide()
    return
  }
  clearHideTimer()
  if (tipEl === activeEl && triggerSource === 'pointer')
    return
  const text = (tipEl.getAttribute('data-sp-tip') || '').trim()
  if (!text) {
    hideTooltip()
    return
  }
  scheduleShow(tipEl, text, 'pointer')
}

function handlePointerOut(e: PointerEvent) {
  if (!activeEl || triggerSource !== 'pointer')
    return
  const related = e.relatedTarget
  if (related instanceof Node) {
    if (activeEl.contains(related))
      return
    if (tipRef.value && tipRef.value.contains(related)) {
      pointerInsideTooltip = true
      clearHideTimer()
      return
    }
  }
  scheduleHide()
}

function handleTooltipPointerEnter() {
  pointerInsideTooltip = true
  clearHideTimer()
}

function handleTooltipPointerLeave(e: PointerEvent) {
  pointerInsideTooltip = false
  const related = e.relatedTarget
  if (related instanceof Node && activeEl && activeEl.contains(related))
    return
  scheduleHide()
}

function handleFocusIn(e: FocusEvent) {
  if (document.body.classList.contains('sp-is-sorting'))
    return
  const target = e.target
  if (!(target instanceof Element))
    return
  // 仅当元素由键盘等方式清晰聚焦（:focus-visible）时显示视觉提示，避免鼠标点击弹窗自动聚焦时弹出多余提示
  let isFocusVisible = true
  try {
    isFocusVisible = target.matches(':focus-visible')
  }
  catch {
    isFocusVisible = true
  }
  if (!isFocusVisible)
    return

  const tipEl = absorbAncestorTitles(target)
  if (!tipEl) {
    if (activeEl && triggerSource === 'focus')
      hideTooltip(false)
    return
  }
  const text = (tipEl.getAttribute('data-sp-tip') || '').trim()
  if (!text)
    return
  scheduleShow(tipEl, text, 'focus', FOCUS_SHOW_DELAY)
}

function handleFocusOut(e: FocusEvent) {
  if (!activeEl || triggerSource !== 'focus')
    return
  const related = e.relatedTarget
  if (related instanceof Node && activeEl.contains(related))
    return
  hideTooltip(false)
}

function handlePointerDown() {
  hideTooltip(false)
}

function handleScroll() {
  if (visible.value || activeEl)
    hideTooltip(false)
}

function handleKeyDown(e: KeyboardEvent) {
  if (e.key === 'Escape')
    hideTooltip(false)
}

function handleWindowBlur() {
  hideTooltip(false)
}

function scanInitialTitles() {
  document.querySelectorAll('[title]').forEach(el => absorbElementTitle(el))
}

onMounted(() => {
  scanInitialTitles()
  observer = new MutationObserver((mutations) => {
    for (const m of mutations) {
      if (m.type === 'attributes' && m.target instanceof Element) {
        absorbElementTitle(m.target)
      }
      else if (m.type === 'childList') {
        m.addedNodes.forEach((node) => {
          if (node instanceof Element) {
            if (node.hasAttribute('title'))
              absorbElementTitle(node)
            node.querySelectorAll?.('[title]').forEach(child => absorbElementTitle(child))
          }
        })
      }
    }
  })
  observer.observe(document.body, {
    subtree: true,
    childList: true,
    attributes: true,
    attributeFilter: ['title'],
  })

  document.addEventListener('pointerover', handlePointerOver, true)
  document.addEventListener('pointerout', handlePointerOut, true)
  document.addEventListener('pointerdown', handlePointerDown, true)
  document.addEventListener('focusin', handleFocusIn, true)
  document.addEventListener('focusout', handleFocusOut, true)
  window.addEventListener('scroll', handleScroll, true)
  window.addEventListener('keydown', handleKeyDown)
  window.addEventListener('blur', handleWindowBlur)
})

onBeforeUnmount(() => {
  hideTooltip(false)
  observer?.disconnect()
  observer = null
  document.removeEventListener('pointerover', handlePointerOver, true)
  document.removeEventListener('pointerout', handlePointerOut, true)
  document.removeEventListener('pointerdown', handlePointerDown, true)
  document.removeEventListener('focusin', handleFocusIn, true)
  document.removeEventListener('focusout', handleFocusOut, true)
  window.removeEventListener('scroll', handleScroll, true)
  window.removeEventListener('keydown', handleKeyDown)
  window.removeEventListener('blur', handleWindowBlur)
})
</script>

<template>
  <Teleport to="body">
    <div
      :id="TOOLTIP_ID"
      ref="tipRef"
      role="tooltip"
      class="sp-global-tooltip"
      :class="[
        visible ? 'is-visible' : '',
        placement === 'bottom' ? 'is-bottom' : 'is-top',
      ]"
      :style="{
        transform: `translate3d(${posX}px, ${posY}px, 0)`,
      }"
      :aria-hidden="!visible"
      @pointerenter="handleTooltipPointerEnter"
      @pointerleave="handleTooltipPointerLeave"
    >
      <div class="sp-global-tooltip-inner">
        {{ tipText }}
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.sp-global-tooltip {
  position: fixed;
  top: 0;
  left: 0;
  z-index: 9999;
  pointer-events: none;
  opacity: 0;
  visibility: hidden;
  transition: opacity 130ms var(--sp-ease), visibility 130ms var(--sp-ease);
}

.sp-global-tooltip.is-visible {
  pointer-events: auto;
  opacity: 1;
  visibility: visible;
}

.sp-global-tooltip-inner {
  max-width: 280px;
  padding: 6px 11px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-tooltip-border);
  background-color: var(--sp-tooltip-bg);
  color: var(--sp-tooltip-ink);
  backdrop-filter: blur(14px);
  box-shadow: var(--sp-shadow-md);
  font-size: 12px;
  font-weight: 500;
  line-height: 1.45;
  word-break: break-word;
  transform: translateY(4px) scale(0.97);
  transition: transform 140ms var(--sp-ease);
}

.sp-global-tooltip.is-bottom .sp-global-tooltip-inner {
  transform: translateY(-4px) scale(0.97);
}

.sp-global-tooltip.is-visible .sp-global-tooltip-inner {
  transform: translateY(0) scale(1);
}
</style>
