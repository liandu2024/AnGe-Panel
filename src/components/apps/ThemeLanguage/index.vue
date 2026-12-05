<script setup lang="ts">
import { computed } from 'vue'
import { useAppStore } from '@/store'
import type { Language, Theme } from '@/store/modules/app/helper'
import { languageOptions } from '@/utils/defaultData'
import { t } from '@/locales'

const appStore = useAppStore()

const themeModes = computed<{ label: string; value: Theme }[]>(() => [
  { label: t('apps.userInfo.themeStyle.auto').trim(), value: 'auto' },
  { label: t('apps.userInfo.themeStyle.light').trim(), value: 'light' },
  { label: t('apps.userInfo.themeStyle.dark').trim(), value: 'dark' },
])

const languageModes = computed<{ label: string; value: Language; badge?: string }[]>(() => [
  { label: t('login.languageAuto'), value: 'auto' },
  ...languageOptions.map(opt => ({
    label: opt.label,
    value: opt.value,
    badge: opt.value === 'zh-CN' ? '简' : opt.value === 'zh-TW' ? '繁' : 'EN',
  })),
])

function handleSelectTheme(value: Theme) {
  appStore.setTheme(value)
}

function handleSelectLanguage(value: Language) {
  if (appStore.language === value)
    return
  appStore.setLanguage(value)
}
</script>

<template>
  <div class="sp-tl-flow">
    <!-- 1. 主题设置 -->
    <section class="sp-tl-section">
      <div class="sp-tl-head">
        <h3 class="sp-tl-title">
          {{ $t('apps.themeLanguage.themeTitle') }}
        </h3>
        <span class="sp-tl-desc">{{ $t('apps.themeLanguage.themeDesc') }}</span>
      </div>

      <div class="sp-tl-row">
        <div class="sp-tl-meta">
          <div class="sp-tl-label">
            {{ $t('apps.userInfo.theme') }}
          </div>
          <div class="sp-tl-hint">
            {{ $t('apps.baseSettings.themeColorHint') }}
          </div>
        </div>
        <div class="sp-segment-group" role="group" :aria-label="$t('apps.themeLanguage.themeTitle')">
          <button
            v-for="mode in themeModes"
            :key="mode.value"
            type="button"
            class="sp-segment-btn"
            :class="{ 'is-active': appStore.theme === mode.value }"
            :aria-pressed="appStore.theme === mode.value"
            @click="handleSelectTheme(mode.value)"
          >
            <svg
              v-if="mode.value === 'auto'"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.85"
              stroke-linecap="round"
              stroke-linejoin="round"
              class="sp-segment-icon"
              aria-hidden="true"
            >
              <rect x="2.5" y="3.5" width="19" height="13" rx="2.2" />
              <path d="M8.5 20.5h7M12 16.5v4" />
            </svg>
            <svg
              v-else-if="mode.value === 'light'"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.85"
              stroke-linecap="round"
              stroke-linejoin="round"
              class="sp-segment-icon"
              aria-hidden="true"
            >
              <circle cx="12" cy="12" r="4" />
              <path d="M12 2.5v2.2M12 19.3v2.2M4.93 4.93l1.56 1.56M17.51 17.51l1.56 1.56M2.5 12h2.2M19.3 12h2.2M4.93 19.07l1.56-1.56M17.51 6.49l1.56-1.56" />
            </svg>
            <svg
              v-else
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.85"
              stroke-linecap="round"
              stroke-linejoin="round"
              class="sp-segment-icon"
              aria-hidden="true"
            >
              <path d="M20.4 13.4A8.5 8.5 0 1 1 10.6 3.6a6.6 6.6 0 0 0 9.8 9.8Z" />
            </svg>
            <span>{{ mode.label }}</span>
          </button>
        </div>
      </div>
    </section>

    <!-- 2. 语言设置 -->
    <section class="sp-tl-section">
      <div class="sp-tl-head">
        <h3 class="sp-tl-title">
          {{ $t('apps.themeLanguage.languageTitle') }}
        </h3>
        <span class="sp-tl-desc">{{ $t('apps.themeLanguage.languageDesc') }}</span>
      </div>

      <div class="sp-tl-row">
        <div class="sp-tl-meta">
          <div class="sp-tl-label">
            {{ $t('common.language') }}
          </div>
          <div class="sp-tl-hint">
            {{ $t('apps.userInfo.languageHint') }}
          </div>
        </div>
        <div class="sp-segment-group" role="group" :aria-label="$t('apps.themeLanguage.languageTitle')">
          <button
            v-for="lang in languageModes"
            :key="lang.value"
            type="button"
            class="sp-segment-btn"
            :class="{ 'is-active': appStore.language === lang.value }"
            :aria-pressed="appStore.language === lang.value"
            @click="handleSelectLanguage(lang.value)"
          >
            <svg
              v-if="lang.value === 'auto'"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.8"
              stroke-linecap="round"
              stroke-linejoin="round"
              class="sp-segment-icon"
              aria-hidden="true"
            >
              <circle cx="12" cy="12" r="9" />
              <path d="M3.5 9h17M3.5 15h17" />
              <path d="M12 3a13.5 13.5 0 0 0 0 18M12 3a13.5 13.5 0 0 1 0 18" />
            </svg>
            <span v-else class="sp-lang-badge" :class="{ 'is-latin': lang.value === 'en-US' }" aria-hidden="true">
              {{ lang.badge }}
            </span>
            <span>{{ lang.label }}</span>
          </button>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.sp-tl-flow {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.sp-tl-section {
  padding: 16px 0;
  border-bottom: 1px solid var(--sp-border);
}

.sp-tl-section:first-child {
  padding-top: 0;
}

.sp-tl-section:last-child {
  border-bottom: none;
}

.sp-tl-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
  flex-wrap: wrap;
}

