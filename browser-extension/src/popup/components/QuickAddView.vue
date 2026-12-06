<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type {
  ActiveTabSnapshot,
  GroupType,
  PanelGroupWithItems,
  PanelItem,
  ResolvedLang,
} from '@/shared/types'
import { translate } from '@/shared/i18n'
import { buildTextIconInfo } from '@/shared/textIcon'
import {
  extractItemDomainKey,
  extractPrimaryDomainLabel,
  extractTitlePrefix,
  formatUrlToRoot,
  normalizeNavigationUrl,
  normalizeUrlForExactMatch,
} from '@/shared/url'

const props = defineProps<{
  tab: ActiveTabSnapshot
  targetType: GroupType
  groups: PanelGroupWithItems[]
  allGroupsByType: {
    website: PanelGroupWithItems[]
    webpage: PanelGroupWithItems[]
  }
  groupsReady: boolean
  loadingGroups: boolean
  selectedGroupId: number | null
  lang: ResolvedLang
  submitting: boolean
  submitSuccessText: string
  submitErrorText: string
  fetchRemoteTitle: (url: string) => Promise<string>
}>()

const emit = defineEmits<{
  (e: 'change-target', type: GroupType): void
  (e: 'select-group', groupId: number): void
  (e: 'submit', payload: {
    title: string
    url: string
    groupId: number
  }): void
}>()

const t = (key: Parameters<typeof translate>[1], params?: Record<string, string | number>) =>
  translate(props.lang, key, params)

const titleInput = ref('')
const titleError = ref('')
const iconLoadFailed = ref(false)
const fetchingTitle = ref(false)
const forceFullUrlInWebsite = ref(false)

const groupDropdownOpen = ref(false)
const dropdownRef = ref<HTMLElement | null>(null)

const rootUrl = computed(() => formatUrlToRoot(props.tab.url))
const fullUrl = computed(() => normalizeNavigationUrl(props.tab.url))

const effectiveUrl = computed(() => {
  if (!props.tab.supported)
    return ''
  if (props.targetType === 'website' && !forceFullUrlInWebsite.value && rootUrl.value)
    return rootUrl.value
  return fullUrl.value
})

const canToggleUrlDepth = computed(() =>
  props.tab.supported
  && props.groupsReady
  && !duplicateMatch.value
  && props.targetType === 'website'
  && Boolean(rootUrl.value)
  && normalizeUrlForExactMatch(rootUrl.value) !== normalizeUrlForExactMatch(fullUrl.value),
)

const selectedGroup = computed(() =>
  props.groups.find(g => g.id === props.selectedGroupId) || props.groups[0] || null,
)

/**
 * 重复检测（对齐后端与网站导航域名规则）：
 * - 在当前分类下：网站导航按完整域名或精确 URL 匹配，网页收藏按精确 URL 匹配；
 * - 同时检查另一分类中是否存在完全相同的 URL（防后端全表唯一校验冲突）。
 */
const duplicateMatch = computed<{
  item: PanelItem
  groupTitle: string
  groupType: GroupType
} | null>(() => {
  if (!effectiveUrl.value)
    return null
  const targetNorm = normalizeUrlForExactMatch(effectiveUrl.value)
  const targetDomain = extractItemDomainKey(effectiveUrl.value)

  const currentList = props.allGroupsByType[props.targetType]
  for (const g of currentList) {
    for (const item of g.items) {
      const exactSame = normalizeUrlForExactMatch(item.url) === targetNorm
      const domainSame = props.targetType === 'website' && Boolean(targetDomain) && extractItemDomainKey(item.url) === targetDomain
      if (exactSame || domainSame) {
        return { item, groupTitle: g.title, groupType: props.targetType }
      }
    }
  }

  const otherType: GroupType = props.targetType === 'website' ? 'webpage' : 'website'
  for (const g of props.allGroupsByType[otherType]) {
    for (const item of g.items) {
      if (normalizeUrlForExactMatch(item.url) === targetNorm) {
        return { item, groupTitle: g.title, groupType: otherType }
      }
    }
  }

  return null
})

const isDuplicate = computed(() => Boolean(duplicateMatch.value))
const awaitingDupCheck = computed(() => props.tab.supported && !props.groupsReady)

const duplicateHintText = computed(() => {
  const m = duplicateMatch.value
  if (!m)
    return ''
  const itemTitle = (m.item.title || '').trim() || extractPrimaryDomainLabel(m.item.url) || m.item.url
  if (m.groupType !== props.targetType) {
    const typeName = m.groupType === 'website' ? t('websiteNav') : t('webpageFav')
    return t('duplicateInTypeGroup', { type: typeName, group: m.groupTitle, title: itemTitle })
  }
  return t('duplicateInGroup', { group: m.groupTitle, title: itemTitle })
})

