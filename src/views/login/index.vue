<script setup lang="ts">
import type { ButtonProps, InputInst, InputProps } from 'naive-ui'
import { NButton, NDropdown, NForm, NInput, useMessage, useOsTheme } from 'naive-ui'
import { computed, h, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { getLoginConfig, login } from '@/api'
import { useAppStore, useAuthStore, usePanelState } from '@/store'
import { router } from '@/router'
import i18n, { t } from '@/locales'
import { languageOptions } from '@/utils/defaultData'
import { isImeComposing, resetMobileViewportScale, toSafeCssUrl } from '@/utils/cmn'
import { isApiErrorNotified } from '@/utils/request/apiMessage'
import {
  renderCheckIcon,
  renderLanguageOptionIcon,
  renderThemeOptionIcon,
} from '@/utils/choiceIcons'
import type { Language, Theme } from '@/store/modules/app/helper'
import { resolveBackgroundImageSrc } from '@/store/modules/panel/helper'

const authStore = useAuthStore()
const appStore = useAppStore()
const panelState = usePanelState()
const osTheme = useOsTheme()
const ms = useMessage()
const loading = ref(false)
const publicVisitEnabled = ref(false)

const form = ref<Login.LoginReqest>({
  username: '',
  password: '',
})

const usernameInputRef = ref<InputInst | null>(null)
const passwordInputRef = ref<InputInst | null>(null)
const fieldErrors = reactive({
  username: '',
  password: '',
})
const fieldShake = reactive({
  username: false,
  password: false,
})
const isServerAuthError = ref(false)

function triggerFieldShake(field: 'username' | 'password') {
  fieldShake[field] = false
  requestAnimationFrame(() => {
    fieldShake[field] = true
    window.setTimeout(() => {
      fieldShake[field] = false
    }, 280)
  })
}

function handleUsernameUpdate() {
  if (fieldErrors.username)
    fieldErrors.username = ''
  if (isServerAuthError.value) {
    fieldErrors.password = ''
    isServerAuthError.value = false
  }
}

function handlePasswordUpdate() {
  if (fieldErrors.password)
    fieldErrors.password = ''
  if (isServerAuthError.value) {
    fieldErrors.username = ''
    isServerAuthError.value = false
  }
}

const isDark = computed(() => {
  if (appStore.theme === 'auto')
    return osTheme.value === 'dark'
  return appStore.theme === 'dark'
})

const loginInputThemeOverrides = computed<NonNullable<InputProps['themeOverrides']>>(() => {
  if (isDark.value) {
    return {
      heightLarge: '44px',
      fontSizeLarge: '14px',
      color: '#111318',
      colorFocus: '#0d0f14',
      textColor: '#f4f4f5',
      placeholderColor: '#636977',
      caretColor: '#14b8a6',
      border: '1px solid rgba(255, 255, 255, 0.085)',
      borderHover: '1px solid rgba(255, 255, 255, 0.17)',
      borderFocus: '1px solid rgba(20, 184, 166, 0.72)',
      boxShadowFocus: 'inset 0 1px 2px rgba(0, 0, 0, 0.42), 0 0 0 3px rgba(15, 118, 110, 0.24)',
      colorFocusError: '#282018',
      borderError: '1.5px solid #fb923c',
      borderHoverError: '1.5px solid #fb923c',
      borderFocusError: '1.5px solid #fb923c',
      boxShadowFocusError: 'inset 0 1px 2px rgba(0, 0, 0, 0.42), 0 0 0 3px rgba(251, 146, 60, 0.26)',
      caretColorError: '#fb923c',
      iconColor: '#71717a',
      suffixTextColor: '#71717a',
      paddingLarge: '0 13px',
    }
  }
  return {
    heightLarge: '44px',
    fontSizeLarge: '14px',
    color: '#ffffff',
    colorFocus: '#ffffff',
    textColor: '#18181b',
    placeholderColor: '#94a3b8',
    caretColor: '#0f766e',
    border: '1px solid #d8dee6',
    borderHover: '1px solid #bfc8d4',
    borderFocus: '1px solid #0f766e',
    boxShadowFocus: '0 0 0 3px rgba(15, 118, 110, 0.14)',
    colorFocusError: '#fff8f1',
    borderError: '1.5px solid #ea6a15',
    borderHoverError: '1.5px solid #ea6a15',
    borderFocusError: '1.5px solid #ea6a15',
    boxShadowFocusError: '0 0 0 3px rgba(234, 106, 21, 0.20)',
    caretColorError: '#ea6a15',
    iconColor: '#71717a',
    suffixTextColor: '#71717a',
    paddingLarge: '0 13px',
  }
})

const loginButtonThemeOverrides = computed<NonNullable<ButtonProps['themeOverrides']>>(() => ({
  heightLarge: '44px',
  fontSizeLarge: '16px',
}))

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

const CurrentThemeTriggerIcon = computed(() => () => renderThemeOptionIcon(appStore.theme, 14))
const CurrentLanguageTriggerIcon = computed(() => () => renderLanguageOptionIcon(appStore.language, 14))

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
      return h(
        'div',
        {
          class: 'sp-login-menu-row',
          style: active ? { color: 'var(--sp-accent)', fontWeight: '600' } : undefined,
        },
        [
          h('span', { class: 'sp-choice-icon-slot' }, [renderThemeOptionIcon(opt.key, 15)]),
          h('span', { class: 'flex-1' }, opt.text),
          active ? renderCheckIcon(14) : null,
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
          h('span', { class: 'sp-choice-icon-slot' }, [renderLanguageOptionIcon(opt.key, 15)]),
          h('span', { class: 'flex-1' }, opt.text),
          active ? renderCheckIcon(14) : null,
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

watch(
  () => i18n.global.locale,
  () => {
    const appName = t('common.appName') || 'AnGe-Panel'
    document.title = `${t('login.loginButton')} - ${appName}`
  },
  { immediate: true },
)

function handleFormEnter(e: KeyboardEvent) {
  if (!isImeComposing(e)) {
    e.preventDefault()
    handleSubmit()
  }
}

async function handleSubmit() {
  const username = form.value.username.trim()
  const password = form.value.password
  isServerAuthError.value = false
  fieldErrors.username = username ? '' : t('login.usernameRequired')
  fieldErrors.password = password ? '' : t('login.passwordRequired')

  if (fieldErrors.username || fieldErrors.password) {
    if (fieldErrors.username && fieldErrors.password)
      ms.warning(t('login.usernameAndPasswordRequired'))
    else if (fieldErrors.username)
      ms.warning(fieldErrors.username)
    else
      ms.warning(fieldErrors.password)

    if (fieldErrors.username)
      triggerFieldShake('username')
    if (fieldErrors.password)
      triggerFieldShake('password')
    nextTick(() => {
      if (fieldErrors.username)
        usernameInputRef.value?.focus()
      else if (fieldErrors.password)
        passwordInputRef.value?.focus()
    })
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
      isServerAuthError.value = true
      if (!isApiErrorNotified(res))
        ms.error(res.msg)
      const isAccountFieldErr = res.code === 1006 || res.code === 1004
      const isCredentialPairErr = res.code === 1003
      if (isAccountFieldErr) {
        fieldErrors.username = res.msg
        triggerFieldShake('username')
        nextTick(() => usernameInputRef.value?.focus())
      }
      else if (isCredentialPairErr) {
        fieldErrors.username = res.msg
        fieldErrors.password = res.msg
        triggerFieldShake('username')
        triggerFieldShake('password')
        nextTick(() => passwordInputRef.value?.focus())
      }
      else {
        fieldErrors.password = res.msg
        triggerFieldShake('password')
        nextTick(() => passwordInputRef.value?.focus())
      }
    }
  }
  catch {
    ms.error(t('common.networkError'))
  }
  finally {
    loading.value = false
  }
}

function handleVisitPublic() {
  resetMobileViewportScale(true)
  router.push({ path: '/' })
}

onMounted(() => {
  getLoginConfig().then((res) => {
    if (res.code === 0 && res.data) {
      publicVisitEnabled.value = Boolean(res.data.publicVisitEnabled)
      if (res.data.loginAppearance)
        panelState.applyLoginAppearance(res.data.loginAppearance)
    }
  }).catch(() => {
    // 保持默认或本地外观配置
  })
})
</script>

<template>
  <div
    class="sp-login-page"
    :class="[
      hasWallpaper ? 'is-wallpaper' : 'is-clean',
      isDark ? 'is-dark' : 'is-light',
    ]"
  >
    <!-- 背景层：自定义壁纸或纯净纯色画布（无顶部/底部暗角渐变过渡） -->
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

    <!-- 中央登录卡片 -->
    <main class="sp-login-card">
      <!-- 卡片顶部轻量化工具栏：左主题选择，右三语选择 -->
      <header class="sp-login-card-toolbar">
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
            <span class="sp-login-ctrl-icon-slot">
              <component :is="CurrentThemeTriggerIcon" />
            </span>
            <span class="sp-login-ctrl-text">{{ currentThemeLabel }}</span>
            <svg
              viewBox="0 0 16 16"
              fill="none"
              stroke="currentColor"
              stroke-width="1.65"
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
            <span class="sp-login-ctrl-icon-slot">
              <component :is="CurrentLanguageTriggerIcon" />
            </span>
            <span class="sp-login-ctrl-text">{{ currentLanguageLabel }}</span>
            <svg
              viewBox="0 0 16 16"
              fill="none"
              stroke="currentColor"
              stroke-width="1.65"
              class="sp-login-ctrl-chevron"
              aria-hidden="true"
            >
              <path d="M4.5 6.5 8 10l3.5-3.5" stroke-linecap="round" stroke-linejoin="round" />
            </svg>
          </button>
        </NDropdown>
      </header>

      <div class="sp-login-brand">
        <div class="sp-login-mark" aria-hidden="true">
          <svg viewBox="0 0 512 512" width="46" height="46" fill="none" class="sp-login-logo-img">
            <defs>
              <linearGradient id="ange-login-teal" x1="256.35" y1="60" x2="463.55" y2="452" gradientUnits="userSpaceOnUse">
                <stop offset="0%" :stop-color="isDark ? '#2DD4BF' : '#14B8A6'" />
                <stop offset="52%" stop-color="#0F766E" />
                <stop offset="100%" stop-color="#115E59" />
              </linearGradient>
            </defs>
            <path
              d="M188.03 80.16C193.35 67.84 205.39 60 218.83 60H254.11C264.75 60 272.03 70.64 268.11 80.44L135.67 430.72C130.77 443.6 118.45 452 104.59 452H70.99C51.39 452 38.37 431.56 46.63 413.64L188.03 80.16Z"
              :fill="isDark ? '#F1F5F9' : '#18181B'"
            />
            <path
              d="M286.59 71.76C290.09 64.62 297.37 60 305.35 60H316.27C329.71 60 341.89 67.84 347.21 80.16L466.07 412.52C473.63 431 460.19 452 440.17 452H217.15C198.59 452 183.55 436.96 183.55 418.4V396C183.55 377.44 198.59 362.4 217.15 362.4H344.27L261.39 156.88C258.59 150.02 258.87 142.18 261.95 135.46L286.59 71.76Z"
              fill="url(#ange-login-teal)"
            />
          </svg>
        </div>
        <h1 class="sp-login-title">
          {{ $t('common.appName') }}
        </h1>
        <p class="sp-login-subtitle">
          {{ $t('login.subtitle') }}
        </p>
      </div>

      <template v-if="publicVisitEnabled">
        <div class="sp-login-public-wrap">
          <button
            type="button"
            class="sp-login-public-btn"
            @click="handleVisitPublic"
          >
            <svg
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.75"
              stroke-linecap="round"
              stroke-linejoin="round"
              class="sp-login-public-icon"
              aria-hidden="true"
            >
              <circle cx="12" cy="12" r="9" />
              <path d="M3.6 9h16.8M3.6 15h16.8" />
              <path d="M12 3a13.5 13.5 0 0 1 0 18M12 3a13.5 13.5 0 0 0 0 18" />
            </svg>
            <span>{{ $t('login.visitPublicSpace') }}</span>
            <svg
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.8"
              stroke-linecap="round"
              stroke-linejoin="round"
              class="sp-login-public-arrow"
              aria-hidden="true"
            >
              <path d="M5 12h14M13 6l6 6-6 6" />
            </svg>
          </button>
        </div>

        <div class="sp-login-or-divider" role="separator" :aria-label="$t('login.orDivider')">
          <span>{{ $t('login.orDivider') }}</span>
        </div>
      </template>

      <div v-else class="sp-login-divider" aria-hidden="true" />

      <NForm
        :model="form"
        :show-label="false"
        class="sp-login-form"
        @submit.prevent="handleSubmit"
        @keydown.enter="handleFormEnter"
      >
        <div class="sp-login-field">
          <label for="sp-login-username" class="sp-login-field-label">
            {{ $t('common.username') }}
          </label>
          <NInput
            ref="usernameInputRef"
            v-model:value="form.username"
            size="large"
            class="sp-login-input"
            :class="{ 'sp-field-error-shake': fieldShake.username }"
            :status="fieldErrors.username ? 'error' : undefined"
            :theme-overrides="loginInputThemeOverrides"
            :input-props="{
              'id': 'sp-login-username',
              'name': 'username',
              'autocomplete': 'username',
              'autocorrect': 'off',
              'autocapitalize': 'none',
              'spellcheck': false,
              'enterkeyhint': 'next',
              'aria-invalid': fieldErrors.username ? 'true' : undefined,
            }"
            :placeholder="$t('login.usernamePlaceholder')"
            @update:value="handleUsernameUpdate"
          >
            <template #prefix>
              <svg
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.65"
                stroke-linecap="round"
                stroke-linejoin="round"
                class="sp-login-input-icon"
                aria-hidden="true"
              >
                <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2" />
                <circle cx="12" cy="7" r="4" />
              </svg>
            </template>
          </NInput>
        </div>

        <div class="sp-login-field">
          <label for="sp-login-password" class="sp-login-field-label">
            {{ $t('common.password') }}
          </label>
          <NInput
            ref="passwordInputRef"
            v-model:value="form.password"
            size="large"
            type="password"
            show-password-on="click"
            class="sp-login-input"
            :class="{ 'sp-field-error-shake': fieldShake.password }"
            :status="fieldErrors.password ? 'error' : undefined"
            :theme-overrides="loginInputThemeOverrides"
            :input-props="{
              'id': 'sp-login-password',
              'name': 'password',
              'autocomplete': 'current-password',
              'enterkeyhint': 'done',
              'aria-invalid': fieldErrors.password ? 'true' : undefined,
            }"
            :placeholder="$t('login.passwordPlaceholder')"
            @update:value="handlePasswordUpdate"
          >
            <template #prefix>
              <svg
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.65"
                stroke-linecap="round"
                stroke-linejoin="round"
                class="sp-login-input-icon"
                aria-hidden="true"
              >
                <rect x="3" y="11" width="18" height="11" rx="2" ry="2" />
                <path d="M7 11V7a5 5 0 0 1 10 0v4" />
              </svg>
            </template>
          </NInput>
        </div>

        <div class="sp-login-submit-wrap">
          <NButton
            type="primary"
            attr-type="submit"
            size="large"
            block
            class="sp-login-submit-btn"
            :theme-overrides="loginButtonThemeOverrides"
            :loading="loading"
          >
            {{ $t('login.loginButton') }}
          </NButton>
        </div>
      </NForm>

      <footer class="sp-login-footer">
        <span>Powered by</span>
        <a
          href="https://github.com/liandu2024/AnGe-Panel"
          target="_blank"
          rel="noopener noreferrer"
          class="sp-login-link"
        >AnGe-Panel</a>
      </footer>
    </main>
  </div>
