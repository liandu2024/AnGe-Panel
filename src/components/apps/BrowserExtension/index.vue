<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { NButton, useMessage } from 'naive-ui'
import { SvgIcon } from '@/components/common'
import { getLatestExtensionRelease } from '@/api/system/about'
import type { ExtensionReleaseInfo } from '@/api/system/about'
import { useAppStore, useAuthStore, usePanelState } from '@/store'
import { t } from '@/locales'
import chromeIcon from '@/assets/browser_svg/chrome.svg'
import edgeIcon from '@/assets/browser_svg/edge.svg'

type DetectState =
  | 'checking'
  | 'connected_here'
  | 'connected_other'
  | 'installed_unconnected'
  | 'not_installed'

const BRIDGE_CHANNEL = 'ange-panel-extension-bridge'
const BRIDGE_VERSION = 1
const GITHUB_RELEASES_URL = 'https://github.com/liandu2024/AnGe-Panel/releases'
const GITHUB_EXTENSION_DOWNLOAD_URL = 'https://github.com/liandu2024/AnGe-Panel/releases/latest/download/ange-panel-extension.zip'

const ms = useMessage()
const authStore = useAuthStore()
const appStore = useAppStore()
const panelState = usePanelState()

const detectState = ref<DetectState>('checking')
const extensionVersion = ref('')
const connectedOrigin = ref('')
const connectedUsername = ref('')
const connecting = ref(false)
const releaseLoading = ref(false)
const extensionRelease = ref<ExtensionReleaseInfo | null>(null)
let releaseFetchPromise: Promise<void> | null = null

let pendingPingId = ''
let pendingPingTimer: ReturnType<typeof setTimeout> | null = null
let pendingConnectId = ''
let pendingConnectTimer: ReturnType<typeof setTimeout> | null = null
let autoConnectOnUnconnected = false

const currentOrigin = computed(() => (typeof window !== 'undefined' ? window.location.origin : ''))

const currentUserDisplay = computed(() =>
  connectedUsername.value
  || authStore.userInfo?.name
  || authStore.userInfo?.username
  || '',
)

function parseSemverParts(raw: string): number[] {
  const cleaned = raw.trim().replace(/^v/i, '').split(/[-+]/)[0] || ''
  if (!cleaned)
    return []
  return cleaned.split('.').map((part) => {
    const num = Number.parseInt(part, 10)
    return Number.isFinite(num) ? num : 0
  })
}

function compareSemver(a: string, b: string): number {
  const pa = parseSemverParts(a)
  const pb = parseSemverParts(b)
  const len = Math.max(pa.length, pb.length)
  for (let i = 0; i < len; i++) {
    const va = pa[i] || 0
    const vb = pb[i] || 0
    if (va !== vb)
      return va > vb ? 1 : -1
  }
  return 0
}

function formatAssetSize(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0)
    return ''
  if (bytes >= 1024 * 1024)
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
  return `${Math.max(1, Math.round(bytes / 1024))} KB`
}

const latestDownloadUrl = computed(() =>
  extensionRelease.value?.downloadUrl?.trim() || GITHUB_EXTENSION_DOWNLOAD_URL,
)

const latestReleaseUrl = computed(() =>
  extensionRelease.value?.releaseUrl?.trim() || GITHUB_RELEASES_URL,
)

const latestAssetName = computed(() =>
  extensionRelease.value?.assetName?.trim() || 'ange-panel-extension.zip',
)

const latestReleaseBadge = computed(() => {
  const rel = extensionRelease.value
  if (!rel || !rel.tagName)
    return ''
  const sizeLabel = formatAssetSize(rel.assetSize)
  return sizeLabel ? `${rel.tagName} · ${sizeLabel}` : rel.tagName
})

const hasNewerExtensionUpdate = computed(() => {
  const rel = extensionRelease.value
  const installed = extensionVersion.value.trim()
  if (!rel || !installed || !rel.tagName || !rel.version)
    return false
  if (!/^ext(ension)?-/i.test(rel.tagName.trim()))
    return false
  return compareSemver(rel.version, installed) > 0
})