const textIconFallback = computed(() =>
  buildTextIconInfo(titleInput.value || props.tab.title, effectiveUrl.value || props.tab.url),
)

// 首次查重未就绪或检测到重复时，均不提取、不渲染网站图标（彻底零闪烁）
const showFaviconImg = computed(() =>
  props.tab.supported
  && props.groupsReady
  && !isDuplicate.value
  && Boolean(props.tab.favIconUrl)
  && !iconLoadFailed.value,
)

// 按钮文案始终保持「添加到网站导航 / 添加到网页收藏」，检测重复时置灰不可点击
const primaryBtnLabel = computed(() => {
  if (props.submitting)
    return t('submitting')
  if (props.submitSuccessText)
    return props.submitSuccessText
  return props.targetType === 'website' ? t('addToWebsiteBtn') : t('addToWebpageBtn')
})

const controlsDisabled = computed(() => !props.tab.supported || awaitingDupCheck.value || isDuplicate.value)

function syncDefaultTitle() {
  if (!props.tab.supported || !props.groupsReady || isDuplicate.value) {
    titleInput.value = ''
    titleError.value = ''
    return
  }
  titleInput.value = props.tab.title || extractTitlePrefix(effectiveUrl.value || props.tab.url) || ''
  titleError.value = ''
}

watch(
  () => [props.tab.url, props.tab.title] as const,
  () => {
    iconLoadFailed.value = false
    forceFullUrlInWebsite.value = false
    syncDefaultTitle()
  },
  { immediate: true },
)

watch(
  () => props.targetType,
  () => {
    forceFullUrlInWebsite.value = false
    groupDropdownOpen.value = false
    syncDefaultTitle()
  },
)

// 分组查重就绪或重复状态变化时严格遵守“有重复不提取任何信息”
watch(
  () => [props.groupsReady, isDuplicate.value] as const,
  ([ready, dup]) => {
    if (!ready || dup) {
      titleInput.value = ''
      titleError.value = ''
      groupDropdownOpen.value = false
      return
    }
    if (!titleInput.value && props.tab.supported) {
      syncDefaultTitle()
    }
  },
  { immediate: true },
)

function toggleUrlDepth() {
  if (!canToggleUrlDepth.value)
    return
  forceFullUrlInWebsite.value = !forceFullUrlInWebsite.value
}

async function applyExtractTitle() {
  if (controlsDisabled.value || fetchingTitle.value)
    return
  titleError.value = ''
  const isSimplifiedRoot = props.targetType === 'website'
    && Boolean(rootUrl.value)
    && normalizeUrlForExactMatch(effectiveUrl.value) !== normalizeUrlForExactMatch(fullUrl.value)

  // 当网站导航精简为根地址（与当前深层文章页不同）时，主动提取该站点根首页真实标题；失败则回退当前标签页标题
  if (isSimplifiedRoot) {
    fetchingTitle.value = true
    try {
      const remoteTitle = (await props.fetchRemoteTitle(effectiveUrl.value)).trim()
      if (!isDuplicate.value) {
        titleInput.value = remoteTitle || props.tab.title || extractTitlePrefix(effectiveUrl.value)
      }
    }
    catch {
      if (!isDuplicate.value && props.tab.title) {
        titleInput.value = props.tab.title
      }
    }
    finally {
      fetchingTitle.value = false
    }
    return
  }

  if (props.tab.title) {
    titleInput.value = props.tab.title
  }
}

function applyDomainPrefix() {
  if (controlsDisabled.value)
    return
  const prefix = extractTitlePrefix(effectiveUrl.value || props.tab.url)
  if (prefix) {
    titleInput.value = prefix
    titleError.value = ''
  }
}

function applyPrimaryDomain() {
  if (controlsDisabled.value)
    return
  const domain = extractPrimaryDomainLabel(effectiveUrl.value || props.tab.url)
  if (domain) {
    titleInput.value = domain
    titleError.value = ''
  }
}

function pickGroup(id: number) {
  emit('select-group', id)
  groupDropdownOpen.value = false
}

function handleSubmit() {
  if (controlsDisabled.value || props.submitting)
    return
  const cleanTitle = titleInput.value.trim()
  if (!cleanTitle) {
    titleError.value = t('titleRequired')
    return
  }
  if (!selectedGroup.value) {
    groupDropdownOpen.value = true
    return
  }
  titleError.value = ''
  emit('submit', {
    title: cleanTitle,
    url: effectiveUrl.value,
    groupId: selectedGroup.value.id,
  })
}

