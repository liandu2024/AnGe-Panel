<script setup lang="ts">
import srcGithub from '@/assets/about_image/github.png'
import srcTelegram from '@/assets/about_image/telegram.svg'
import srcMarket from '@/assets/about_image/market.svg'

const versionName = '2.10'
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
  padding: 18px 8px 12px;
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
  padding: 2px 9px;
  border-radius: var(--sp-ui-radius-pill);
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
  font-size: 12px;
  font-weight: 600;
  text-decoration: none;
}

.sp-about-divider {
  width: 100%;
  height: 1px;
  background-color: var(--sp-border);
  margin: 20px 0;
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
  padding: 6px 12px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  color: var(--sp-ink);
  font-size: 13px;
  text-decoration: none;
  transition: border-color var(--sp-dur-fast) var(--sp-ease),
              box-shadow var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease);
}

.sp-community-chip:hover {
  border-color: var(--sp-accent);
  box-shadow: 0 0 10px var(--sp-hover-ring);
  color: var(--sp-accent);
}

.sp-about-cta-row {
  margin-top: 18px;
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 10px;
}

.sp-ai-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 36px;
  padding: 0 14px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  font-size: 13px;
  font-weight: 500;
  text-decoration: none;
  transition: background-color var(--sp-dur-fast) var(--sp-ease),
              border-color var(--sp-dur-fast) var(--sp-ease),
              box-shadow var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease);
}

.sp-ai-btn.is-primary {
  background-color: var(--sp-accent-tint);
  border-color: var(--sp-accent-ring);
  color: var(--sp-accent);
}

.sp-ai-btn.is-primary:hover {
  border-color: var(--sp-accent);
  box-shadow: 0 0 10px var(--sp-hover-ring);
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
