<script setup lang="ts">
import { NButton, NDropdown, NForm, NFormItem, NInput, useMessage } from 'naive-ui'
import { computed, h, onMounted, ref } from 'vue'
import { getLoginConfig, login } from '@/api'
import { useAppStore, useAuthStore, usePanelState } from '@/store'
import { SvgIcon } from '@/components/common'
import { router } from '@/router'
import { t } from '@/locales'
import { languageOptions } from '@/utils/defaultData'
import { isImeComposing, resetMobileViewportScale, toSafeCssUrl } from '@/utils/cmn'
import type { Language, Theme } from '@/store/modules/app/helper'
import { resolveBackgroundImageSrc } from '@/store/modules/panel/helper'

const authStore = useAuthStore()
const appStore = useAppStore()
const panelState = usePanelState()
const ms = useMessage()
const loading = ref(false)

const form = ref<Login.LoginReqest>({
  username: '',
  password: '',
})

const effectiveBackgroundSrc = computed(() =>
  resolveBackgroundImageSrc(panelState.panelConfig.backgroundImageSrc),
)

const effectiveBackgroundCss = computed(() =>
  toSafeCssUrl(effectiveBackgroundSrc.value),
)

const hasWallpaper = computed(() =>
  panelState.panelConfig.cleanCanvasMode !== true && effectiveBackgroundSrc.value !== '',
)

const currentThemeLabel = computed(() => {
  if (appStore.theme === 'light')
    return t('panelHome.themeLight')
  if (appStore.theme === 'dark')
    return t('panelHome.themeDark')
  return t('panelHome.themeAuto')
})

const currentThemeAria = computed(() =>
  t('panelHome.themePrefix', { mode: currentThemeLabel.value }),
)

const currentLanguageLabel = computed(() => {
  if (appStore.language === 'auto')
    return t('login.languageAuto')
  const matched = languageOptions.find(opt => opt.value === appStore.language)
  return matched?.label || t('login.languageAuto')
})

const currentLanguageAria = computed(() =>
  t('login.languagePrefix', { lang: currentLanguageLabel.value }),
)

function renderMonitorSvg(size = 15) {
  return h(
    'svg',
    {
      'viewBox': '0 0 24 24',
      'width': size,
      'height': size,
      'fill': 'none',
      'stroke': 'currentColor',
      'stroke-width': '1.9',
      'stroke-linecap': 'round',
      'stroke-linejoin': 'round',
      'style': 'flex-shrink: 0; opacity: 0.88;',
      'aria-hidden': 'true',
    },
    [
      h('rect', { x: '2.5', y: '3.5', width: '19', height: '13', rx: '2.2' }),
      h('path', { d: 'M8.5 20.5h7M12 16.5v4' }),
    ],
  )
}

function renderCheckSvg(size = 14) {
  return h(
    'svg',
    {
      'viewBox': '0 0 24 24',
      'width': size,
      'height': size,
      'fill': 'none',
      'stroke': 'currentColor',
      'stroke-width': '2.2',
      'stroke-linecap': 'round',
      'stroke-linejoin': 'round',
      'style': 'flex-shrink: 0;',
      'aria-hidden': 'true',
    },
    [
      h('path', { d: 'M5 12.5 9.5 17 19 7.5' }),
    ],
  )
}

const themeDropdownOptions = computed(() => {
  const itemsList: Array<{ key: Theme; text: string }> = [
    { key: 'auto', text: t('panelHome.themeAuto') },
    { key: 'light', text: t('panelHome.themeLight') },
    { key: 'dark', text: t('panelHome.themeDark') },
  ]
  return itemsList.map(opt => ({
    key: opt.key,
    label: () => {
      const active = appStore.theme === opt.key
      const iconVNode = opt.key === 'auto'
        ? renderMonitorSvg(15)
        : h(SvgIcon, {
          icon: opt.key === 'light' ? 'lucide:sun' : 'lucide:moon',
          style: 'font-size: 15px; opacity: 0.88; flex-shrink: 0;',
        })
      return h(
        'div',
        {
          class: 'sp-login-menu-row',
          style: active ? { color: 'var(--sp-accent)', fontWeight: '600' } : undefined,
        },
        [
          iconVNode,
          h('span', { class: 'flex-1' }, opt.text),
          active ? renderCheckSvg(14) : null,
        ],
      )
    },
  }))
})