function handleClickOutside(e: MouseEvent) {
  if (!groupDropdownOpen.value)
    return
  if (dropdownRef.value && !dropdownRef.value.contains(e.target as Node)) {
    groupDropdownOpen.value = false
  }
}

onMounted(() => document.addEventListener('mousedown', handleClickOutside))
onBeforeUnmount(() => document.removeEventListener('mousedown', handleClickOutside))
</script>

<template>
  <form class="quick-form" @submit.prevent="handleSubmit">
    <!-- 1. 当前网页 -->
    <section class="section-block">
      <div class="label-row">
        <span class="field-label">{{ t('currentPage') }}</span>
        <span
          v-if="isDuplicate"
          class="dup-inline-hint"
          role="status"
          :title="duplicateHintText"
        >
          {{ duplicateHintText }}
        </span>
      </div>

      <button
        v-if="tab.supported"
        type="button"
        class="url-line tabular"
        :class="{ 'is-toggleable': canToggleUrlDepth }"
        :title="canToggleUrlDepth ? (forceFullUrlInWebsite ? t('switchToRootUrl') : t('switchToFullUrl')) : effectiveUrl"
        @click="toggleUrlDepth"
      >
        {{ effectiveUrl }}
      </button>
      <div v-else class="url-unsupported">
        {{ t('unsupportedPage') }}
      </div>
    </section>

    <!-- 2. 添加到（网站导航 | 网页收藏） -->
    <section class="section-block">
      <div class="label-row">
        <span class="field-label">{{ t('addTo') }}</span>
      </div>
      <div class="segmented-track cols-2" role="tablist">
        <button
          type="button"
          role="tab"
          class="segmented-btn"
          :class="{ active: targetType === 'website' }"
          :aria-selected="targetType === 'website'"
          @click="emit('change-target', 'website')"
        >
          {{ t('websiteNav') }}
        </button>
        <button
          type="button"
          role="tab"
          class="segmented-btn"
          :class="{ active: targetType === 'webpage' }"
          :aria-selected="targetType === 'webpage'"
          @click="emit('change-target', 'webpage')"
        >
          {{ t('webpageFav') }}
        </button>
      </div>
    </section>

    <!-- 3. 图标（自动获取；检测到重复时不提取任何图标） -->
    <section class="icon-row" :class="{ 'is-muted': isDuplicate || awaitingDupCheck }">
      <div class="icon-meta">
        <div class="field-label">{{ t('iconLabel') }}</div>
        <div class="icon-hint">{{ isDuplicate ? t('iconSkippedHint') : t('iconHint') }}</div>
      </div>
      <div
        class="icon-preview-well"
        :class="{ 'is-disabled': isDuplicate || !tab.supported, 'is-loading': awaitingDupCheck }"
        :title="isDuplicate ? t('iconSkippedHint') : t('iconHint')"
      >
        <div v-if="awaitingDupCheck" class="skeleton-icon" />
        <svg v-else-if="isDuplicate || !tab.supported" class="icon-placeholder-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
          <circle cx="12" cy="12" r="9" />
          <line x1="5.6" y1="5.6" x2="18.4" y2="18.4" />
        </svg>
        <img
          v-else-if="showFaviconImg"
          :src="tab.favIconUrl"
          alt=""
          class="favicon-img"
          @error="iconLoadFailed = true"
        />
        <span
          v-else
          class="text-icon-glyph"
          :style="{ backgroundColor: textIconFallback.backgroundColor }"
        >
          {{ textIconFallback.text }}
        </span>
      </div>
    </section>

    <!-- 4. 标题 + 提取标题 | 域名前缀 | 域名 -->
    <section class="section-block">
      <div class="label-row">
        <label class="field-label" for="quick-title-input">{{ t('titleLabel') }}</label>
        <div v-if="tab.supported" class="title-tools" :class="{ 'is-disabled': controlsDisabled }">
          <button
            type="button"
            class="tool-link"
            :disabled="controlsDisabled || fetchingTitle"
            @click="applyExtractTitle"
          >
            {{ fetchingTitle ? t('fetchingTitle') : t('extractTitle') }}
          </button>
          <span class="tool-sep" aria-hidden="true">|</span>
          <button
            type="button"
            class="tool-link"
            :disabled="controlsDisabled"
            @click="applyDomainPrefix"
          >
            {{ t('extractPrefix') }}
          </button>
          <span class="tool-sep" aria-hidden="true">|</span>
          <button
            type="button"
            class="tool-link"
            :disabled="controlsDisabled"
            @click="applyPrimaryDomain"
          >
            {{ t('extractDomain') }}
          </button>
        </div>
      </div>
      <div v-if="awaitingDupCheck" class="skeleton-line field-skeleton" />
      <input
        v-else
        id="quick-title-input"
        v-model="titleInput"
        type="text"
        class="field-input"
        :class="{ 'is-error': Boolean(titleError) }"
        :placeholder="isDuplicate ? t('titleSkippedPlaceholder') : t('titlePlaceholder')"
        :disabled="controlsDisabled"
        maxlength="200"
        @input="titleError = ''"
      />
      <p v-if="titleError" class="inline-warn">{{ titleError }}</p>
    </section>

    <!-- 5. 分组（纯净分组选择，取消新建分组） -->
    <section ref="dropdownRef" class="section-block group-section">
      <div class="label-row">
        <span class="field-label">{{ t('groupLabel') }}</span>
      </div>

      <div v-if="(loadingGroups || awaitingDupCheck) && groups.length === 0" class="skeleton-line field-skeleton" />
      <button
        v-else
        type="button"
        class="select-trigger"
        :class="{ 'is-open': groupDropdownOpen }"
        :disabled="controlsDisabled"
        :aria-expanded="groupDropdownOpen"
        @click="groupDropdownOpen = !groupDropdownOpen"
      >
        <span class="select-value">
          {{ selectedGroup ? selectedGroup.title : t('noGroups') }}
        </span>
        <svg
          class="select-chevron"
          :class="{ rotated: groupDropdownOpen }"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.8"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <polyline points="6 9 12 15 18 9" />
        </svg>
      </button>

      <div v-if="groupDropdownOpen && !controlsDisabled" class="group-dropdown" role="listbox">
        <div class="group-list-scroll">
          <button
            v-for="g in groups"
            :key="g.id"
            type="button"
            class="group-option"
            :class="{ active: selectedGroup?.id === g.id }"
            role="option"
            :aria-selected="selectedGroup?.id === g.id"
            @click="pickGroup(g.id)"
          >
            <span class="group-option-name">{{ g.title }}</span>
            <span class="group-option-right">
              <svg v-if="g.isPrivate" class="lock-xs" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
                <rect x="3" y="11" width="18" height="11" rx="2" ry="2" />
                <path d="M7 11V7a5 5 0 0 1 10 0v4" />
              </svg>
              <span class="group-option-count tabular">{{ g.items.length }}</span>
            </span>
          </button>
          <div v-if="groups.length === 0" class="group-empty">{{ t('noGroups') }}</div>
        </div>
      </div>
    </section>

    <!-- 报错提示（清爽纯文字，不加卡片外框） -->
    <p v-if="submitErrorText" class="feedback-line is-error" role="alert">
      {{ submitErrorText }}
    </p>

    <!-- 6. 底部主按钮（重复时保持原名称并置灰不可点击） -->
    <button
      type="submit"
      class="btn-primary submit-btn"
      :class="{ 'is-success': Boolean(submitSuccessText) }"
      :disabled="controlsDisabled || submitting || !selectedGroup"
    >
      <svg v-if="submitSuccessText" class="icon-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
        <polyline points="20 6 9 17 4 12" />
      </svg>
      <span>{{ primaryBtnLabel }}</span>
    </button>
  </form>