</template>

<style scoped>
.sp-login-page {
  --sp-login-card-bg: #ffffff;
  --sp-login-card-border: #d8dee6;
  --sp-login-divider: #eaedf2;
  --sp-login-title: #18181b;
  --sp-login-subtitle: #52525b;
  --sp-login-label: #52525b;
  --sp-login-input-bg: #ffffff;
  --sp-login-input-bg-focus: #ffffff;
  --sp-login-autofill-bg: #ffffff;
  --sp-login-input-border: #d8dee6;
  --sp-login-input-border-hover: #bfc8d4;
  --sp-login-input-border-focus: #0f766e;
  --sp-login-input-ring: 0 0 0 3px rgba(15, 118, 110, 0.14);
  --sp-login-input-error-bg: #fff8f1;
  --sp-login-input-error-ring: 0 0 0 3px rgba(234, 106, 21, 0.20);
  --sp-login-input-text: #18181b;
  --sp-login-input-placeholder: #94a3b8;
  --sp-login-input-icon: #71717a;
  --sp-login-pill-bg: rgba(15, 23, 42, 0.035);
  --sp-login-pill-bg-hover: rgba(15, 23, 42, 0.065);
  --sp-login-pill-border: rgba(15, 23, 42, 0.09);
  --sp-login-pill-border-hover: rgba(15, 118, 110, 0.36);
  --sp-login-pill-text: #52525b;
  --sp-login-pill-text-hover: #18181b;
  --sp-login-footer: #71717a;
  --sp-login-link: #52525b;
  --sp-login-control-radius: min(var(--sp-ui-radius-sm, 12px), 20px);

  position: relative;
  min-height: 100vh;
  min-height: 100dvh;
  padding: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: var(--sp-canvas, #e2e8f0);
  color: var(--sp-login-title);
  box-sizing: border-box;
  overflow: hidden;
}

.sp-login-page.is-light.is-wallpaper {
  --sp-login-card-bg: rgba(255, 255, 255, 0.84);
  --sp-login-card-border: rgba(15, 23, 42, 0.14);
  --sp-login-divider: rgba(15, 23, 42, 0.08);
}

.sp-login-page.is-dark {
  --sp-login-card-bg: #1b222d;
  --sp-login-card-border: rgba(255, 255, 255, 0.12);
  --sp-login-divider: rgba(255, 255, 255, 0.08);
  --sp-login-title: #f4f4f5;
  --sp-login-subtitle: #a1a1aa;
  --sp-login-label: #a1a1aa;
  --sp-login-input-bg: #10141b;
  --sp-login-input-bg-focus: #0c1016;
  --sp-login-autofill-bg: #10141b;
  --sp-login-input-border: rgba(255, 255, 255, 0.08);
  --sp-login-input-border-hover: rgba(255, 255, 255, 0.15);
  --sp-login-input-border-focus: rgba(20, 184, 166, 0.68);
  --sp-login-input-ring: inset 0 1px 2px rgba(0, 0, 0, 0.42), 0 0 0 3px rgba(15, 118, 110, 0.22);
  --sp-login-input-error-bg: #282018;
  --sp-login-input-error-ring: inset 0 1px 2px rgba(0, 0, 0, 0.42), 0 0 0 3px rgba(251, 146, 60, 0.26);
  --sp-login-input-text: #f4f4f5;
  --sp-login-input-placeholder: #5c6270;
  --sp-login-input-icon: #71717a;
  --sp-login-pill-bg: rgba(255, 255, 255, 0.045);
  --sp-login-pill-bg-hover: rgba(255, 255, 255, 0.085);
  --sp-login-pill-border: rgba(255, 255, 255, 0.09);
  --sp-login-pill-border-hover: rgba(255, 255, 255, 0.18);
  --sp-login-pill-text: #a1a1aa;
  --sp-login-pill-text-hover: #f4f4f5;
  --sp-login-footer: #636977;
  --sp-login-link: #8f97a6;

  background-color: var(--sp-canvas, #0a0d12);
}

.sp-login-page.is-dark.is-wallpaper {
  --sp-login-card-bg: rgba(20, 22, 27, 0.78);
  --sp-login-card-border: rgba(255, 255, 255, 0.14);
}

/* 背景层（大外扩防止高模糊度下顶部与底部产生边缘羽化过渡带） */
.sp-login-wallpaper-layer {
  position: absolute;
  inset: -160px;
  z-index: 0;
  background-size: cover;
  background-position: center;
  background-repeat: no-repeat;
  transform: translateZ(0);
  pointer-events: none;
}

.sp-login-wallpaper-mask {
  position: absolute;
  inset: 0;
  z-index: 1;
  background-color: var(--sp-wallpaper-mask-bg, rgba(0, 0, 0, 0));
  pointer-events: none;
  transition: background-color 220ms var(--sp-ease);
}

/* 卡片顶部轻量化工具栏 */
.sp-login-card-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 16px;
}

.sp-login-ctrl-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 32px;
  padding: 0 12px;
  border-radius: var(--sp-ui-radius-pill, 999px);
  border: 1px solid var(--sp-login-pill-border);
  background-color: var(--sp-login-pill-bg);
  color: var(--sp-login-pill-text);
  font-size: 12px;
  font-weight: 500;
  line-height: 1;
  letter-spacing: -0.01em;
  cursor: pointer;
  white-space: nowrap;
  transition:
    border-color var(--sp-dur-fast) var(--sp-ease),
    background-color var(--sp-dur-fast) var(--sp-ease),
    color var(--sp-dur-fast) var(--sp-ease),
    transform var(--sp-dur-fast) var(--sp-ease);
}

