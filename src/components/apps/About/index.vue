<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { get as getAboutInfo } from '@/api/system/about'
import srcGithub from '@/assets/about_image/github.png'
import srcTelegram from '@/assets/about_image/telegram.svg'
import srcMarket from '@/assets/about_image/market.svg'
import srcOpenWrt from '@/assets/about_image/openwrt.svg'
import srcLinux from '@/assets/about_image/linux-color.svg'
import srcLinuxLight from '@/assets/about_image/linux-color-light.svg'
import srcDocker from '@/assets/about_image/docker.svg'

const versionName = ref('2.26')
const runtimeEnv = ref('')
const osRelease = ref('')
const archLabel = ref('')

const thisDeviceVersion = computed(() =>
  [osRelease.value.trim(), archLabel.value.trim()].filter(Boolean).join(' · '),
)

const platformCards = computed(() => {
  const cur = runtimeEnv.value.trim().toLowerCase()
  return [
    {
      key: 'openwrt',
      name: 'OpenWrt',
      icon: srcOpenWrt,
      iconDark: srcOpenWrt,
      requirement: 'OpenWrt 21+ · x64 / arm64',
      active: cur === 'openwrt',
    },
    {
      key: 'linux',
      name: 'Linux',
      icon: srcLinux,
      iconDark: srcLinuxLight,
      requirement: 'Ubuntu / Debian · x64 / arm64',
      active: cur === 'linux',
    },
    {
      key: 'docker',
      name: 'Docker',
      icon: srcDocker,
      iconDark: srcDocker,
      requirement: 'Linux · x64 / arm64',
      active: cur === 'docker',
    },
  ]
})

onMounted(async () => {
  try {
    const res = await getAboutInfo()
    if (res.code === 0 && res.data) {
      if (res.data.versionName)
        versionName.value = res.data.versionName.trim()
      if (res.data.runtimeEnv)
        runtimeEnv.value = res.data.runtimeEnv.trim().toLowerCase()
      if (res.data.osRelease)
        osRelease.value = res.data.osRelease.trim()
      if (res.data.archLabel || res.data.goArch)
        archLabel.value = (res.data.archLabel || res.data.goArch || '').trim()
    }
  }
  catch {
    // 静默兜底：保留静态版本号与平台卡片展示
  }
})
</script>

