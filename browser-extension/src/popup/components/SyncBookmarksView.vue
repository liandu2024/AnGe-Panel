<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import type {
  BookmarkSourceKey,
  BookmarkSourceSnapshot,
  MergedBookmarkFolder,
  PanelGroupWithItems,
  ResolvedLang,
  SyncImportResult,
} from '@/shared/types'
import { flattenSourceBookmarks, resolveBookmarkRoots } from '@/shared/bookmarks'
import { translate } from '@/shared/i18n'
import { buildTextIconInfo } from '@/shared/textIcon'
import { extractItemDomainKey } from '@/shared/url'

const props = defineProps<{
  lang: ResolvedLang
  initialSource: BookmarkSourceKey
  websiteGroups: PanelGroupWithItems[]
  syncing: boolean
  syncResult: SyncImportResult | null
  syncError: string
}>()

const emit = defineEmits<{
  (e: 'back'): void
  (e: 'open-panel'): void
  (e: 'change-source', source: BookmarkSourceKey): void
  (e: 'execute-sync', payload: {
    sourceKey: BookmarkSourceKey
    folders: Array<{ title: string; items: Array<{ title: string; url: string }> }>
  }): void
}>()

const t = (key: Parameters<typeof translate>[1], params?: Record<string, string | number>) =>
  translate(props.lang, key, params)

const activeSource = ref<BookmarkSourceKey>(props.initialSource)
const scanning = ref(false)
const snapshots = ref<Record<BookmarkSourceKey, BookmarkSourceSnapshot | null>>({
  'bookmarks-bar': null,
  'other': null,
  'mobile': null,
})
/** 按单条记录粒度管理勾选态（仅非重复项可进入该集合） */
const selectedItemIds = ref<Set<string>>(new Set())
const expandedFolderIds = ref<Set<string>>(new Set())
const failedIconIds = ref<Set<string>>(new Set())

function getBookmarkFaviconUrl(pageUrl: string): string {
  try {
    if (typeof chrome === 'undefined' || !chrome.runtime?.getURL)
      return ''
    const u = new URL(chrome.runtime.getURL('/_favicon/'))
    u.searchParams.set('pageUrl', pageUrl)
    u.searchParams.set('size', '32')
    return u.toString()
  }
  catch {
    return ''
  }
}

function markIconFailed(id: string) {
  if (failedIconIds.value.has(id))
    return
  const next = new Set(failedIconIds.value)
  next.add(id)
  failedIconIds.value = next
}

function getFallbackGlyph(title: string, url: string) {
  return buildTextIconInfo(title, url)
}

const existingDomainSet = computed(() => {
  const set = new Set<string>()
  for (const g of props.websiteGroups) {
    for (const it of g.items) {
      const dk = extractItemDomainKey(it.url)
      if (dk)
        set.add(dk)
    }
  }
  return set
})

const currentFolders = computed(() => snapshots.value[activeSource.value]?.folders || [])

const allSelectableIds = computed(() => {
  const ids: string[] = []
  for (const f of currentFolders.value) {
    for (const it of f.items) {
      if (!it.isDuplicate)
        ids.push(it.id)
    }
  }
  return ids
})

const totalDuplicateCount = computed(() =>
  currentFolders.value.reduce((sum, f) => sum + f.duplicateCount, 0),
)

const selectedItemCount = computed(() => {
  let count = 0
  for (const id of allSelectableIds.value) {
    if (selectedItemIds.value.has(id))
      count++
  }
  return count
})

const selectedFolderPayload = computed(() => {
  const out: Array<{ title: string; items: Array<{ title: string; url: string }> }> = []
  for (const f of currentFolders.value) {
    const picked = f.items
      .filter(it => !it.isDuplicate && selectedItemIds.value.has(it.id))
      .map(it => ({ title: it.title, url: it.url }))
    if (picked.length > 0) {
      out.push({ title: f.title, items: picked })
    }
  }
  return out
})

