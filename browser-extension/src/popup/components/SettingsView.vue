<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import type { DetectedPanelTab, PanelSession, ResolvedLang } from '@/shared/types'
import { translate } from '@/shared/i18n'

const props = defineProps<{
  lang: ResolvedLang
  session: PanelSession | null
  lastPanelOrigin: string
  scanTabs: () => Promise<DetectedPanelTab[]>
  switchDetected: (candidate: DetectedPanelTab) => Promise<{ ok: boolean; error?: string }>
  connectManual: (payload: {
    origin: string
    username: string
    password: string
    verificationId?: string
    vcode?: string
  }) => Promise<{ ok: boolean; errorKind?: string; errorCode?: number; errorData?: { verificationId?: string }; error?: string }>
}>()

const emit = defineEmits<{
  (e: 'back'): void
  (e: 'open-panel'): void
  (e: 'disconnect'): void
}>()

const t = (key: Parameters<typeof translate>[1], params?: Record<string, string | number>) =>
  translate(props.lang, key, params)

const scanning = ref(false)
const detectedTabs = ref<DetectedPanelTab[]>([])
const switchingKey = ref('')

const panelUrl = ref(props.session?.origin || props.lastPanelOrigin || '')
const username = ref('')
const password = ref('')
const verificationId = ref('')
const vcode = ref('')
const captchaNonce = ref(0)

const connecting = ref(false)
const formError = ref('')
const invalidField = ref<'' | 'url' | 'credentials' | 'captcha'>('')

