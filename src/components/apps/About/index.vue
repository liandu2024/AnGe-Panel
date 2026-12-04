<script setup lang="ts">
import srcSvglogo from '@/assets/logo.svg'
import srcGithub from '@/assets/about_image/github.png'
import srcTelegram from '@/assets/about_image/telegram.svg'
import srcMarket from '@/assets/about_image/market.svg'

const versionName = '2.05'
</script>

<template>
  <div class="sp-about-wrap">
    <div class="sp-about-hero">
      <div class="sp-about-logo-frame">
        <img :src="srcSvglogo" width="68" height="68" alt="AnGe-Panel" class="sp-about-logo-img">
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
        href="https://ai.superdoor.top"
        target="_blank"
        rel="noopener noreferrer"
        class="sp-ai-btn is-primary"
      >
        {{ $t('apps.about.superdoorCta') }}
      </a>
      <a
        href="https://ai.opendoor.sbs"
        target="_blank"
        rel="noopener noreferrer"
        class="sp-ai-btn is-secondary"
      >
        {{ $t('apps.about.opendoorCta') }}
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
  transition: border-color var(--sp-dur-fast) var(--sp-ease), color var(--sp-dur-fast) var(--sp-ease);
}

.sp-community-chip:hover {
  border-color: var(--sp-accent);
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

.sp-ai-btn.is-secondary {
  background-color: var(--sp-subtle);
  color: var(--sp-ink);
}

.sp-ai-btn.is-secondary:hover {
  border-color: var(--sp-accent);
  color: var(--sp-accent);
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