function folderSelectableItems(folder: MergedBookmarkFolder) {
  return folder.items.filter(it => !it.isDuplicate)
}

function folderCheckState(folder: MergedBookmarkFolder): 'disabled' | 'none' | 'partial' | 'all' {
  const selectable = folderSelectableItems(folder)
  if (selectable.length === 0)
    return 'disabled'
  let picked = 0
  for (const it of selectable) {
    if (selectedItemIds.value.has(it.id))
      picked++
  }
  if (picked === 0)
    return 'none'
  if (picked === selectable.length)
    return 'all'
  return 'partial'
}

function folderSelectedCount(folder: MergedBookmarkFolder): number {
  let count = 0
  for (const it of folder.items) {
    if (!it.isDuplicate && selectedItemIds.value.has(it.id))
      count++
  }
  return count
}

function rootLooseTitle(key: BookmarkSourceKey): string {
  if (key === 'other')
    return t('rootLooseOther')
  if (key === 'mobile')
    return t('rootLooseMobile')
  return t('rootLooseBookmarksBar')
}

function selectAllDefaultForCurrentSource() {
  // 默认全选当前来源全部非重复记录；默认展开首组方便逐条核对
  selectedItemIds.value = new Set(allSelectableIds.value)
  expandedFolderIds.value = currentFolders.value.length > 0
    ? new Set([currentFolders.value[0].id])
    : new Set()
}

async function scanBrowserBookmarks() {
  scanning.value = true
  try {
    const tree = await chrome.bookmarks.getTree()
    const roots = resolveBookmarkRoots(tree)
    const keys: BookmarkSourceKey[] = ['bookmarks-bar', 'other', 'mobile']
    const nextSnapshots: Record<BookmarkSourceKey, BookmarkSourceSnapshot | null> = {
      'bookmarks-bar': null,
      'other': null,
      'mobile': null,
    }
    for (const k of keys) {
      nextSnapshots[k] = flattenSourceBookmarks(k, roots[k], existingDomainSet.value, rootLooseTitle(k))
    }
    snapshots.value = nextSnapshots
    selectAllDefaultForCurrentSource()
  }
  finally {
    scanning.value = false
  }
}

function switchSource(source: BookmarkSourceKey) {
  if (activeSource.value === source)
    return
  activeSource.value = source
  emit('change-source', source)
  selectAllDefaultForCurrentSource()
}

function handleSelectAll() {
  selectedItemIds.value = new Set(allSelectableIds.value)
}

function handleInvertSelection() {
  const next = new Set<string>()
  for (const id of allSelectableIds.value) {
    if (!selectedItemIds.value.has(id))
      next.add(id)
  }
  selectedItemIds.value = next
}

function handleClearSelection() {
  selectedItemIds.value = new Set()
}

function toggleFolder(folder: MergedBookmarkFolder) {
  const state = folderCheckState(folder)
  if (state === 'disabled')
    return
  const next = new Set(selectedItemIds.value)
  const selectable = folderSelectableItems(folder)
  if (state === 'all') {
    for (const it of selectable)
      next.delete(it.id)
  }
  else {
    for (const it of selectable)
      next.add(it.id)
  }
  selectedItemIds.value = next
}

function toggleSingleItem(id: string, isDuplicate: boolean) {
  if (isDuplicate)
    return
  const next = new Set(selectedItemIds.value)
  if (next.has(id))
    next.delete(id)
  else
    next.add(id)
  selectedItemIds.value = next
}

function toggleExpand(folderId: string) {
  const next = new Set(expandedFolderIds.value)
  if (next.has(folderId))
    next.delete(folderId)
  else
    next.add(folderId)
  expandedFolderIds.value = next
}

function handleStartSync() {
  if (props.syncing || selectedFolderPayload.value.length === 0)
    return
  emit('execute-sync', {
    sourceKey: activeSource.value,
    folders: selectedFolderPayload.value,
  })
}

