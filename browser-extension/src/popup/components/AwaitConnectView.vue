<script setup lang="ts">
import type { ResolvedLang } from '@/shared/types'
import { translate } from '@/shared/i18n'

const props = defineProps<{
  lang: ResolvedLang
  lastPanelOrigin: string
  probing: boolean
}>()

const emit = defineEmits<{
  (e: 'open-last-panel'): void
  (e: 'recheck'): void
}>()

const t = (key: Parameters<typeof translate>[1]) => translate(props.lang, key)
</script>

<template>
  <div class="await-wrap">
    <div class="await-body">
      <div class="link-badge" aria-hidden="true">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
          <path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71" />
          <path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71" />
        </svg>
      </div>

      <h1 class="await-title">{{ t('awaitTitle') }}</h1>
      <p class="await-desc">{{ t('awaitDesc') }}</p>

      <ol class="steps-card">
        <li class="step-item">
          <span class="step-num tabular">1</span>
          <span>{{ t('awaitStep1') }}</span>
        </li>
        <li class="step-item">
          <span class="step-num tabular">2</span>
          <span>{{ t('awaitStep2') }}</span>
        </li>
      </ol>

      <div v-if="lastPanelOrigin" class="return-panel-block">
        <button type="button" class="btn-primary" @click="emit('open-last-panel')">
          <span>{{ t('openLastPanel') }}</span>
          <svg class="icon-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
            <path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6" />
            <polyline points="15 3 21 3 21 9" />
            <line x1="10" y1="14" x2="21" y2="3" />
          </svg>
        </button>
        <div class="last-origin tabular">{{ lastPanelOrigin }}</div>
      </div>
    </div>

    <footer class="await-footer">
      <div class="detect-status">
        <span class="pulse-dot" :class="{ active: probing }" />
        <span>{{ t('waitingDetect') }}</span>
      </div>
      <button type="button" class="recheck-btn" :disabled="probing" @click="emit('recheck')">
        {{ t('recheckNow') }}
      </button>
    </footer>
  </div>
</template>

<style scoped>
.await-wrap {
  display: flex;
  flex-direction: column;
}

.await-body {
  padding: 24px 16px 18px;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
}

.link-badge {
  width: 48px;
  height: 48px;
  border-radius: var(--sp-ui-radius-pill);
  background-color: var(--sp-subtle);
  border: 1px solid var(--sp-border);
  color: var(--sp-accent);
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 14px;
}

.link-badge svg {
  width: 22px;
  height: 22px;
}

.await-title {
  margin: 0 0 8px;
  font-size: 16px;
  font-weight: 600;
  line-height: 1.4;
  letter-spacing: -0.015em;
  color: var(--sp-ink);
}

.await-desc {
  margin: 0 0 16px;
  font-size: 12.5px;
  line-height: 1.55;
  color: var(--sp-ink-secondary);
  max-width: 316px;
}

/* 步骤卡片（复用主站 .sp-radius-panel 边框、底色与全局圆角） */
.steps-card {
  width: 100%;
  margin: 0 0 16px;
  padding: 0;
  list-style: none;
  border-radius: var(--sp-ui-radius);
  background-color: var(--sp-subtle);
  border: 1px solid var(--sp-border);
  text-align: left;
  overflow: hidden;
}

.step-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 14px;
  font-size: 12.5px;
  line-height: 1.45;
  color: var(--sp-ink);
}

.step-item + .step-item {
  border-top: 1px solid var(--sp-border);
}

.step-num {
  width: 20px;
  height: 20px;
  border-radius: var(--sp-ui-radius-pill);
  background-color: var(--sp-surface);
  border: 1px solid var(--sp-border);
  color: var(--sp-ink-secondary);
  font-size: 11px;
  font-weight: 600;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.return-panel-block {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.last-origin {
  font-size: 12px;
  color: var(--sp-ink-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.await-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  border-top: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
  font-size: 12px;
  color: var(--sp-ink-muted);
}

.detect-status {
  display: inline-flex;
  align-items: center;
  gap: 7px;
}

@keyframes pulse-dot {
  0%, 100% { opacity: 0.35; }
  50% { opacity: 1; }
}

.pulse-dot {
  width: 7px;
  height: 7px;
  border-radius: var(--sp-ui-radius-pill);
  background-color: var(--sp-ink-muted);
  animation: pulse-dot 1.8s ease-in-out infinite;
}

.pulse-dot.active {
  background-color: var(--sp-accent);
}

.recheck-btn {
  font-size: 12.5px;
  font-weight: 500;
  color: var(--sp-accent);
  transition: color var(--sp-dur-fast) var(--sp-ease);
}

.recheck-btn:hover:not(:disabled) {
  color: var(--sp-accent-hover);
}
</style>