const statusTitle = computed(() => {
  switch (detectState.value) {
    case 'checking':
      return t('apps.browserExtension.checkingStatus')
    case 'connected_here':
      return t('apps.browserExtension.connectedHereTitle')
    case 'connected_other':
      return t('apps.browserExtension.connectedOtherTitle')
    case 'installed_unconnected':
      return t('apps.browserExtension.installedUnconnectedTitle')
    default:
      return t('apps.browserExtension.notInstalledTitle')
  }
})

const statusDesc = computed(() => {
  switch (detectState.value) {
    case 'checking':
      return t('apps.browserExtension.statusDesc')
    case 'connected_here':
      return t('apps.browserExtension.connectedHereDesc', {
        origin: connectedOrigin.value || currentOrigin.value,
        user: currentUserDisplay.value || '-',
      })
    case 'connected_other':
      return t('apps.browserExtension.connectedOtherDesc', {
        origin: connectedOrigin.value || '-',
      })
    case 'installed_unconnected':
      return t('apps.browserExtension.installedUnconnectedDesc')
    default:
      return t('apps.browserExtension.notInstalledDesc')
  }
})

const statusTone = computed<'checking' | 'connected' | 'ready' | 'missing'>(() => {
  if (detectState.value === 'checking')
    return 'checking'
  if (detectState.value === 'connected_here')
    return 'connected'
  if (detectState.value === 'connected_other' || detectState.value === 'installed_unconnected')
    return 'ready'
  return 'missing'
})

function clearPingTimer() {
  if (pendingPingTimer !== null) {
    clearTimeout(pendingPingTimer)
    pendingPingTimer = null
  }
}

function clearConnectTimer() {
  if (pendingConnectTimer !== null) {
    clearTimeout(pendingConnectTimer)
    pendingConnectTimer = null
  }
}