const languageDropdownOptions = computed(() => {
  const itemsList: Array<{ key: Language; text: string }> = [
    { key: 'auto', text: t('login.languageAuto') },
    ...languageOptions.map(opt => ({ key: opt.value as Language, text: opt.label })),
  ]
  return itemsList.map(opt => ({
    key: opt.key,
    label: () => {
      const active = appStore.language === opt.key
      return h(
        'div',
        {
          class: 'sp-login-menu-row',
          style: active ? { color: 'var(--sp-accent)', fontWeight: '600' } : undefined,
        },
        [
          h('span', { class: 'flex-1' }, opt.text),
          active ? renderCheckSvg(14) : null,
        ],
      )
    },
  }))
})

function handleSelectTheme(key: string | number) {
  if (key === 'auto' || key === 'light' || key === 'dark')
    appStore.setTheme(key)
}

function handleSelectLanguage(key: string | number) {
  if (key === 'auto' || key === 'zh-CN' || key === 'zh-TW' || key === 'en-US')
    appStore.setLanguage(key)
}

async function handleSubmit() {
  const username = form.value.username.trim()
  const password = form.value.password
  if (!username || !password) {
    ms.warning(`${t('login.usernamePlaceholder')} / ${t('login.passwordPlaceholder')}`)
    return
  }
  if (loading.value)
    return

  ;(document.activeElement as HTMLElement | null)?.blur?.()
  loading.value = true
  try {
    const res = await login<Login.LoginResponse>({ username, password })
    if (res.code === 0 && res.data?.token) {
      authStore.setToken(res.data.token)
      authStore.setUserInfo(res.data)
      ms.success(`Hi ${res.data.name || res.data.username}, ${t('login.welcomeMessage')}`)
      resetMobileViewportScale(true)
      router.push({ path: '/' })
    }
    else if (res.msg) {
      ms.error(res.msg)
    }
  }
  catch {
    ms.error(t('common.networkError'))
  }
  finally {
    loading.value = false
  }
}

onMounted(() => {
  getLoginConfig().then((res) => {
    if (res.code === 0 && res.data?.loginAppearance)
      panelState.applyLoginAppearance(res.data.loginAppearance)
  }).catch(() => {
    // 保持默认或本地外观配置
  })
})
</script>