<template>
  <div class="sp-about-wrap">
    <div class="sp-about-hero">
      <div class="sp-about-logo-frame">
        <svg viewBox="0 0 512 512" width="68" height="68" fill="none" role="img" aria-label="AnGe-Panel" class="sp-about-logo-img">
          <defs>
            <linearGradient id="ange-about-teal" x1="256.35" y1="60" x2="463.55" y2="452" gradientUnits="userSpaceOnUse">
              <stop offset="0%" stop-color="#14B8A6" />
              <stop offset="48%" stop-color="#0F766E" />
              <stop offset="100%" stop-color="#115E59" />
            </linearGradient>
          </defs>
          <path d="M188.03 80.16C193.35 67.84 205.39 60 218.83 60H254.11C264.75 60 272.03 70.64 268.11 80.44L135.67 430.72C130.77 443.6 118.45 452 104.59 452H70.99C51.39 452 38.37 431.56 46.63 413.64L188.03 80.16Z" fill="var(--sp-ink, #111827)" />
          <path d="M286.59 71.76C290.09 64.62 297.37 60 305.35 60H316.27C329.71 60 341.89 67.84 347.21 80.16L466.07 412.52C473.63 431 460.19 452 440.17 452H217.15C198.59 452 183.55 436.96 183.55 418.4V396C183.55 377.44 198.59 362.4 217.15 362.4H344.27L261.39 156.88C258.59 150.02 258.87 142.18 261.95 135.46L286.59 71.76Z" fill="url(#ange-about-teal)" />
        </svg>
      </div>
      <h2 class="sp-about-name">
        AnGe-Panel
      </h2>
      <div class="flex items-center gap-2 mt-1">
        <a
          href="https://github.com/liandu2024/AnGe-Panel/releases"
          target="_blank"
          rel="noopener noreferrer"
          class="sp-version-pill font-mono-tabular"
          :title="$t('apps.about.viewUpdateLog')"
        >
          v{{ versionName }}
        </a>
        <a
          href="https://github.com/liandu2024/AnGe-Panel/releases"
          target="_blank"
          rel="noopener noreferrer"
          class="sp-about-link text-xs"
        >
          {{ $t('apps.about.checkUpdate') }}
        </a>
      </div>
    </div>

    <div class="sp-platform-grid" role="list" :aria-label="$t('apps.about.runtimeEditions')">
      <div
        v-for="card in platformCards"
        :key="card.key"
        role="listitem"
        class="sp-platform-card"
        :class="{ 'is-active': card.active }"
        :title="card.active && thisDeviceVersion ? `${card.name} ${$t('apps.about.thisDeviceLabel')}${thisDeviceVersion}` : `${card.name} · ${card.requirement}`"
      >
        <img
          :src="card.icon"
          :alt="card.name"
          class="sp-platform-icon sp-platform-icon-light"
        >
        <img
          :src="card.iconDark"
          :alt="card.name"
          class="sp-platform-icon sp-platform-icon-dark"
        >
        <div class="sp-platform-body">
          <div class="sp-platform-head">
            <span class="sp-platform-name">{{ card.name }}</span>
            <span v-if="card.active && thisDeviceVersion" class="sp-platform-local">
              {{ $t('apps.about.thisDeviceLabel') }}<span class="sp-platform-local-val">{{ thisDeviceVersion }}</span>
            </span>
          </div>
          <div class="sp-platform-req">
            {{ card.requirement }}
          </div>
        </div>
      </div>
    </div>

    <div class="sp-about-divider" />

    <div class="sp-about-links">
      <a href="https://github.com/liandu2024/AnGe-Panel" target="_blank" rel="noopener noreferrer" class="sp-community-chip">
        <img class="w-4 h-4 object-contain" :src="srcGithub" alt="GitHub">
        <span>GitHub</span>
      </a>
      <a href="https://t.me/angeworld2024" target="_blank" rel="noopener noreferrer" class="sp-community-chip">
        <img class="w-4 h-4 object-contain" :src="srcTelegram" alt="Telegram">
        <span>{{ $t('apps.about.tgGroup') }}</span>
      </a>
      <a href="https://blog.angeworld.cc/market" target="_blank" rel="noopener noreferrer" class="sp-community-chip">
        <img class="w-4 h-4 object-contain" :src="srcMarket" alt="Market">
        <span>{{ $t('apps.about.market') }}</span>
      </a>
    </div>

    <div class="sp-about-cta-row">
      <a
        href="https://ai.opendoor.sbs"
        target="_blank"
        rel="noopener noreferrer"
        class="sp-ai-btn is-primary"
      >
        {{ $t('apps.about.opendoorCta') }}
      </a>
      <a
        href="https://downman.sbs"
        target="_blank"
        rel="noopener noreferrer"
        class="sp-ai-btn is-primary"
      >
        {{ $t('apps.about.downmanCta') }}
      </a>
      <a
        href="https://topip.sbs"
        target="_blank"
        rel="noopener noreferrer"
        class="sp-ai-btn is-primary"
      >
        {{ $t('apps.about.topipCta') }}
      </a>
    </div>

    <div class="sp-about-credit">
      <a
        href="https://github.com/hslr-s/sun-panel"
        target="_blank"
        rel="noopener noreferrer"
        class="sp-about-link"
      >
        {{ $t('apps.about.basedOnCredit') }}
      </a>
      <span class="mx-2 opacity-40">·</span>
      <a
        href="https://igoutu.cn/icons"
        target="_blank"
        rel="noopener noreferrer"
        class="sp-about-link"
      >
        Icons by igoutu.cn
      </a>
    </div>
  </div>
</template>

<style scoped>
.sp-about-wrap {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 16px 0;
  text-align: center;
}

