<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'

const IGNORED_TAGS = new Set(['HTML', 'HEAD', 'BODY', 'IFRAME', 'LINK', 'STYLE', 'SCRIPT', 'META', 'TITLE'])
const SHOW_DELAY_COLD = 300
const SHOW_DELAY_WARM = 60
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
let showTimer: ReturnType<typeof setTimeout> | null = null
let lastHiddenAt = 0
let observer: MutationObserver | null = null

function clearShowTimer() {
  if (showTimer !== null) {
    clearTimeout(showTimer)
    showTimer = null
  }
}

function absorbElementTitle(el: Element) {
  if (IGNORED_TAGS.has(el.tagName))
    return
  if (!el.hasAttribute('title'))
    return
  const raw = (el.getAttribute('title') || '').trim()
  el.removeAttribute('title')
  if (raw) {
    el.setAttribute('data-sp-tip', raw)
    if ((el.tagName === 'BUTTON' || el.tagName === 'A') && !el.hasAttribute('aria-label'))
      el.setAttribute('aria-label', raw)
    if (el === activeEl && visible.value)
      tipText.value = raw
  }
  else {
    el.removeAttribute('data-sp-tip')
    if (el === activeEl)
      hideTooltip()
  }
}

function absorbAncestorTitles(startEl: Element): Element | null {
  let curr: Element | null = startEl
  let nearest: Element | null = null
  while (curr && curr !== document.body && curr !== document.documentElement) {
    if (curr.hasAttribute('title'))
      absorbElementTitle(curr)
    if (!nearest) {
      const tip = (curr.getAttribute('data-sp-tip') || '').trim()
      if (tip)
        nearest = curr
    }
    curr = curr.parentElement
  }
  return nearest
}

function updatePosition(target: Element) {
  const tipEl = tipRef.value
  if (!tipEl || !target.isConnected)
    return

  const rect = target.getBoundingClientRect()
  if (rect.width === 0 && rect.height === 0) {
    hideTooltip()
    return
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
}

function hideTooltip(recordTime = true) {
  clearShowTimer()
  if (visible.value && recordTime)
    lastHiddenAt = Date.now()
  visible.value = false
  activeEl = null
}

function scheduleShow(target: Element, text: string) {
  clearShowTimer()
  activeEl = target
  const isWarm = visible.value || (Date.now() - lastHiddenAt) <= WARM_WINDOW_MS
  const delay = isWarm ? SHOW_DELAY_WARM : SHOW_DELAY_COLD

  showTimer = setTimeout(() => {
    showTimer = null
    if (activeEl !== target || !target.isConnected)
      return
    if (document.body.classList.contains('sp-is-sorting'))
      return
    tipText.value = text
    nextTick(() => {
      if (activeEl !== target || !target.isConnected)
        return
      updatePosition(target)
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

  const tipEl = absorbAncestorTitles(target)
  if (!tipEl) {
    if (activeEl)
      hideTooltip()
    return
  }
  if (tipEl === activeEl)
    return
  const text = (tipEl.getAttribute('data-sp-tip') || '').trim()
  if (!text) {
    hideTooltip()
    return
  }
  scheduleShow(tipEl, text)
}

function handlePointerOut(e: PointerEvent) {
  if (!activeEl)
    return
  const related = e.relatedTarget
  if (related instanceof Node && activeEl.contains(related))
    return
  hideTooltip()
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
  window.addEventListener('scroll', handleScroll, true)
  window.addEventListener('keydown', handleKeyDown)
  window.addEventListener('blur', handleWindowBlur)
})

onBeforeUnmount(() => {
  clearShowTimer()
  observer?.disconnect()
  observer = null
  document.removeEventListener('pointerover', handlePointerOver, true)
  document.removeEventListener('pointerout', handlePointerOut, true)
  document.removeEventListener('pointerdown', handlePointerDown, true)
  window.removeEventListener('scroll', handleScroll, true)
  window.removeEventListener('keydown', handleKeyDown)
  window.removeEventListener('blur', handleWindowBlur)
})
</script>

<template>
  <Teleport to="body">
    <div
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