function makeRequestId(prefix: string): string {
  return `${prefix}-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
}

function normalizeThemeForExt(): 'system' | 'light' | 'dark' {
  if (appStore.theme === 'light' || appStore.theme === 'dark')
    return appStore.theme
  return 'system'
}

function normalizeLangForExt(): 'system' | 'zh-CN' | 'zh-TW' | 'en-US' {
  if (appStore.language === 'zh-CN' || appStore.language === 'zh-TW' || appStore.language === 'en-US')
    return appStore.language
  return 'system'
}

function postBridgeMessage(payload: Record<string, unknown>) {
  if (typeof window === 'undefined')
    return
  window.postMessage(
    {
      channel: BRIDGE_CHANNEL,
      v: BRIDGE_VERSION,
      origin: window.location.origin,
      ...payload,
    },
    window.location.origin,
  )
}

function detectExtension(autoConnectIfIdle = false) {
  clearPingTimer()
  detectState.value = 'checking'
  autoConnectOnUnconnected = autoConnectIfIdle
  const reqId = makeRequestId('ping')
  pendingPingId = reqId

  postBridgeMessage({
    type: 'ANGE_PANEL_STATUS_PING',
    requestId: reqId,
  })

  pendingPingTimer = setTimeout(() => {
    if (pendingPingId === reqId) {
      pendingPingId = ''
      detectState.value = 'not_installed'
      extensionVersion.value = ''
      connectedOrigin.value = ''
      connectedUsername.value = ''
    }
  }, 900)
}

function triggerAutoConnect(silent = false) {
  if (connecting.value)
    return
  const token = (authStore.token || '').trim()
  if (!token) {
    if (!silent)
      ms.warning(t('apps.browserExtension.connectFailed'))
    return
  }

  clearConnectTimer()
  connecting.value = true
  const reqId = makeRequestId('conn')
  pendingConnectId = reqId

  const radiusEnabled = panelState.panelConfig.globalRadiusEnabled !== false
  const rawPx = Number(panelState.panelConfig.globalRadiusPx)
  const radiusPx = Number.isFinite(rawPx) ? Math.max(0, Math.min(30, Math.round(rawPx))) : 16

  postBridgeMessage({
    type: 'ANGE_PANEL_CONNECT_REQUEST',
    requestId: reqId,
    token,
    username: authStore.userInfo?.name || authStore.userInfo?.username || '',
    theme: normalizeThemeForExt(),
    language: normalizeLangForExt(),
    globalRadiusEnabled: radiusEnabled,
    globalRadiusPx: radiusPx,
  })

  pendingConnectTimer = setTimeout(() => {
    if (pendingConnectId === reqId) {
      pendingConnectId = ''
      connecting.value = false
      detectState.value = 'not_installed'
      if (!silent)
        ms.warning(t('apps.browserExtension.notInstalledTitle'))
    }
  }, 4500)
}

function handleBridgeMessage(event: MessageEvent) {
  if (typeof window === 'undefined' || event.source !== window || event.origin !== window.location.origin)
    return
  const msg = event.data as Record<string, unknown> | null
  if (!msg || typeof msg !== 'object' || msg.channel !== BRIDGE_CHANNEL)
    return

  if (msg.type === 'ANGE_EXT_STATUS_PONG') {
    const reqId = typeof msg.requestId === 'string' ? msg.requestId : ''
    if (pendingPingId && reqId && reqId !== pendingPingId)
      return
    clearPingTimer()
    pendingPingId = ''

    extensionVersion.value = typeof msg.version === 'string' ? msg.version : ''
    connectedOrigin.value = typeof msg.connectedOrigin === 'string' ? msg.connectedOrigin : ''
    connectedUsername.value = typeof msg.connectedUsername === 'string' ? msg.connectedUsername : ''

    if (msg.connectedHere) {
      detectState.value = 'connected_here'
    }
    else if (msg.connected && connectedOrigin.value) {
      detectState.value = 'connected_other'
    }
    else {
      detectState.value = 'installed_unconnected'
      if (autoConnectOnUnconnected && authStore.token) {
        autoConnectOnUnconnected = false
        triggerAutoConnect(true)
      }
    }
    return
  }

  if (msg.type === 'ANGE_EXT_CONNECT_RESULT') {
    const reqId = typeof msg.requestId === 'string' ? msg.requestId : ''
    if (pendingConnectId && reqId && reqId !== pendingConnectId)
      return
    clearConnectTimer()
    pendingConnectId = ''
    connecting.value = false

    if (typeof msg.version === 'string' && msg.version)
      extensionVersion.value = msg.version

    if (msg.ok) {
      detectState.value = 'connected_here'
      connectedOrigin.value = typeof msg.connectedOrigin === 'string' && msg.connectedOrigin
        ? msg.connectedOrigin
        : window.location.origin
      connectedUsername.value = typeof msg.connectedUsername === 'string'
        ? msg.connectedUsername
        : (authStore.userInfo?.name || authStore.userInfo?.username || '')
      ms.success(t('apps.browserExtension.connectSuccess'))
    }
    else {
      ms.error(t('apps.browserExtension.connectFailed'))
      detectExtension(false)
    }
    return
  }

  if (msg.type === 'ANGE_EXT_READY' || msg.type === 'ANGE_EXT_CONNECTED') {
    detectExtension(false)
  }
}

function loadLatestExtensionRelease(): Promise<void> {
  if (releaseFetchPromise)
    return releaseFetchPromise
  releaseLoading.value = true
  releaseFetchPromise = getLatestExtensionRelease()
    .then(({ code, data }) => {
      if (code === 0 && data && data.downloadUrl) {
        extensionRelease.value = data
      }
    })
    .catch(() => {
      // 网络异常时保持 GitHub latest 默认兜底直链
    })
    .finally(() => {
      releaseLoading.value = false
      releaseFetchPromise = null
    })
  return releaseFetchPromise
}

async function handleDownloadPackage() {
  if (!extensionRelease.value && releaseFetchPromise) {
    await Promise.race([
      releaseFetchPromise,
      new Promise(resolve => setTimeout(resolve, 1500)),
    ])
  }
  const link = document.createElement('a')
  link.href = latestDownloadUrl.value
  link.target = '_blank'
  link.rel = 'noopener noreferrer'
  link.download = latestAssetName.value
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
}

function handleOpenGithubReleases() {
  window.open(latestReleaseUrl.value, '_blank', 'noopener,noreferrer')
}

function handleReloadPage() {
  window.location.reload()
}

async function copyExtensionPageUrl(url: string) {
  try {
    await navigator.clipboard.writeText(url)
    ms.success(t('apps.browserExtension.copiedUrl', { url }))
  }
  catch {
    const input = document.createElement('input')
    input.value = url
    document.body.appendChild(input)
    input.select()
    document.execCommand('copy')
    document.body.removeChild(input)
    ms.success(t('apps.browserExtension.copiedUrl', { url }))
  }
}

onMounted(() => {
  window.addEventListener('message', handleBridgeMessage)
  detectExtension(true)
  loadLatestExtensionRelease()
})

onUnmounted(() => {
  window.removeEventListener('message', handleBridgeMessage)
  clearPingTimer()
  clearConnectTimer()
})
</script>

<template>
  <div class="sp-ext-flow">
    <!-- 1. 插件检测与自动连接 -->
    <section class="sp-ext-section">
      <div class="sp-ext-head">
        <h3 class="sp-ext-title">
          {{ $t('apps.browserExtension.statusTitle') }}
        </h3>
        <span class="sp-ext-desc">{{ $t('apps.browserExtension.statusDesc') }}</span>
      </div>

      <div class="sp-ext-card">
        <div class="sp-ext-status-main">
          <div class="sp-ext-icon-box" :class="`is-${statusTone}`" aria-hidden="true">
            <SvgIcon v-if="statusTone === 'connected'" icon="lucide:check-circle-2" class="text-[19px]" />
            <SvgIcon v-else-if="statusTone === 'ready'" icon="lucide:link-2" class="text-[19px]" />
            <SvgIcon v-else-if="statusTone === 'checking'" icon="lucide:loader-2" class="text-[19px] sp-ext-spin" />
            <SvgIcon v-else icon="lucide:puzzle" class="text-[19px]" />
          </div>

          <div class="sp-ext-status-meta">
            <div class="sp-ext-status-title-row">
              <span class="sp-ext-card-title">{{ statusTitle }}</span>
              <span v-if="extensionVersion" class="sp-ext-version-chip tabular-nums">
                {{ $t('apps.browserExtension.versionBadge', { version: extensionVersion }) }}
              </span>
            </div>
            <div class="sp-ext-card-desc">
              {{ statusDesc }}
            </div>
          </div>
        </div>

        <div class="sp-ext-actions">
          <NButton
            size="small"
            secondary
            :loading="detectState === 'checking'"
            @click="detectExtension(false)"
          >
            <template #icon>
              <SvgIcon icon="lucide:refresh-cw" />
            </template>
            {{ $t('apps.browserExtension.checkBtn') }}
          </NButton>

          <NButton
            v-if="detectState === 'installed_unconnected' || detectState === 'connected_other'"
            type="primary"
            size="small"
            :loading="connecting"
            @click="triggerAutoConnect(false)"
          >
            <template #icon>
              <SvgIcon icon="lucide:plug-zap" />
            </template>
            {{
              connecting
                ? $t('apps.browserExtension.connectingBtn')
                : (detectState === 'connected_other'
                  ? $t('apps.browserExtension.switchConnectBtn')
                  : $t('apps.browserExtension.autoConnectBtn'))
            }}
          </NButton>

          <NButton
            v-else-if="detectState === 'connected_here'"
            type="primary"
            size="small"
            secondary
            :loading="connecting"
            @click="triggerAutoConnect(false)"
          >
            {{ connecting ? $t('apps.browserExtension.connectingBtn') : $t('apps.browserExtension.resyncBtn') }}
          </NButton>

          <NButton
            v-else-if="detectState === 'not_installed'"
            size="small"
            secondary
            @click="handleReloadPage"
          >
            {{ $t('apps.browserExtension.reloadPageBtn') }}
          </NButton>
        </div>
      </div>
    </section>

    <!-- 2. 下载插件 -->
    <section class="sp-ext-section">
      <div class="sp-ext-head">
        <h3 class="sp-ext-title">
          {{ $t('apps.browserExtension.downloadTitle') }}
        </h3>
        <span class="sp-ext-desc">{{ $t('apps.browserExtension.downloadDesc') }}</span>
      </div>

      <div class="sp-ext-card">
        <div class="sp-ext-status-main">
          <div class="sp-ext-icon-box is-accent" aria-hidden="true">
            <SvgIcon icon="lucide:package" class="text-[19px]" />
          </div>
          <div class="sp-ext-status-meta">
            <div class="sp-ext-status-title-row">
              <span class="sp-ext-card-title">{{ $t('apps.browserExtension.downloadCardTitle') }}</span>
              <span v-if="latestReleaseBadge" class="sp-ext-version-chip tabular-nums">
                {{ latestReleaseBadge }}
              </span>
              <span v-else-if="releaseLoading" class="sp-ext-browser-pill">
                {{ $t('apps.browserExtension.checkingLatestRelease') }}
              </span>
              <span v-if="hasNewerExtensionUpdate" class="sp-ext-update-chip">
                {{ $t('apps.browserExtension.newVersionAvailable') }}
              </span>
              <span class="sp-ext-browser-pill">
                <img :src="edgeIcon" class="sp-ext-browser-icon" alt="">
                <span>Edge</span>
              </span>
              <span class="sp-ext-browser-pill">
                <img :src="chromeIcon" class="sp-ext-browser-icon" alt="">
                <span>Chrome</span>
              </span>
            </div>
            <div class="sp-ext-card-desc">
              {{ $t('apps.browserExtension.downloadCardDesc') }}
            </div>
          </div>
        </div>

        <div class="sp-ext-actions">
          <NButton type="primary" size="small" @click="handleDownloadPackage">
            <template #icon>
              <SvgIcon icon="lucide:download" />
            </template>
            {{ $t('apps.browserExtension.downloadBtn') }}
          </NButton>
          <NButton size="small" secondary @click="handleOpenGithubReleases">
            <template #icon>
              <SvgIcon icon="lucide:external-link" />
            </template>
            {{ $t('apps.browserExtension.downloadGithubBtn') }}
          </NButton>
        </div>
      </div>
    </section>

    <!-- 3. 安装与连接步骤 -->
    <section class="sp-ext-section">
      <div class="sp-ext-guide-box">
        <div class="sp-ext-guide-head">
          <SvgIcon icon="lucide:info" class="text-[14px] shrink-0" />
          <span>{{ $t('apps.browserExtension.guideTitle') }}</span>
        </div>

        <ol class="sp-ext-steps">
          <li class="sp-ext-step">
            <span class="sp-ext-step-num tabular-nums">1</span>
            <span class="sp-ext-step-text">{{ $t('apps.browserExtension.guideStep1') }}</span>
          </li>

          <li class="sp-ext-step">
            <span class="sp-ext-step-num tabular-nums">2</span>
            <div class="sp-ext-step-text sp-ext-step-inline">
              <span>{{ $t('apps.browserExtension.guideStep2Prefix') }}</span>
              <button
                type="button"
                class="sp-ext-copy-chip"
                @click="copyExtensionPageUrl('edge://extensions')"
              >
                <img :src="edgeIcon" class="sp-ext-browser-icon" alt="">
                <span class="font-mono-tabular">edge://extensions</span>
                <span class="sp-ext-copy-tag">{{ $t('apps.browserExtension.copyBtn') }}</span>
              </button>
              <button
                type="button"
                class="sp-ext-copy-chip"
                @click="copyExtensionPageUrl('chrome://extensions')"
              >
                <img :src="chromeIcon" class="sp-ext-browser-icon" alt="">
                <span class="font-mono-tabular">chrome://extensions</span>
                <span class="sp-ext-copy-tag">{{ $t('apps.browserExtension.copyBtn') }}</span>
              </button>
            </div>
          </li>

          <li class="sp-ext-step">
            <span class="sp-ext-step-num tabular-nums">3</span>
            <span class="sp-ext-step-text">{{ $t('apps.browserExtension.guideStep3') }}</span>
          </li>

          <li class="sp-ext-step">
            <span class="sp-ext-step-num tabular-nums">4</span>
            <span class="sp-ext-step-text">{{ $t('apps.browserExtension.guideStep4') }}</span>
          </li>
        </ol>
      </div>
    </section>
  </div>
</template>

<style scoped>
.sp-ext-flow {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.sp-ext-section {
  padding: 16px 0;
  border-bottom: 1px solid var(--sp-border);
}

.sp-ext-section:first-child {
  padding-top: 0;
}

.sp-ext-section:last-child {
  padding-bottom: 0;
  border-bottom: none;
}

.sp-ext-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
  flex-wrap: wrap;
}

.sp-ext-title {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
  line-height: 1.4;
  color: var(--sp-ink);
}

.sp-ext-desc {
  font-size: 12px;
  line-height: 1.45;
  color: var(--sp-ink-muted);
}

.sp-ext-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 14px 16px;
  border-radius: var(--sp-ui-radius);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  flex-wrap: wrap;
}

.sp-ext-status-main {
  display: flex;
  align-items: center;
  gap: 12px;
  flex: 1 1 260px;
  min-width: 0;
}

.sp-ext-icon-box {
  width: 38px;
  height: 38px;
  flex-shrink: 0;
  border-radius: var(--sp-ui-radius-sm);
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: var(--sp-surface);
  border: 1px solid var(--sp-border);
  color: var(--sp-ink-secondary);
}

.sp-ext-icon-box.is-connected {
  background-color: rgba(21, 128, 61, 0.12);
  border-color: rgba(21, 128, 61, 0.25);
  color: var(--sp-emerald);
}

.sp-ext-icon-box.is-ready,
.sp-ext-icon-box.is-accent {
  background-color: var(--sp-accent-tint);
  border-color: transparent;
  color: var(--sp-accent);
}

.sp-ext-icon-box.is-missing {
  background-color: var(--sp-surface);
  color: var(--sp-ink-muted);
}

@keyframes sp-ext-rotate {
  to { transform: rotate(360deg); }
}

.sp-ext-spin {
  animation: sp-ext-rotate 0.9s linear infinite;
}

.sp-ext-status-meta {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
  flex: 1;
}

.sp-ext-status-title-row {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.sp-ext-card-title {
  font-size: 13.5px;
  font-weight: 600;
  line-height: 1.35;
  color: var(--sp-ink);
}

.sp-ext-card-desc {
  font-size: 12px;
  line-height: 1.5;
  color: var(--sp-ink-muted);
  word-break: break-word;
}

.sp-ext-version-chip {
  padding: 1px 8px;
  border-radius: var(--sp-ui-radius-xs);
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
  font-size: 11px;
  font-weight: 600;
}

.sp-ext-update-chip {
  padding: 1px 8px;
  border-radius: var(--sp-ui-radius-xs);
  background-color: rgba(21, 128, 61, 0.14);
  color: var(--sp-emerald);
  font-size: 11px;
  font-weight: 600;
}

.sp-ext-browser-pill {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 1px 8px;
  border-radius: var(--sp-ui-radius-xs);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
  color: var(--sp-ink-secondary);
  font-size: 11px;
  font-weight: 500;
}

.sp-ext-browser-icon {
  width: 13px;
  height: 13px;
  display: block;
  flex-shrink: 0;
}

.sp-ext-actions {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
  flex-wrap: wrap;
}

.sp-ext-guide-box {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 14px 16px;
  border-radius: var(--sp-ui-radius);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
}

.sp-ext-guide-head {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  font-weight: 600;
  color: var(--sp-ink);
}

.sp-ext-steps {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 9px;
}

.sp-ext-step {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.sp-ext-step-num {
  width: 20px;
  height: 20px;
  margin-top: 1px;
  border-radius: var(--sp-ui-radius-pill);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
  color: var(--sp-ink-secondary);
  font-size: 11px;
  font-weight: 600;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.sp-ext-step-text {
  font-size: 12.5px;
  line-height: 1.55;
  color: var(--sp-ink-secondary);
}

.sp-ext-step-inline {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}

.sp-ext-copy-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 8px;
  border-radius: var(--sp-ui-radius-xs);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
  color: var(--sp-ink);
  font-size: 11.5px;
  cursor: pointer;
  transition:
    border-color var(--sp-dur-fast) var(--sp-ease),
    color var(--sp-dur-fast) var(--sp-ease);
}

.sp-ext-copy-chip:hover {
  border-color: var(--sp-hover-border);
  color: var(--sp-accent);
}

.sp-ext-copy-tag {
  font-size: 11px;
  font-weight: 500;
  color: var(--sp-accent);
}
</style>