</template>

<style scoped>
/* 内容区内边距与段落间距复用主站弹窗（16px 水平边距 + 14px 模块间距） */
.quick-form {
  padding: 14px 16px 16px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.section-block {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.label-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

/* 复用主站 .sp-field-label */
.field-label {
  font-size: 12.5px;
  font-weight: 500;
  line-height: 1.4;
  color: var(--sp-ink-secondary);
  flex-shrink: 0;
}

.dup-inline-hint {
  min-width: 0;
  font-size: 12px;
  font-weight: 500;
  line-height: 1.4;
  color: var(--sp-field-warn);
  text-align: right;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.url-line {
  width: 100%;
  text-align: left;
  font-size: 13px;
  font-weight: 500;
  line-height: 1.45;
  color: var(--sp-ink);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  padding: 1px 0;
  cursor: default;
  transition: color var(--sp-dur-fast) var(--sp-ease);
}

.url-line.is-toggleable {
  cursor: pointer;
}

.url-line.is-toggleable:hover {
  color: var(--sp-accent);
}

.url-unsupported {
  font-size: 12.5px;
  color: var(--sp-ink-muted);
  padding: 1px 0;
}

/* 图标行 */
.icon-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.icon-meta {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.icon-hint {
  font-size: 12px;
  line-height: 1.45;
  color: var(--sp-ink-muted);
}

.icon-preview-well {
  width: 44px;
  height: 44px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  flex-shrink: 0;
}

.icon-preview-well.is-disabled {
  background-color: var(--sp-subtle);
  color: var(--sp-ink-muted);
}

.skeleton-icon {
  width: 100%;
  height: 100%;
  background-color: var(--sp-subtle);
  animation: pulse-soft 1.4s ease-in-out infinite;
}

.icon-placeholder-svg {
  width: 18px;
  height: 18px;
  opacity: 0.58;
}

.favicon-img {
  width: 26px;
  height: 26px;
  object-fit: contain;
  display: block;
}

.text-icon-glyph {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #FFFFFF;
  font-size: 15px;
  font-weight: 600;
  letter-spacing: -0.02em;
}

/* 标题右侧工具：提取标题 | 域名前缀 | 域名 */
.title-tools {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.title-tools.is-disabled {
  opacity: 0.48;
}

.tool-link {
  font-size: 12px;
  font-weight: 500;
  color: var(--sp-ink-muted);
  display: inline-flex;
  align-items: center;
  transition: color var(--sp-dur-fast) var(--sp-ease);
}

.tool-link:hover:not(:disabled) {
  color: var(--sp-accent);
}

.tool-sep {
  font-size: 11px;
  color: var(--sp-border-strong);
}

.inline-warn {
  margin: 0;
  font-size: 12px;
  color: var(--sp-field-warn);
}

/* 分组下拉（100% 复用主站 NSelect size="medium"） */
.group-section {
  position: relative;
}

.field-skeleton {
  height: 38px;
  border-radius: var(--sp-ui-radius-sm);
}

.select-trigger {
  width: 100%;
  height: 38px;
  padding: 0 12px 0 14px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
  color: var(--sp-ink);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 14px;
  transition:
    border-color var(--sp-dur-fast) var(--sp-ease),
    box-shadow var(--sp-dur-fast) var(--sp-ease),
    background-color var(--sp-dur-fast) var(--sp-ease);
}

.select-trigger:hover:not(:disabled) {
  border-color: var(--sp-hover-border);
  box-shadow: 0 0 8px var(--sp-hover-ring);
}

.select-trigger.is-open,
.select-trigger:focus-visible:not(:disabled) {
  outline: none;
  border-color: var(--sp-accent);
  box-shadow: 0 0 0 2px var(--sp-focus-ring);
}

.select-trigger:disabled {
  background-color: var(--sp-subtle);
  color: var(--sp-ink-muted);
  opacity: 1;
}

.select-value {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.select-chevron {
  width: 16px;
  height: 16px;
  color: var(--sp-ink-muted);
  flex-shrink: 0;
  transition: transform var(--sp-dur-fast) var(--sp-ease);
}

.select-chevron.rotated {
  transform: rotate(180deg);
}

.group-dropdown {
  position: absolute;
  left: 0;
  right: 0;
  bottom: calc(100% + 4px);
  z-index: 30;
  border-radius: var(--sp-ui-radius-sm);
  background-color: var(--sp-surface);
  border: 1px solid var(--sp-border);
  box-shadow: var(--sp-shadow-md);
  overflow: hidden;
}

.group-list-scroll {
  max-height: 210px;
  overflow-y: auto;
  padding: 4px;
}

.group-option {
  width: 100%;
  min-height: 34px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 6px 10px;
  border-radius: var(--sp-ui-radius-xs);
  font-size: 13px;
  color: var(--sp-ink);
  text-align: left;
  transition:
    background-color var(--sp-dur-fast) var(--sp-ease),
    color var(--sp-dur-fast) var(--sp-ease);
}

.group-option:hover {
  background-color: var(--sp-subtle);
}

.group-option.active {
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
  font-weight: 500;
}

.group-option-name {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.group-option-right {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  flex-shrink: 0;
}

.lock-xs {
  width: 12px;
  height: 12px;
  color: var(--sp-ink-muted);
}

.group-option-count {
  font-size: 11.5px;
  color: var(--sp-ink-muted);
}

.group-empty {
  padding: 12px;
  text-align: center;
  font-size: 12.5px;
  color: var(--sp-ink-muted);
}

/* 报错提示（清爽纯文字行） */
.feedback-line {
  margin: -4px 0 -2px;
  font-size: 12.5px;
  line-height: 1.45;
  word-break: break-word;
}

.feedback-line.is-error {
  color: var(--sp-crimson);
}

.submit-btn {
  margin-top: 2px;
}
</style>