const normalizedOriginForCaptcha = computed(() => {
  const raw = panelUrl.value.trim()
  if (!raw)
    return ''
  try {
    const u = new URL(/^https?:\/\//i.test(raw) ? raw : `https://${raw}`)
    return u.origin
  }
  catch {
    return ''
  }
})

const captchaImgSrc = computed(() => {
  if (!verificationId.value || !normalizedOriginForCaptcha.value)
    return ''
  return `${normalizedOriginForCaptcha.value}/api/captcha/getImageByCaptchaId/${encodeURIComponent(verificationId.value)}/130/38?t=${captchaNonce.value}`
})

watch(
  () => [props.session?.origin, props.lastPanelOrigin] as const,
  ([cur, last]) => {
    if (!panelUrl.value && (cur || last)) {
      panelUrl.value = cur || last || ''
    }
  },
)

function isSameAsCurrent(tab: DetectedPanelTab): boolean {
  if (!props.session)
    return false
  return props.session.origin === tab.origin && props.session.token === tab.token
}

async function runScan() {
  scanning.value = true
  try {
    detectedTabs.value = await props.scanTabs()
  }
  finally {
    scanning.value = false
  }
}

async function handleSwitchCandidate(tab: DetectedPanelTab) {
  if (switchingKey.value || isSameAsCurrent(tab))
    return
  const key = `${tab.origin}|${tab.token}`
  switchingKey.value = key
  formError.value = ''
  try {
    const res = await props.switchDetected(tab)
    if (!res.ok) {
      formError.value = res.error || t('errUnknown')
    }
  }
  finally {
    switchingKey.value = ''
  }
}

function refreshCaptcha() {
  captchaNonce.value += 1
}

function clearFormError() {
  formError.value = ''
  invalidField.value = ''
}

async function handleManualConnect() {
  if (connecting.value)
    return
  clearFormError()

  const rawUrl = panelUrl.value.trim()
  let parsedOrigin = ''
  try {
    const u = new URL(/^https?:\/\//i.test(rawUrl) ? rawUrl : `https://${rawUrl}`)
    if (u.protocol !== 'http:' && u.protocol !== 'https:')
      throw new Error('invalid')
    parsedOrigin = u.origin
  }
  catch {
    invalidField.value = 'url'
    formError.value = t('errInvalidPanelUrl')
    return
  }

  if (!username.value.trim() || !password.value) {
    invalidField.value = 'credentials'
    formError.value = t('errCredentialsRequired')
    return
  }

  if (verificationId.value && !vcode.value.trim()) {
    invalidField.value = 'captcha'
    formError.value = t('errCaptchaRequired')
    return
  }

  connecting.value = true
  try {
    const res = await props.connectManual({
      origin: parsedOrigin,
      username: username.value.trim(),
      password: password.value,
      verificationId: verificationId.value || undefined,
      vcode: vcode.value.trim() || undefined,
    })

    if (!res.ok) {
      if (res.errorCode === 1101) {
        const nextVerId = res.errorData?.verificationId || ''
        if (nextVerId) {
          verificationId.value = nextVerId
          vcode.value = ''
          refreshCaptcha()
        }
        invalidField.value = 'captcha'
        formError.value = t('errCaptchaRequired')
        return
      }
      if (res.errorCode === 1102) {
        vcode.value = ''
        refreshCaptcha()
        invalidField.value = 'captcha'
        formError.value = t('errCaptchaFailed')
        return
      }
      if (res.errorCode === 1003) {
        invalidField.value = 'credentials'
        formError.value = t('errLoginFailed')
        if (verificationId.value) {
          vcode.value = ''
          refreshCaptcha()
        }
        return
      }
      formError.value = res.errorKind === 'network'
        ? t('errNetwork')
        : (res.error || t('errUnknown'))
      return
    }
  }
  finally {
    connecting.value = false
  }
}

onMounted(() => {
  void runScan()
})
</script>

<template>
  <div class="settings-view">
    <!-- 顶部子页面栏（完全对齐同步收藏夹与主站弹窗头） -->
    <header class="sub-header">
      <div class="sub-header-left">
        <button type="button" class="ghost-icon-btn" :aria-label="t('backToQuickAdd')" @click="emit('back')">
          <svg class="icon-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
            <polyline points="15 18 9 12 15 6" />
          </svg>
        </button>
        <h1 class="sub-title">{{ t('settingsTitle') }}</h1>
      </div>
    </header>

    <div class="settings-body">
      <!-- 1. 当前连接状态 -->
      <section class="settings-section">
        <div class="section-head">
          <span class="field-label">{{ t('currentConnection') }}</span>
        </div>

        <div v-if="session" class="conn-card">
          <div class="conn-info">
            <div class="conn-title-row">
              <span class="status-dot" />
              <span class="conn-origin tabular" :title="session.origin">{{ session.origin }}</span>
            </div>
            <div class="conn-user">{{ t('connectedAs', { user: session.username }) }}</div>
          </div>
          <div class="conn-actions">
            <button type="button" class="mini-btn" @click="emit('open-panel')">
              {{ t('openShort') }}
            </button>
            <button type="button" class="mini-btn is-danger" @click="emit('disconnect')">
              {{ t('disconnectShort') }}
            </button>
          </div>
        </div>
        <div v-else class="empty-hint-box">
          {{ t('notConnectedStatus') }}
        </div>
      </section>

      <!-- 2. 自动检测已打开的 AnGe-Panel 站点 -->
      <section class="settings-section">
        <div class="section-head">
          <span class="field-label">{{ t('detectedPanelsTitle') }}</span>
          <button type="button" class="text-action-btn" :disabled="scanning" @click="runScan">
            {{ t('detectRefresh') }}
          </button>
        </div>

        <div v-if="scanning" class="empty-hint-box">
          {{ t('detectingPanels') }}
        </div>
        <div v-else-if="detectedTabs.length === 0" class="empty-hint-box">
          {{ t('noDetectedPanels') }}
        </div>
        <div v-else class="detected-list">
          <div v-for="item in detectedTabs" :key="`${item.origin}|${item.token}`" class="detected-row">
            <div class="detected-meta">
              <div class="detected-origin tabular" :title="item.origin">{{ item.origin }}</div>
              <div v-if="item.username" class="detected-user">{{ item.username }}</div>
            </div>
            <span v-if="isSameAsCurrent(item)" class="active-pill">{{ t('currentBadge') }}</span>
            <button
              v-else
              type="button"
              class="mini-btn is-accent"
              :disabled="Boolean(switchingKey)"
              @click="handleSwitchCandidate(item)"
            >
              {{ t('switchToPanel') }}
            </button>
          </div>
        </div>
      </section>

      <!-- 3. 手动配置 / 切换 AnGe-Panel 站点 -->
      <form class="settings-section manual-form" @submit.prevent="handleManualConnect">
        <div class="section-head">
          <span class="field-label">{{ t('manualConfigTitle') }}</span>
        </div>

        <div class="field-group">
          <label class="sub-label" for="settings-panel-url">{{ t('panelUrlLabel') }}</label>
          <input
            id="settings-panel-url"
            v-model="panelUrl"
            type="url"
            class="field-input"
            :class="{ 'is-error': invalidField === 'url' }"
            :placeholder="t('panelUrlPlaceholder')"
            autocomplete="url"
            spellcheck="false"
            @input="clearFormError"
          />
        </div>

        <div class="field-row-2">
          <div class="field-group">
            <label class="sub-label" for="settings-username">{{ t('accountLabel') }}</label>
            <input
              id="settings-username"
              v-model="username"
              type="text"
              class="field-input"
              :class="{ 'is-error': invalidField === 'credentials' }"
              :placeholder="t('accountPlaceholder')"
              autocomplete="username"
              @input="clearFormError"
            />
          </div>
          <div class="field-group">
            <label class="sub-label" for="settings-password">{{ t('passwordLabel') }}</label>
            <input
              id="settings-password"
              v-model="password"
              type="password"
              class="field-input"
              :class="{ 'is-error': invalidField === 'credentials' }"
              :placeholder="t('passwordPlaceholder')"
              autocomplete="current-password"
              @input="clearFormError"
            />
          </div>
        </div>

        <!-- 仅当站点启用登录验证码时按需展示 -->
        <div v-if="verificationId && captchaImgSrc" class="field-group">
          <label class="sub-label" for="settings-captcha">{{ t('captchaLabel') }}</label>
          <div class="captcha-row">
            <input
              id="settings-captcha"
              v-model="vcode"
              type="text"
              class="field-input"
              :class="{ 'is-error': invalidField === 'captcha' }"
              :placeholder="t('captchaPlaceholder')"
              maxlength="6"
              autocomplete="off"
              @input="clearFormError"
            />
            <button
              type="button"
              class="captcha-btn"
              :title="t('captchaRefreshTip')"
              @click="refreshCaptcha"
            >
              <img :src="captchaImgSrc" alt="captcha" class="captcha-img" />
            </button>
          </div>
        </div>

        <p v-if="formError" class="form-error-text" role="alert">{{ formError }}</p>

        <button type="submit" class="btn-primary" :disabled="connecting">
          {{ connecting ? t('connectingBtn') : t('connectSaveBtn') }}
        </button>
      </form>
    </div>
  </div>
</template>

<style scoped>
.settings-view {
  display: flex;
  flex-direction: column;
  max-height: 580px;
}

.sub-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 16px 14px;
  border-bottom: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
}

.sub-header-left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.sub-title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  line-height: 1.4;
  letter-spacing: -0.015em;
  color: var(--sp-ink);
}