<template>
  <div class="sp-login-page" :class="hasWallpaper ? 'is-wallpaper' : 'is-clean'">
    <!-- 背景壁纸与遮罩层（已设置背景图且未开启纯净画布时显示） -->
    <template v-if="hasWallpaper">
      <div
        class="sp-login-wallpaper-layer"
        :style="{
          filter: `blur(${panelState.panelConfig.backgroundBlur ?? 20}px)`,
          backgroundImage: effectiveBackgroundCss,
        }"
      />
      <div class="sp-login-wallpaper-mask" />
    </template>

    <main class="sp-login-card" :class="{ 'is-wallpaper-card': hasWallpaper }">
      <!-- 卡片顶部内置工具栏：左主题选择（默认跟随系统），右三语选择（默认跟随系统） -->
      <div class="sp-login-card-toolbar">
        <NDropdown
          trigger="click"
          placement="bottom-start"
          :options="themeDropdownOptions"
          @select="handleSelectTheme"
        >
          <button
            type="button"
            class="sp-login-ctrl-btn"
            :title="currentThemeAria"
            :aria-label="currentThemeAria"
          >
            <svg
              v-if="appStore.theme === 'auto'"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.9"
              stroke-linecap="round"
              stroke-linejoin="round"
              class="sp-login-ctrl-icon"
              aria-hidden="true"
            >
              <rect x="2.5" y="3.5" width="19" height="13" rx="2.2" />
              <path d="M8.5 20.5h7M12 16.5v4" />
            </svg>
            <SvgIcon v-else :icon="appStore.theme === 'light' ? 'lucide:sun' : 'lucide:moon'" class="text-[14px] shrink-0" />
            <span class="sp-login-ctrl-text">{{ currentThemeLabel }}</span>
            <svg
              viewBox="0 0 16 16"
              fill="none"
              stroke="currentColor"
              stroke-width="1.6"
              class="sp-login-ctrl-chevron"
              aria-hidden="true"
            >
              <path d="M4.5 6.5 8 10l3.5-3.5" stroke-linecap="round" stroke-linejoin="round" />
            </svg>
          </button>
        </NDropdown>

        <NDropdown
          trigger="click"
          placement="bottom-end"
          :options="languageDropdownOptions"
          @select="handleSelectLanguage"
        >
          <button
            type="button"
            class="sp-login-ctrl-btn"
            :title="currentLanguageAria"
            :aria-label="currentLanguageAria"
          >
            <svg
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.8"
              stroke-linecap="round"
              stroke-linejoin="round"
              class="sp-login-ctrl-icon"
              aria-hidden="true"
            >
              <circle cx="12" cy="12" r="9" />
              <path d="M3.5 9h17M3.5 15h17" />
              <path d="M12 3a13.5 13.5 0 0 0 0 18M12 3a13.5 13.5 0 0 1 0 18" />
            </svg>
            <span class="sp-login-ctrl-text">{{ currentLanguageLabel }}</span>
            <svg
              viewBox="0 0 16 16"
              fill="none"
              stroke="currentColor"
              stroke-width="1.6"
              class="sp-login-ctrl-chevron"
              aria-hidden="true"
            >
              <path d="M4.5 6.5 8 10l3.5-3.5" stroke-linecap="round" stroke-linejoin="round" />
            </svg>
          </button>
        </NDropdown>
      </div>

      <div class="sp-login-brand">
        <div class="sp-login-mark" aria-hidden="true">
          <svg viewBox="0 0 512 512" width="52" height="52" fill="none" class="sp-login-logo-img">
            <defs>
              <linearGradient id="ange-login-teal" x1="256.35" y1="60" x2="463.55" y2="452" gradientUnits="userSpaceOnUse">
                <stop offset="0%" stop-color="#14B8A6" />
                <stop offset="48%" stop-color="#0F766E" />
                <stop offset="100%" stop-color="#115E59" />
              </linearGradient>
            </defs>
            <path d="M188.03 80.16C193.35 67.84 205.39 60 218.83 60H254.11C264.75 60 272.03 70.64 268.11 80.44L135.67 430.72C130.77 443.6 118.45 452 104.59 452H70.99C51.39 452 38.37 431.56 46.63 413.64L188.03 80.16Z" fill="var(--sp-ink, #111827)" />
            <path d="M286.59 71.76C290.09 64.62 297.37 60 305.35 60H316.27C329.71 60 341.89 67.84 347.21 80.16L466.07 412.52C473.63 431 460.19 452 440.17 452H217.15C198.59 452 183.55 436.96 183.55 418.4V396C183.55 377.44 198.59 362.4 217.15 362.4H344.27L261.39 156.88C258.59 150.02 258.87 142.18 261.95 135.46L286.59 71.76Z" fill="url(#ange-login-teal)" />
          </svg>
        </div>
        <h1 class="sp-login-title">
          {{ $t('common.appName') }}
        </h1>
        <p class="sp-login-subtitle">
          {{ $t('login.subtitle') }}
        </p>
      </div>

      <NForm :model="form" :show-label="false" @submit.prevent="handleSubmit" @keydown.enter="(e: KeyboardEvent) => { if (!isImeComposing(e)) { e.preventDefault(); handleSubmit() } }">
        <NFormItem>
          <NInput
            v-model:value="form.username"
            size="large"
            :input-props="{ autocomplete: 'username', autocorrect: 'off', autocapitalize: 'none', spellcheck: false, enterkeyhint: 'next' }"
            :placeholder="$t('login.usernamePlaceholder')"
          >
            <template #prefix>
              <SvgIcon icon="lucide:user" class="opacity-65" />
            </template>
          </NInput>
        </NFormItem>

        <NFormItem>
          <NInput
            v-model:value="form.password"
            size="large"
            type="password"
            show-password-on="click"
            :input-props="{ autocomplete: 'current-password', enterkeyhint: 'done' }"
            :placeholder="$t('login.passwordPlaceholder')"
          >
            <template #prefix>
              <SvgIcon icon="lucide:lock" class="opacity-65" />
            </template>
          </NInput>
        </NFormItem>

        <div class="mt-2">
          <NButton
            type="primary"
            attr-type="submit"
            size="large"
            block
            :loading="loading"
          >
            {{ $t('login.loginButton') }}
          </NButton>
        </div>
      </NForm>

      <div class="sp-login-footer">
        Powered by
        <a
          href="https://github.com/liandu2024/AnGe-Panel"
          target="_blank"
          rel="noopener noreferrer"
          class="sp-login-link"
        >AnGe-Panel</a>
      </div>
    </main>
  </div>