.sp-about-hero {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.sp-about-logo-frame {
  width: 68px;
  height: 68px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 12px;
}

.sp-about-logo-img {
  width: 68px;
  height: 68px;
  display: block;
  object-fit: contain;
}

.sp-about-name {
  margin: 0;
  font-size: 22px;
  font-weight: 600;
  letter-spacing: -0.02em;
  color: var(--sp-ink);
}

.sp-version-pill {
  padding: 3px 11px;
  border-radius: var(--sp-ui-radius-pill);
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
  font-size: 12px;
  font-weight: 600;
  text-decoration: none;
}

.sp-platform-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
  width: 100%;
  margin-top: 14px;
}

.sp-platform-card {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 9px 10px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  text-align: left;
  min-width: 0;
  user-select: none;
  transition:
    border-color var(--sp-dur-fast) var(--sp-ease),
    background-color var(--sp-dur-fast) var(--sp-ease),
    box-shadow var(--sp-dur-fast) var(--sp-ease);
}

.sp-platform-card.is-active {
  background-color: var(--sp-surface);
  border-color: color-mix(in srgb, var(--sp-ink) 28%, transparent);
  box-shadow: 0 1px 3px rgba(15, 23, 42, 0.06);
}

.sp-platform-icon {
  width: 26px;
  height: 26px;
  flex-shrink: 0;
  object-fit: contain;
  display: block;
  transition: filter var(--sp-dur-fast) var(--sp-ease), opacity var(--sp-dur-fast) var(--sp-ease);
}

.sp-platform-icon-dark {
  display: none;
}

:global(html.dark) .sp-platform-icon-light {
  display: none;
}

:global(html.dark) .sp-platform-icon-dark {
  display: block;
}

.sp-platform-card:not(.is-active) .sp-platform-icon {
  filter: grayscale(1);
  opacity: 0.55;
}

.sp-platform-card.is-active .sp-platform-icon {
  filter: none;
  opacity: 1;
}

.sp-platform-body {
  display: flex;
  flex-direction: column;
  min-width: 0;
  flex: 1;
  gap: 2px;
}

.sp-platform-head {
  display: flex;
  align-items: baseline;
  gap: 4px;
  min-width: 0;
  white-space: nowrap;
  overflow: hidden;
}

.sp-platform-name {
  font-size: 12.5px;
  font-weight: 600;
  line-height: 1.3;
  color: var(--sp-ink);
  flex-shrink: 0;
}

.sp-platform-local {
  font-size: 10.5px;
  line-height: 1.3;
  letter-spacing: -0.01em;
  color: var(--sp-ink-muted);
  font-variant-numeric: tabular-nums;
  overflow: hidden;
  text-overflow: ellipsis;
}

.sp-platform-local-val {
  color: var(--sp-ink);
  font-weight: 400;
}

.sp-platform-req {
  font-size: 10.5px;
  line-height: 1.35;
  letter-spacing: -0.01em;
  color: var(--sp-ink-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

@media (max-width: 640px) {
  .sp-platform-grid {
    grid-template-columns: 1fr;
  }
}

.sp-about-divider {
  width: 100%;
  height: 1px;
  background-color: var(--sp-border);
  margin: 16px 0;
}

.sp-about-links {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px;
}

.sp-community-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 34px;
  padding: 0 14px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  color: var(--sp-ink);
  font-size: 13px;
  text-decoration: none;
  transition: border-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease);
}

.sp-community-chip:hover {
  border-color: var(--sp-accent);
  color: var(--sp-accent);
}

.sp-about-cta-row {
  margin-top: 16px;
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 12px;
}

.sp-ai-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 38px;
  padding: 0 18px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  font-size: 13px;
  font-weight: 500;
  text-decoration: none;
  transition: background-color var(--sp-dur-fast) var(--sp-ease),
              border-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease);
}

.sp-ai-btn.is-primary {
  background-color: var(--sp-accent-tint);
  border-color: var(--sp-accent-ring);
  color: var(--sp-accent);
}

.sp-ai-btn.is-primary:hover {
  border-color: var(--sp-accent);
}

.sp-about-credit {
  margin-top: 20px;
  font-size: 12px;
  color: var(--sp-ink-muted);
}

.sp-about-link {
  color: var(--sp-ink-secondary);
  text-decoration: none;
}

.sp-about-link:hover {
  color: var(--sp-accent);
}
</style>