watch(
  () => [props.lang, props.websiteGroups] as const,
  () => {
    void scanBrowserBookmarks()
  },
)

onMounted(() => {
  void scanBrowserBookmarks()
})
</script>

<template>
  <div class="sync-view">
    <!-- 顶部子页面栏（内边距与按钮风格复用主站弹窗头） -->
    <header class="sub-header">
      <div class="sub-header-left">
        <button type="button" class="ghost-icon-btn" :aria-label="t('backToQuickAdd')" @click="emit('back')">
          <svg class="icon-svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">
            <polyline points="15 18 9 12 15 6" />
          </svg>
        </button>
        <h1 class="sub-title">{{ t('syncTitle') }}</h1>
      </div>

      <button
        type="button"
        class="ghost-icon-btn"
        :title="t('refreshBookmarks')"
        :aria-label="t('refreshBookmarks')"
        :disabled="scanning || syncing"
        @click="scanBrowserBookmarks"
      >
        <svg class="icon-svg" :class="{ spinning: scanning }" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
          <polyline points="23 4 23 10 17 10" />
          <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10" />
        </svg>
      </button>
    </header>

    <!-- 同步完成结果态 -->
    <section v-if="syncResult" class="result-pane">
      <div class="result-icon-ring">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round">
          <polyline points="20 6 9 17 4 12" />
        </svg>
      </div>
      <h2 class="result-title">{{ t('syncDoneTitle') }}</h2>
      <p class="result-desc">
        {{ t('syncDoneDetail', { items: syncResult.items, groups: syncResult.groups, skipped: syncResult.skippedItems }) }}
      </p>
      <div class="result-actions">
        <button type="button" class="btn-primary" @click="emit('open-panel')">
          {{ t('openPanel') }}
        </button>
        <button type="button" class="btn-secondary" @click="emit('back')">
          {{ t('backToQuickAdd') }}
        </button>
      </div>
    </section>

    <template v-else>
      <!-- 来源三段切换 + 规则说明 + 全选/反选/取消 -->
      <section class="sync-controls">
        <div class="segmented-track cols-3" role="tablist">
          <button
            v-for="tab in ([
              { key: 'bookmarks-bar', label: t('sourceBookmarksBar') },
              { key: 'other', label: t('sourceOther') },
              { key: 'mobile', label: t('sourceMobile') },
            ] as const)"
            :key="tab.key"
            type="button"
            role="tab"
            class="segmented-btn"
            :class="{ active: activeSource === tab.key }"
            :aria-selected="activeSource === tab.key"
            @click="switchSource(tab.key)"
          >
            {{ tab.label }}
          </button>
        </div>

        <p class="rule-hint">{{ t('syncRuleHint') }}</p>

        <div class="bulk-action-row">
          <div class="bulk-btns">
            <button
              type="button"
              class="bulk-text-btn"
              :disabled="allSelectableIds.length === 0 || selectedItemCount === allSelectableIds.length"
              @click="handleSelectAll"
            >
              {{ t('selectAllShort') }}
            </button>
            <span class="bulk-sep" aria-hidden="true">|</span>
            <button
              type="button"
              class="bulk-text-btn"
              :disabled="allSelectableIds.length === 0"
              @click="handleInvertSelection"
            >
              {{ t('invertSelectShort') }}
            </button>
            <span class="bulk-sep" aria-hidden="true">|</span>
            <button
              type="button"
              class="bulk-text-btn"
              :disabled="selectedItemCount === 0"
              @click="handleClearSelection"
            >
              {{ t('clearSelectShort') }}
            </button>
          </div>
          <span class="selected-counter tabular">
            <template v-if="totalDuplicateCount > 0">
              {{ t('selectedWithDup', { count: selectedItemCount, dup: totalDuplicateCount }) }}
            </template>
            <template v-else>
              {{ t('selectedCount', { count: selectedItemCount }) }}
            </template>
          </span>
        </div>
      </section>

      <!-- 一级目录与逐条记录勾选列表 -->
      <section class="folder-list">
        <div v-if="scanning" class="list-skeleton">
          <div class="skeleton-line" />
          <div class="skeleton-line" />
          <div class="skeleton-line" />
        </div>

        <div v-else-if="currentFolders.length === 0" class="empty-source">
          {{ t('emptySource') }}
        </div>

        <div
          v-for="folder in currentFolders"
          v-else
          :key="folder.id"
          class="folder-item"
          :class="{ 'is-folder-disabled': folderCheckState(folder) === 'disabled' }"
        >
          <div class="folder-main-row">
            <button
              type="button"
              class="folder-check-btn"
              :disabled="folderCheckState(folder) === 'disabled'"
              :aria-label="folder.title"
              @click="toggleFolder(folder)"
            >
              <span class="checkbox-box" :class="folderCheckState(folder)">
                <svg v-if="folderCheckState(folder) === 'all'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round">
                  <polyline points="20 6 9 17 4 12" />
                </svg>
                <svg v-else-if="folderCheckState(folder) === 'partial'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round">
                  <line x1="6" y1="12" x2="18" y2="12" />
                </svg>
              </span>
            </button>

            <button type="button" class="folder-summary-btn" @click="toggleExpand(folder.id)">
              <span class="folder-info">
                <span class="folder-name-row">
                  <span class="folder-name">{{ folder.title }}</span>
                  <span v-if="folderCheckState(folder) === 'disabled'" class="dup-pill">{{ t('folderAllDuplicate') }}</span>
                  <span v-else class="folder-ratio tabular">
                    {{ folderSelectedCount(folder) }}/{{ folderSelectableItems(folder).length }}
                  </span>
                </span>
                <span class="folder-sub">
                  <template v-if="folder.isRootLoose">
                    {{ t('folderCountOnly', { count: folder.items.length }) }} · {{ t('rootLooseSubtitle') }}
                  </template>
                  <template v-else-if="folder.mergedSubfolders.length > 0">
                    {{ t('folderCountMerged', { count: folder.items.length, sub: folder.mergedSubfolders.length }) }}
                  </template>
                  <template v-else>
                    {{ t('folderCountOnly', { count: folder.items.length }) }}
                  </template>
                </span>
              </span>

              <svg
                class="expand-chevron"
                :class="{ rotated: expandedFolderIds.has(folder.id) }"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.9"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <polyline points="6 9 12 15 18 9" />
              </svg>
            </button>
          </div>

          <!-- 展开后的逐条记录列表：顶格左右对齐、带网站图标、单行「名称 域名(更小字体)」 -->
          <div v-if="expandedFolderIds.has(folder.id)" class="records-card">
            <button
              v-for="item in folder.items"
              :key="item.id"
              type="button"
              class="record-row"
              :class="{ 'is-dup': item.isDuplicate }"
              :disabled="item.isDuplicate"
              :title="`${item.title}\n${item.url}`"
              @click="toggleSingleItem(item.id, item.isDuplicate)"
            >
              <span
                class="checkbox-box sm"
                :class="item.isDuplicate ? 'disabled' : (selectedItemIds.has(item.id) ? 'all' : 'none')"
              >
                <svg v-if="!item.isDuplicate && selectedItemIds.has(item.id)" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.8" stroke-linecap="round" stroke-linejoin="round">
                  <polyline points="20 6 9 17 4 12" />
                </svg>
              </span>

              <span class="record-icon-box" aria-hidden="true">
                <img
                  v-if="getBookmarkFaviconUrl(item.url) && !failedIconIds.has(item.id)"
                  :src="getBookmarkFaviconUrl(item.url)"
                  alt=""
                  class="record-favicon"
                  loading="lazy"
                  @error="markIconFailed(item.id)"
                />
                <span
                  v-else
                  class="record-text-glyph"
                  :style="{ backgroundColor: getFallbackGlyph(item.title, item.url).backgroundColor }"
                >
                  {{ getFallbackGlyph(item.title, item.url).text }}
                </span>
              </span>

              <span class="record-inline">
                <span class="record-title">{{ item.title }}</span>
                <span class="record-domain tabular">{{ item.domainKey || item.url }}</span>
              </span>

              <span v-if="item.isDuplicate" class="dup-pill">{{ t('itemDuplicateBadge') }}</span>
            </button>
          </div>
        </div>
      </section>

      <!-- 底部吸底主按钮 -->
      <footer class="sync-footer">
        <p v-if="syncError" class="sync-error">{{ syncError }}</p>
        <button
          type="button"
          class="btn-primary"
          :disabled="syncing || selectedFolderPayload.length === 0"
          @click="handleStartSync"
        >
          <span v-if="syncing">{{ t('syncingIcons') }}</span>
          <span v-else-if="selectedFolderPayload.length === 0">{{ t('syncBtnEmpty') }}</span>
          <span v-else>{{ t('syncBtn', { groups: selectedFolderPayload.length, items: selectedItemCount }) }}</span>
        </button>
      </footer>
    </template>
  </div>