</template>

<style scoped>
.sp-login-page {
  position: relative;
  min-height: 100vh;
  min-height: 100dvh;
  padding: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: var(--sp-canvas);
  color: var(--sp-ink);
  box-sizing: border-box;
  overflow: hidden;
}

.sp-login-page.is-clean {
  background-image: radial-gradient(var(--sp-border) 1px, transparent 1px);
  background-size: 24px 24px;
}

.sp-login-wallpaper-layer {
  position: fixed;
  inset: -80px;
  z-index: 0;
  background-size: cover;
  background-position: center;
  background-repeat: no-repeat;
  transform: translateZ(0);
  pointer-events: none;
}

.sp-login-wallpaper-mask {
  position: fixed;
  inset: 0;
  z-index: 1;
  background-color: var(--sp-wallpaper-mask-bg, rgba(0, 0, 0, 0));
  pointer-events: none;
  transition: background-color 220ms var(--sp-ease);
}

.sp-login-card {
  position: relative;
  z-index: 2;
  width: 100%;
  max-width: 400px;
  padding: 18px 28px 26px;
  border-radius: var(--sp-ui-radius);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
  box-shadow: var(--sp-shadow-lg);
  box-sizing: border-box;
  transition: border-radius var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease),
              border-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-login-card.is-wallpaper-card {
  background-color: rgba(255, 255, 255, 0.86);
  border-color: rgba(255, 255, 255, 0.55);
  backdrop-filter: blur(18px) saturate(140%);
  -webkit-backdrop-filter: blur(18px) saturate(140%);
}

:global(.dark) .sp-login-card.is-wallpaper-card {
  background-color: rgba(24, 30, 40, 0.82);
  border-color: rgba(255, 255, 255, 0.16);
}

.sp-login-card-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 18px;
}

.sp-login-ctrl-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  padding: 0 10px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  color: var(--sp-ink-secondary);
  font-size: 12.5px;
  line-height: 1;
  cursor: pointer;
  white-space: nowrap;
  transition: border-color var(--sp-dur-fast) var(--sp-ease),
              box-shadow var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease);
}

.sp-login-ctrl-btn:hover {
  border-color: var(--sp-accent);
  box-shadow: 0 0 8px var(--sp-hover-ring);
  color: var(--sp-ink);
}

.sp-login-ctrl-icon {
  width: 14px;
  height: 14px;
  flex-shrink: 0;
  opacity: 0.85;
}

.sp-login-ctrl-text {
  font-weight: 500;
}

.sp-login-ctrl-chevron {
  width: 12px;
  height: 12px;
  flex-shrink: 0;
  opacity: 0.6;
}

.sp-login-brand {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  margin-bottom: 24px;
}

.sp-login-mark {
  width: 52px;
  height: 52px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 12px;
}

.sp-login-logo-img {
  width: 52px;
  height: 52px;
  display: block;
  object-fit: contain;
}

.sp-login-title {
  margin: 0;
  font-size: 22px;
  font-weight: 600;
  letter-spacing: -0.02em;
  color: var(--sp-ink);
}

.sp-login-subtitle {
  margin: 6px 0 0;
  font-size: 13px;
  color: var(--sp-ink-muted);
}

.sp-login-footer {
  margin-top: 22px;
  text-align: center;
  font-size: 12px;
  color: var(--sp-ink-muted);
}

.sp-login-link {
  margin-left: 4px;
  color: var(--sp-ink-secondary);
  text-decoration: none;
  font-weight: 500;
}

.sp-login-link:hover {
  color: var(--sp-accent);
}

:global(.sp-login-menu-row) {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 108px;
}
</style>