.sp-tl-title {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
  line-height: 1.4;
  color: var(--sp-ink);
}

.sp-tl-desc {
  font-size: 12px;
  line-height: 1.45;
  color: var(--sp-ink-muted);
}

.sp-tl-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 8px 0;
  flex-wrap: wrap;
}

.sp-tl-meta {
  flex: 1;
  min-width: 180px;
}

.sp-tl-label {
  font-size: 13px;
  font-weight: 500;
  line-height: 1.45;
  color: var(--sp-ink);
}

.sp-tl-hint {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--sp-ink-muted);
}

.sp-segment-group {
  display: inline-flex;
  flex-wrap: wrap;
  padding: 5px;
  gap: 2px;
  border-radius: var(--sp-ui-radius);
  border: none;
  box-shadow: inset 0 0 0 1px var(--sp-border);
  background-color: var(--sp-subtle);
  transition: box-shadow var(--sp-dur-fast) var(--sp-ease);
}

.sp-segment-group:hover {
  box-shadow: inset 0 0 0 1px var(--sp-hover-border);
}

.sp-segment-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 32px;
  border: none;
  background: transparent;
  padding: 0 14px;
  border-radius: max(0px, calc(var(--sp-ui-radius) - 5px));
  font-size: 12.5px;
  font-weight: 500;
  color: var(--sp-ink-secondary);
  cursor: pointer;
  white-space: nowrap;
  transition: background-color var(--sp-dur-fast) var(--sp-ease), color var(--sp-dur-fast) var(--sp-ease);
}

.sp-segment-btn:hover {
  color: var(--sp-ink);
}

.sp-segment-btn.is-active {
  background-color: var(--sp-surface);
  color: var(--sp-accent);
}

.sp-segment-icon {
  width: 13.5px;
  height: 13.5px;
  flex-shrink: 0;
  opacity: 0.86;
}

.sp-lang-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 600;
  line-height: 1;
  opacity: 0.88;
}

.sp-lang-badge.is-latin {
  font-size: 11px;
  font-weight: 700;
  letter-spacing: -0.02em;
}
</style>