.settings-body {
  padding: 14px 16px 16px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  overflow-y: auto;
}

.settings-section {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.field-label {
  font-size: 12.5px;
  font-weight: 500;
  line-height: 1.4;
  color: var(--sp-ink-secondary);
}

.sub-label {
  font-size: 12px;
  font-weight: 500;
  line-height: 1.35;
  color: var(--sp-ink-secondary);
}

.text-action-btn {
  font-size: 12.5px;
  font-weight: 500;
  color: var(--sp-accent);
  transition: color var(--sp-dur-fast) var(--sp-ease), opacity var(--sp-dur-fast) var(--sp-ease);
}

.text-action-btn:hover:not(:disabled) {
  color: var(--sp-accent-hover);
}

.text-action-btn:disabled {
  opacity: 0.5;
}

.conn-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 12px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
}

.conn-info {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.conn-title-row {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
}

.status-dot {
  width: 7px;
  height: 7px;
  border-radius: var(--sp-ui-radius-pill);
  background-color: var(--sp-emerald);
  flex-shrink: 0;
}

.conn-origin {
  font-size: 12.5px;
  font-weight: 500;
  color: var(--sp-ink);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.conn-user {
  font-size: 11.5px;
  color: var(--sp-ink-muted);
  padding-left: 14px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.conn-actions {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}

.mini-btn {
  height: 28px;
  padding: 0 10px;
  border-radius: var(--sp-ui-radius-xs);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
  color: var(--sp-ink-secondary);
  font-size: 12px;
  font-weight: 500;
  white-space: nowrap;
  transition:
    border-color var(--sp-dur-fast) var(--sp-ease),
    background-color var(--sp-dur-fast) var(--sp-ease),
    color var(--sp-dur-fast) var(--sp-ease);
}

.mini-btn:hover:not(:disabled) {
  border-color: var(--sp-hover-border);
  color: var(--sp-accent);
}

.mini-btn.is-accent {
  border-color: var(--sp-accent);
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
}

.mini-btn.is-accent:hover:not(:disabled) {
  background-color: var(--sp-btn-primary-bg);
  color: #FFFFFF;
}

.mini-btn.is-danger:hover:not(:disabled) {
  border-color: var(--sp-crimson);
  background-color: var(--sp-crimson-bg);
  color: var(--sp-crimson);
}

.empty-hint-box {
  padding: 10px 12px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  font-size: 12px;
  color: var(--sp-ink-muted);
}

.detected-list {
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  overflow: hidden;
}

.detected-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 12px;
}

.detected-row + .detected-row {
  border-top: 1px solid var(--sp-border);
}

.detected-meta {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
}

.detected-origin {
  font-size: 12.5px;
  font-weight: 500;
  color: var(--sp-ink);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.detected-user {
  font-size: 11px;
  color: var(--sp-ink-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.active-pill {
  padding: 2px 8px;
  border-radius: var(--sp-ui-radius-xs);
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
  font-size: 11px;
  font-weight: 600;
  white-space: nowrap;
  flex-shrink: 0;
}

.manual-form {
  padding-top: 12px;
  border-top: 1px solid var(--sp-border);
  gap: 10px;
}

.field-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.field-row-2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

.captcha-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.captcha-btn {
  width: 116px;
  height: 38px;
  flex-shrink: 0;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
  overflow: hidden;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.captcha-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.form-error-text {
  margin: 0;
  font-size: 12.5px;
  line-height: 1.45;
  color: var(--sp-crimson);
  word-break: break-word;
}
</style>