.sp-login-ctrl-btn:hover {
  border-color: var(--sp-login-pill-border-hover);
  background-color: var(--sp-login-pill-bg-hover);
  color: var(--sp-login-pill-text-hover);
}

.sp-login-ctrl-btn:active {
  transform: scale(0.98);
}

.sp-login-ctrl-icon-slot {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.sp-login-ctrl-text {
  font-weight: 500;
}

.sp-login-ctrl-chevron {
  width: 12px;
  height: 12px;
  flex-shrink: 0;
  opacity: 0.62;
}

/* 中央登录卡片（上下左右四边统一 24px 内边距） */
.sp-login-card {
  position: relative;
  z-index: 10;
  width: 100%;
  max-width: 392px;
  padding: 24px;
  border-radius: var(--sp-ui-radius, 16px);
  border: 1px solid var(--sp-login-card-border);
  background-color: var(--sp-login-card-bg);
  box-shadow: none;
  backdrop-filter: blur(22px) saturate(135%);
  -webkit-backdrop-filter: blur(22px) saturate(135%);
  box-sizing: border-box;
  transition:
    border-radius var(--sp-dur-fast) var(--sp-ease),
    background-color var(--sp-dur-fast) var(--sp-ease),
    border-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-login-brand {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
}

.sp-login-mark {
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 12px;
}

.sp-login-logo-img {
  width: 46px;
  height: 46px;
  display: block;
}

.sp-login-title {
  margin: 0;
  font-size: 22px;
  font-weight: 600;
  line-height: 1.3;
  letter-spacing: -0.025em;
  color: var(--sp-login-title);
}

.sp-login-subtitle {
  margin: 6px 0 0;
  font-size: 13px;
  line-height: 1.5;
  color: var(--sp-login-subtitle);
}

.sp-login-divider {
  width: 100%;
  height: 1px;
  margin: 16px 0;
  background-color: var(--sp-login-divider);
}

.sp-login-public-wrap {
  margin-top: 18px;
}

.sp-login-public-btn {
  width: 100%;
  height: 44px;
  padding: 0 16px;
  border-radius: var(--sp-login-control-radius);
  border: 1px solid rgba(15, 118, 110, 0.24);
  background-color: rgba(15, 118, 110, 0.08);
  color: #0f766e;
  font-size: 14px;
  font-weight: 600;
  letter-spacing: 0.01em;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  cursor: pointer;
  transition:
    background-color var(--sp-dur-fast) var(--sp-ease),
    border-color var(--sp-dur-fast) var(--sp-ease),
    color var(--sp-dur-fast) var(--sp-ease),
    transform var(--sp-dur-fast) var(--sp-ease);
}

.sp-login-public-btn:hover {
  background-color: rgba(15, 118, 110, 0.14);
  border-color: rgba(15, 118, 110, 0.42);
}

.sp-login-public-btn:active {
  transform: scale(0.99);
}

.sp-login-public-btn:focus-visible {
  outline: none;
  box-shadow: var(--sp-login-input-ring);
}

.sp-login-page.is-dark .sp-login-public-btn {
  border-color: rgba(20, 184, 166, 0.28);
  background-color: rgba(20, 184, 166, 0.11);
  color: #2dd4bf;
}

.sp-login-page.is-dark .sp-login-public-btn:hover {
  border-color: rgba(20, 184, 166, 0.48);
  background-color: rgba(20, 184, 166, 0.18);
}

.sp-login-public-icon {
  width: 16px;
  height: 16px;
  flex-shrink: 0;
}

.sp-login-public-arrow {
  width: 14px;
  height: 14px;
  flex-shrink: 0;
  opacity: 0.78;
  transition: transform var(--sp-dur-fast) var(--sp-ease);
}

.sp-login-public-btn:hover .sp-login-public-arrow {
  transform: translateX(2px);
}

.sp-login-or-divider {
  display: flex;
  align-items: center;
  gap: 12px;
  margin: 14px 0;
  color: var(--sp-login-footer);
  font-size: 11.5px;
  font-weight: 500;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  user-select: none;
}

.sp-login-or-divider::before,
.sp-login-or-divider::after {
  content: '';
  flex: 1;
  height: 1px;
  background-color: var(--sp-login-divider);
}

/* 表单与上置标签（统一 16px 字段块距 / 8px 标签与输入框间距） */
.sp-login-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.sp-login-field {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.sp-login-field-label {
  display: block;
  font-size: 12.5px;
  font-weight: 500;
  line-height: 1.35;
  letter-spacing: 0.01em;
  color: var(--sp-login-label);
  user-select: none;
}

.sp-login-input-icon {
  width: 16px;
  height: 16px;
  color: var(--sp-login-input-icon);
  flex-shrink: 0;
}

/* 统一凹陷输入框 & 彻底消除浏览器 Autofill 拼接色差 */
.sp-login-page :deep(.sp-login-input.n-input) {
  --n-height: 44px;
  --n-font-size: 14px;
  --n-border-radius: var(--sp-login-control-radius);
  --n-color: var(--sp-login-input-bg);
  --n-color-focus: var(--sp-login-input-bg-focus);
  --n-border: 1px solid var(--sp-login-input-border);
  --n-border-hover: 1px solid var(--sp-login-input-border-hover);
  --n-border-focus: 1px solid var(--sp-login-input-border-focus);
  --n-box-shadow-focus: var(--sp-login-input-ring);
  --n-text-color: var(--sp-login-input-text);
  --n-placeholder-color: var(--sp-login-input-placeholder);
  --n-caret-color: #14b8a6;
  --n-icon-color: var(--sp-login-input-icon);
  --n-suffix-text-color: var(--sp-login-input-icon);
  --n-padding-left: 13px;
  --n-padding-right: 13px;
  border-radius: var(--sp-login-control-radius) !important;
  background-color: var(--sp-login-input-bg) !important;
  overflow: hidden;
}

.sp-login-page :deep(.sp-login-input.n-input.n-input--focus) {
  background-color: var(--sp-login-input-bg-focus) !important;
}

.sp-login-page :deep(.sp-login-input.n-input.n-input--error-status) {
  background-color: var(--sp-login-input-error-bg) !important;
  --n-color: var(--sp-login-input-error-bg);
  --n-color-focus: var(--sp-login-input-error-bg);
  --n-border-error: 1.5px solid var(--sp-field-warn);
  --n-border-hover-error: 1.5px solid var(--sp-field-warn);
  --n-border-focus-error: 1.5px solid var(--sp-field-warn);
  --n-box-shadow-focus-error: var(--sp-login-input-error-ring);
  --n-caret-color-error: var(--sp-field-warn);
  box-shadow: 0 0 0 2px var(--sp-field-warn-tint);
}

.sp-login-page :deep(.sp-login-input.n-input.n-input--error-status:hover),
.sp-login-page :deep(.sp-login-input.n-input.n-input--error-status.n-input--focus) {
  background-color: var(--sp-login-input-error-bg) !important;
  box-shadow: var(--sp-login-input-error-ring);
}

.sp-login-page.is-dark :deep(.sp-login-input.n-input.n-input--error-status) {
  box-shadow: inset 0 1px 2px rgba(0, 0, 0, 0.36), 0 0 0 2px var(--sp-field-warn-tint);
}

.sp-login-page.is-dark :deep(.sp-login-input.n-input.n-input--error-status:hover),
.sp-login-page.is-dark :deep(.sp-login-input.n-input.n-input--error-status.n-input--focus) {
  box-shadow: var(--sp-login-input-error-ring);
}

.sp-login-page :deep(.sp-login-input .n-input-wrapper) {
  border-radius: var(--sp-login-control-radius) !important;
}

.sp-login-page.is-dark :deep(.sp-login-input.n-input) {
  box-shadow: inset 0 1px 2px rgba(0, 0, 0, 0.36);
}

.sp-login-page.is-dark :deep(.sp-login-input.n-input:not(.n-input--disabled):hover) {
  box-shadow: inset 0 1px 2px rgba(0, 0, 0, 0.36);
}

.sp-login-page :deep(.sp-login-input .n-input__prefix) {
  margin-right: 10px;
}

.sp-login-page :deep(.sp-login-input .n-input__suffix) {
  margin-left: 8px;
}

.sp-login-page :deep(.sp-login-input .n-input__eye) {
  color: var(--sp-login-input-icon);
  transition: color var(--sp-dur-fast) var(--sp-ease);
}

.sp-login-page :deep(.sp-login-input .n-input__eye:hover) {
  color: var(--sp-login-input-text);
}

.sp-login-page :deep(.sp-login-input input:-webkit-autofill),
.sp-login-page :deep(.sp-login-input input:-webkit-autofill:hover),
.sp-login-page :deep(.sp-login-input input:-webkit-autofill:focus),
.sp-login-page :deep(.sp-login-input input:-webkit-autofill:active) {
  -webkit-text-fill-color: var(--sp-login-input-text) !important;
  caret-color: var(--sp-login-input-text);
  -webkit-box-shadow: 0 0 0 1000px var(--sp-login-autofill-bg) inset !important;
  box-shadow: 0 0 0 1000px var(--sp-login-autofill-bg) inset !important;
  transition: background-color 99999s ease-in-out 0s;
}

/* 登录主按钮（颜色与质感完全继承全局统一主按钮样式，此处仅保留登录尺寸与圆角联动） */
.sp-login-submit-wrap {
  margin-top: 0;
}

.sp-login-page :deep(.sp-login-submit-btn.n-button) {
  height: 44px;
  font-size: 16px;
  letter-spacing: 0.04em;
  border-radius: var(--sp-login-control-radius) !important;
  --n-border-radius: var(--sp-login-control-radius);
}

/* 底部版权 */
.sp-login-footer {
  margin-top: 16px;
  text-align: center;
  font-size: 11.5px;
  line-height: 1.4;
  letter-spacing: 0.01em;
  color: var(--sp-login-footer);
}

.sp-login-link {
  margin-left: 4px;
  color: var(--sp-login-link);
  text-decoration: none;
  font-weight: 500;
  transition: color var(--sp-dur-fast) var(--sp-ease);
}

.sp-login-link:hover {
  color: var(--sp-accent);
}

:global(.sp-login-menu-row) {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 118px;
}
</style>