</template>

<style scoped>
.sync-view {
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

@keyframes spin-slow {
  to { transform: rotate(360deg); }
}

.spinning {
  animation: spin-slow 0.8s linear infinite;
}

.sync-controls {
  padding: 14px 16px 12px;
  border-bottom: 1px solid var(--sp-border);
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.rule-hint {
  margin: 0;
  font-size: 12px;
  line-height: 1.45;
  color: var(--sp-ink-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.bulk-action-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.bulk-btns {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.bulk-text-btn {
  font-size: 12.5px;
  font-weight: 500;
  color: var(--sp-accent);
  transition: color var(--sp-dur-fast) var(--sp-ease), opacity var(--sp-dur-fast) var(--sp-ease);
}

.bulk-text-btn:hover:not(:disabled) {
  color: var(--sp-accent-hover);
}

.bulk-text-btn:disabled {
  color: var(--sp-ink-muted);
  opacity: 0.52;
}

.bulk-sep {
  font-size: 11px;
  color: var(--sp-border-strong);
}

.selected-counter {
  font-size: 12px;
  color: var(--sp-ink-secondary);
  white-space: nowrap;
}

.checkbox-box {
  width: 17px;
  height: 17px;
  border-radius: var(--sp-ui-radius-check);
  border: 1.5px solid var(--sp-border-strong);
  background-color: var(--sp-surface);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  color: #FFFFFF;
  transition:
    background-color var(--sp-dur-fast) var(--sp-ease),
    border-color var(--sp-dur-fast) var(--sp-ease);
}

.checkbox-box.sm {
  width: 15px;
  height: 15px;
}

.checkbox-box.all,
.checkbox-box.partial {
  background-color: var(--sp-btn-primary-bg);
  border-color: var(--sp-btn-primary-bg);
}

.checkbox-box.disabled {
  background-color: var(--sp-subtle);
  border-color: var(--sp-border);
  opacity: 0.65;
}

.checkbox-box svg {
  width: 11px;
  height: 11px;
}

.checkbox-box.sm svg {
  width: 10px;
  height: 10px;
}

.folder-list {
  flex: 1;
  min-height: 150px;
  max-height: 318px;
  overflow-y: auto;
}

.list-skeleton {
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.empty-source {
  padding: 40px 16px;
  text-align: center;
  font-size: 13px;
  color: var(--sp-ink-muted);
}

.folder-item {
  border-bottom: 1px solid var(--sp-border);
  padding: 12px 16px;
}

.folder-item:last-child {
  border-bottom: none;
}

.folder-item.is-folder-disabled .folder-name {
  color: var(--sp-ink-muted);
}

.folder-main-row {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.folder-check-btn {
  padding-top: 2px;
  flex-shrink: 0;
}

.folder-summary-btn {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  text-align: left;
}

.folder-info {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.folder-name-row {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}

.folder-name {
  font-size: 13.5px;
  font-weight: 500;
  line-height: 1.4;
  color: var(--sp-ink);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.folder-ratio {
  font-size: 11.5px;
  color: var(--sp-ink-muted);
  flex-shrink: 0;
}

.folder-sub {
  font-size: 12px;
  line-height: 1.45;
  color: var(--sp-ink-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.expand-chevron {
  width: 15px;
  height: 15px;
  color: var(--sp-ink-muted);
  flex-shrink: 0;
  transition: transform var(--sp-dur-fast) var(--sp-ease);
}

.expand-chevron.rotated {
  transform: rotate(180deg);
}

/* 展开的逐条记录列表（顶格左右对齐，复用主站表格/列表圆角 --sp-ui-radius-sm） */
.records-card {
  margin: 10px 0 0;
  width: 100%;
  border-radius: var(--sp-ui-radius-sm);
  background-color: var(--sp-subtle);
  border: 1px solid var(--sp-border);
  overflow: hidden;
}

.record-row {
  width: 100%;
  height: 36px;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 12px;
  text-align: left;
  transition: background-color var(--sp-dur-fast) var(--sp-ease);
}

.record-row + .record-row {
  border-top: 1px solid var(--sp-border);
}

.record-row:hover:not(:disabled) {
  background-color: var(--sp-accent-tint);
}

.record-row.is-dup {
  opacity: 0.56;
  cursor: not-allowed;
}

.record-icon-box {
  width: 16px;
  height: 16px;
  border-radius: var(--sp-ui-radius-check);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  flex-shrink: 0;
}

.record-favicon {
  width: 16px;
  height: 16px;
  object-fit: contain;
  display: block;
}

.record-text-glyph {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #FFFFFF;
  font-size: 9.5px;
  font-weight: 600;
  line-height: 1;
}

.record-inline {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: baseline;
  gap: 6px;
  overflow: hidden;
}

.record-title {
  flex: 0 1 auto;
  min-width: 0;
  max-width: 62%;
  font-size: 12.5px;
  font-weight: 500;
  line-height: 1.35;
  color: var(--sp-ink);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.record-row.is-dup .record-title {
  color: var(--sp-ink-secondary);
}

.record-domain {
  flex: 1 1 auto;
  min-width: 0;
  font-size: 10.5px;
  line-height: 1.35;
  color: var(--sp-ink-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* 标签（复用主站 NTag tiny 圆角与边线） */
.dup-pill {
  padding: 1px 8px;
  border-radius: var(--sp-ui-radius-xs);
  background-color: var(--sp-surface);
  border: 1px solid var(--sp-border);
  font-size: 11px;
  line-height: 1.45;
  color: var(--sp-ink-muted);
  white-space: nowrap;
  flex-shrink: 0;
}

.sync-footer {
  padding: 12px 16px 16px;
  border-top: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.sync-error {
  margin: 0;
  font-size: 12.5px;
  color: var(--sp-crimson);
}

/* 同步完成态 */
.result-pane {
  padding: 24px 16px 16px;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 10px;
}

.result-icon-ring {
  width: 44px;
  height: 44px;
  border-radius: var(--sp-ui-radius-pill);
  background-color: var(--sp-emerald-bg);
  color: var(--sp-emerald);
  display: flex;
  align-items: center;
  justify-content: center;
}

.result-icon-ring svg {
  width: 22px;
  height: 22px;
}

.result-title {
  margin: 2px 0 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--sp-ink);
}

.result-desc {
  margin: 0;
  font-size: 13px;
  color: var(--sp-ink-secondary);
  line-height: 1.55;
}

.result-actions {
  margin-top: 8px;
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
</style>
