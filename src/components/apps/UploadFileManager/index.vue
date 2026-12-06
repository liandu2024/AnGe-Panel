<script setup lang="ts">
import { NButton, NEllipsis, NImage, NImageGroup, NInput, NSpin, useDialog, useMessage, useOsTheme } from 'naive-ui'
import { computed, onMounted, ref, watch } from 'vue'
import { deletes, getList } from '@/api/system/file'
import { AppPagination, RoundCardModal, SvgIcon } from '@/components/common'
import { copyToClipboard, timeFormat } from '@/utils/cmn'
import { t } from '@/locales'
import { useAppStore, usePanelState } from '@/store'

interface InfoModalState {
  show: boolean
  fileInfo: File.Info | null
}

type UsageFilter = 'all' | 'inUse' | 'unused'

const ICON_PAGE_SIZE = 25
const WALLPAPER_PAGE_SIZE = 12
const ICON_PAGE_SIZES = [25, 50, 100]
const WALLPAPER_PAGE_SIZES = [12, 24, 48]
const BATCH_DELETE_CHUNK_SIZE = 200

const containerRef = ref<HTMLElement | null>(null)
const imageList = ref<File.Info[]>([])
const ms = useMessage()
const dialog = useDialog()
const panelStore = usePanelState()
const appStore = useAppStore()
const osTheme = useOsTheme()
const loading = ref(false)

const currentFileType = ref<'icon' | 'wallpaper'>('icon')
const usageFilter = ref<UsageFilter>('all')
const searchKeyword = ref('')
const currentPage = ref(1)
const pageSize = ref(ICON_PAGE_SIZE)

const isDarkNow = computed(() => {
  if (appStore.theme === 'dark')
    return true
  if (appStore.theme === 'light')
    return false
  return osTheme.value === 'dark'
})

function isMonoIconSrc(src?: string) {
  if (!src)
    return false
  const lower = src.toLowerCase()
  return lower.includes('/iconify-mono--') || lower.includes('/igoutu-mono-')
}

function getPreviewImgStyle(src?: string) {
  if (currentFileType.value === 'wallpaper')
    return 'width:100%;height:100%;object-fit:cover;'
  const base = 'max-width:56px;max-height:56px;object-fit:contain;'
  if (isDarkNow.value && isMonoIconSrc(src))
    return `${base}filter:brightness(0) invert(0.95);`
  return base
}

const currentTypeLabel = computed(() => (currentFileType.value === 'wallpaper' ? t('apps.baseSettings.wallpaper') : t('common.icon')))
const currentAssetCategoryLabel = computed(() => (currentFileType.value === 'wallpaper' ? t('apps.uploadsFileManager.wallpapers') : t('apps.uploadsFileManager.iconAssets')))
const pageSizeOptions = computed(() => (currentFileType.value === 'wallpaper' ? WALLPAPER_PAGE_SIZES : ICON_PAGE_SIZES))

const inUseCount = computed(() => imageList.value.filter(it => Boolean(it.inUse)).length)
const unusedCount = computed(() => imageList.value.length - inUseCount.value)

const usageFilterOptions = computed<Array<{ key: UsageFilter; label: string; count: number }>>(() => [
  { key: 'all', label: t('apps.uploadsFileManager.filterAll'), count: imageList.value.length },
  { key: 'inUse', label: t('apps.uploadsFileManager.filterInUse'), count: inUseCount.value },
  { key: 'unused', label: t('apps.uploadsFileManager.filterUnused'), count: unusedCount.value },
])

const hasActiveFilter = computed(() => usageFilter.value !== 'all' || searchKeyword.value.trim() !== '')

const filteredList = computed(() => {
  const kw = searchKeyword.value.trim().toLowerCase()
  return imageList.value.filter((item) => {
    if (usageFilter.value === 'inUse' && !item.inUse)
      return false
    if (usageFilter.value === 'unused' && item.inUse)
      return false
    if (!kw)
      return true
    const nameMatch = (item.fileName || '').toLowerCase().includes(kw)
    const srcMatch = (item.src || '').toLowerCase().includes(kw)
    const refMatch = Array.isArray(item.refs) && item.refs.some(r => (r || '').toLowerCase().includes(kw))
    return nameMatch || srcMatch || refMatch
  })
})

const unusedTargetIds = computed(() => {
  if (usageFilter.value !== 'unused')
    return []
  return filteredList.value
    .filter(item => !item.inUse && typeof item.id === 'number' && item.id > 0)
    .map(item => item.id as number)
})

const totalPages = computed(() => Math.max(1, Math.ceil(filteredList.value.length / pageSize.value)))

const pagedList = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return filteredList.value.slice(start, start + pageSize.value)
})

watch([usageFilter, searchKeyword], () => {
  currentPage.value = 1
})

watch(totalPages, (maxPage) => {
  if (currentPage.value > maxPage)
    currentPage.value = maxPage
})

function scrollToListTop() {
  const scrollHost = containerRef.value?.closest('.sp-starter-body')
  if (scrollHost instanceof HTMLElement)
    scrollHost.scrollTo({ top: 0, behavior: 'smooth' })
}

function handlePageChange(page: number) {
  currentPage.value = page
  scrollToListTop()
}

function handlePageSizeChange(nextSize: number) {
  pageSize.value = nextSize
  currentPage.value = 1
  scrollToListTop()
}

function handleResetFilters() {
  usageFilter.value = 'all'
  searchKeyword.value = ''
  currentPage.value = 1
}

const infoModalState = ref<InfoModalState>({
  show: false,
  fileInfo: null,
})

let fileListSeq = 0
const deletingIds = ref<Set<number>>(new Set())
const batchDeleting = ref(false)
const settingWallpaper = ref(false)

async function getFileList() {
  const seq = ++fileListSeq
  const reqType = currentFileType.value
  loading.value = true
  try {
    const { code, data, msg } = await getList<Common.ListResponse<File.Info[]>>(reqType)
    if (seq !== fileListSeq || reqType !== currentFileType.value)
      return
    if (code === 0)
      imageList.value = data.list || []
    else if (msg)
      ms.error(msg)
  }
  catch {
    if (seq === fileListSeq)
      ms.error(t('common.networkError'))
  }
  finally {
    if (seq === fileListSeq)
      loading.value = false
  }
}

function handleSwitchType(nextType: 'icon' | 'wallpaper') {
  if (currentFileType.value === nextType)
    return
  currentFileType.value = nextType
  usageFilter.value = 'all'
  searchKeyword.value = ''
  currentPage.value = 1
  pageSize.value = nextType === 'wallpaper' ? WALLPAPER_PAGE_SIZE : ICON_PAGE_SIZE
  getFileList()
}

async function copyImageUrl(text: string) {
  const res = await copyToClipboard(text)
  if (res)
    ms.success(t('apps.uploadsFileManager.copySuccess'))
  else
    ms.error(t('apps.uploadsFileManager.copyFailed'))
}

function handleDelete(item: File.Info) {
  if (batchDeleting.value || (item.id && deletingIds.value.has(item.id)))
    return
  if (item.inUse) {
    const refs = (item.refs || []).join('、')
    ms.warning(refs ? t('apps.uploadsFileManager.inUseDeleteBlockedWithRefs', { refs }) : t('apps.uploadsFileManager.inUseDeleteBlocked'))
    return
  }
  dialog.warning({
    title: t('common.warning'),
    content: t('apps.uploadsFileManager.deleteWarningText'),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    transformOrigin: 'center',
    onPositiveClick: () => {
      if (item.id)
        deleteImage(item.id)
    },
  })
}

function handleBatchDeleteUnused() {
  if (batchDeleting.value || loading.value || deletingIds.value.size > 0)
    return
  const ids = [...unusedTargetIds.value]
  if (ids.length === 0)
    return
  const categoryLabel = currentAssetCategoryLabel.value
  const hasSearch = searchKeyword.value.trim() !== ''
  dialog.warning({
    title: t('apps.uploadsFileManager.batchDeleteUnusedTitle'),
    content: t(
      hasSearch ? 'apps.uploadsFileManager.batchDeleteUnusedFilteredConfirm' : 'apps.uploadsFileManager.batchDeleteUnusedConfirm',
      { count: ids.length, type: categoryLabel },
    ),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    transformOrigin: 'center',
    onPositiveClick: () => batchDeleteUnusedImages(ids, categoryLabel),
  })
}

async function batchDeleteUnusedImages(ids: number[], categoryLabel: string) {
  if (batchDeleting.value || ids.length === 0)
    return
  batchDeleting.value = true
  let deletedCount = 0
  let failedMsg = ''
  try {
    for (let i = 0; i < ids.length; i += BATCH_DELETE_CHUNK_SIZE) {
      const chunk = ids.slice(i, i + BATCH_DELETE_CHUNK_SIZE)
      const { code, msg } = await deletes(chunk)
      if (code === 0) {
        deletedCount += chunk.length
      }
      else {
        failedMsg = msg || t('common.deleteFail')
        break
      }
    }

    if (failedMsg)
      ms.error(failedMsg)
    else if (deletedCount > 0)
      ms.success(t('apps.uploadsFileManager.batchDeleteUnusedSuccess', { count: deletedCount, type: categoryLabel }))

    await getFileList()
  }
  catch {
    ms.error(t('common.failed'))
    await getFileList()
  }
  finally {
    batchDeleting.value = false
  }
}

async function deleteImage(id: number) {
  if (deletingIds.value.has(id))
    return
  deletingIds.value.add(id)
  try {
    const { code, msg } = await deletes([id])
    if (code === 0) {
      ms.success(t('common.deleteSuccess'))
      await getFileList()
    }
    else {
      ms.error(msg || t('common.deleteFail'))
    }
  }
  catch {
    ms.error(t('common.failed'))
  }
  finally {
    deletingIds.value.delete(id)
  }
}

function handleInfoClick(fileInfo: File.Info) {
  infoModalState.value.fileInfo = fileInfo
  infoModalState.value.show = true
}

async function handleSetWallpaper(imgSrc: string) {
  if (settingWallpaper.value)
    return
  settingWallpaper.value = true
  const prevSrc = panelStore.panelConfig.backgroundImageSrc
  const prevCleanMode = panelStore.panelConfig.cleanCanvasMode

  panelStore.panelConfig.backgroundImageSrc = imgSrc
  panelStore.panelConfig.cleanCanvasMode = false
  panelStore.recordState()

  try {
    const { ok, msg } = await panelStore.savePanelConfigToCloud()
    if (ok) {
      ms.success(t('apps.uploadsFileManager.setWallpaperSuccess'))
      getFileList()
    }
    else {
      panelStore.panelConfig.backgroundImageSrc = prevSrc
      panelStore.panelConfig.cleanCanvasMode = prevCleanMode
      panelStore.recordState()
      ms.error(msg || t('common.saveFail'))
    }
  }
  catch {
    panelStore.panelConfig.backgroundImageSrc = prevSrc
    panelStore.panelConfig.cleanCanvasMode = prevCleanMode
    panelStore.recordState()
    ms.error(t('common.saveFail'))
  }
  finally {
    settingWallpaper.value = false
  }
}

onMounted(() => {
  getFileList()
})
</script>

<template>
  <div ref="containerRef" class="sp-file-manager">
    <div class="sp-fm-header">
      <div class="sp-segment-group" role="group" :aria-label="$t('apps.uploadsFileManager.appName')">
        <button
          type="button"
          class="sp-segment-btn"
          :class="{ 'is-active': currentFileType === 'icon' }"
          :aria-pressed="currentFileType === 'icon'"
          @click="handleSwitchType('icon')"
        >
          {{ $t('apps.uploadsFileManager.iconAssets') }}
        </button>
        <button
          type="button"
          class="sp-segment-btn"
          :class="{ 'is-active': currentFileType === 'wallpaper' }"
          :aria-pressed="currentFileType === 'wallpaper'"
          @click="handleSwitchType('wallpaper')"
        >
          {{ $t('apps.uploadsFileManager.wallpapers') }}
        </button>
      </div>

      <div class="flex items-center gap-2">
        <span class="text-xs font-mono-tabular" style="color: var(--sp-ink-muted);">
          {{ $t('apps.uploadsFileManager.itemCount', { type: currentTypeLabel, count: filteredList.length }) }}
        </span>
        <NButton size="tiny" secondary :loading="loading" @click="getFileList">
          {{ $t('common.refresh') }}
        </NButton>
      </div>
    </div>

    <div class="sp-fm-toolbar">
      <div class="sp-fm-filter-group" role="group" :aria-label="$t('apps.uploadsFileManager.filterAll')">
        <button
          v-for="opt in usageFilterOptions"
          :key="opt.key"
          type="button"
          :aria-pressed="usageFilter === opt.key"
          class="sp-fm-filter-pill"
          :class="{ 'is-active': usageFilter === opt.key }"
          @click="usageFilter = opt.key"
        >
          <span>{{ opt.label }}</span>
          <span class="sp-fm-filter-count font-mono-tabular">{{ opt.count }}</span>
        </button>

        <button
          v-if="usageFilter === 'unused' && unusedTargetIds.length > 0"
          type="button"
          class="sp-fm-batch-delete-btn"
          :disabled="batchDeleting || loading"
          @click="handleBatchDeleteUnused"
        >
          <SvgIcon icon="lucide:trash-2" class="text-[13.5px]" />
          <span>{{ $t('apps.uploadsFileManager.batchDeleteUnused') }}</span>
        </button>
      </div>

      <search class="sp-fm-search">
        <NInput
          v-model:value="searchKeyword"
          size="small"
          clearable
          :input-props="{ 'type': 'search', 'enterkeyhint': 'search', 'autocorrect': 'off', 'autocapitalize': 'none', 'spellcheck': false, 'aria-label': $t('apps.uploadsFileManager.searchPlaceholder') }"
          :placeholder="$t('apps.uploadsFileManager.searchPlaceholder')"
        >
          <template #prefix>
            <SvgIcon icon="lucide:search" class="text-[14px] opacity-60" />
          </template>
        </NInput>
      </search>
    </div>

    <div class="sp-fm-tip">
      {{ $t('apps.uploadsFileManager.alertText') }} {{ $t('apps.uploadsFileManager.protectionTip') }}
    </div>

    <div v-if="loading" class="flex justify-center py-12">
      <NSpin size="small" />
    </div>

    <div v-else-if="imageList.length === 0" class="py-12 text-center text-sm" style="color: var(--sp-ink-muted);">
      {{ $t('apps.uploadsFileManager.nothingText') }}
    </div>

    <div v-else-if="filteredList.length === 0" class="sp-fm-empty-filter">
      <SvgIcon icon="lucide:search-x" class="text-[24px] opacity-55" />
      <span>{{ $t('apps.uploadsFileManager.noMatchText') }}</span>
      <NButton v-if="hasActiveFilter" size="tiny" secondary @click="handleResetFilters">
        {{ $t('apps.uploadsFileManager.resetFilters') }}
      </NButton>
    </div>

    <template v-else>
      <NImageGroup>
        <div class="sp-fm-grid" :class="currentFileType === 'wallpaper' ? 'is-wallpaper' : 'is-icon'">
          <div v-for="item in pagedList" :key="item.id ?? item.src" class="sp-fm-card">
            <div class="sp-fm-preview sp-checkerboard">
              <NImage
                :lazy="true"
                :src="item.src"
                :img-props="{ style: getPreviewImgStyle(item.src) }"
              />
              <span
                v-if="item.inUse"
                class="sp-fm-use-badge font-mono-tabular"
                :title="(item.refs || []).join('、')"
              >
                {{ $t('apps.uploadsFileManager.inUse') }}{{ item.refCount ? ` · ${item.refCount}` : '' }}
              </span>
            </div>

            <div class="sp-fm-meta">
              <NEllipsis class="text-xs font-medium" style="color: var(--sp-ink);">
                {{ item.fileName }}
              </NEllipsis>
              <div class="sp-fm-actions">
                <button
                  type="button"
                  class="sp-fm-btn"
                  :title="$t('apps.uploadsFileManager.copyLink')"
                  :aria-label="$t('apps.uploadsFileManager.copyLink')"
                  @click="copyImageUrl(item.src)"
                >
                  <SvgIcon icon="lucide:copy" class="text-[14px]" />
                </button>
                <button
                  type="button"
                  class="sp-fm-btn"
                  :title="timeFormat(item.createTime)"
                  :aria-label="$t('apps.uploadsFileManager.infoTitle')"
                  @click="handleInfoClick(item)"
                >
                  <SvgIcon icon="lucide:info" class="text-[14px]" />
                </button>
                <button
                  v-if="currentFileType === 'wallpaper'"
                  type="button"
                  class="sp-fm-btn"
                  :title="$t('apps.uploadsFileManager.setWallpaper')"
                  :aria-label="$t('apps.uploadsFileManager.setWallpaper')"
                  @click="handleSetWallpaper(item.src)"
                >
                  <SvgIcon icon="lucide:wallpaper" class="text-[14px]" />
                </button>
                <button
                  type="button"
                  class="sp-fm-btn is-danger"
                  :class="{ 'is-disabled': item.inUse }"
                  :title="item.inUse ? $t('apps.uploadsFileManager.inUseTooltip', { refs: (item.refs || []).join('、') }) : $t('common.delete')"
                  :aria-label="item.inUse ? $t('apps.uploadsFileManager.inUseTooltip', { refs: (item.refs || []).join('、') }) : $t('common.delete')"
                  @click="handleDelete(item)"
                >
                  <SvgIcon icon="lucide:trash-2" class="text-[14px]" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </NImageGroup>

      <AppPagination
        :page="currentPage"
        :page-size="pageSize"
        :item-count="filteredList.length"
        :page-sizes="pageSizeOptions"
        @update:page="handlePageChange"
        @update:page-size="handlePageSizeChange"
      />
    </template>

    <RoundCardModal
      v-model:show="infoModalState.show"
      style="max-width: 380px; width: 90vw;"
      size="small"
      :title="$t('apps.uploadsFileManager.infoTitle')"
    >
      <div class="flex flex-col gap-3 text-xs">
        <div>
          <div class="mb-0.5" style="color: var(--sp-ink-muted);">
            {{ $t('apps.uploadsFileManager.fileName') }}
          </div>
          <div class="break-all font-medium" style="color: var(--sp-ink);">
            {{ infoModalState.fileInfo?.fileName }}
          </div>
        </div>
        <div>
          <div class="mb-0.5" style="color: var(--sp-ink-muted);">
            {{ $t('apps.uploadsFileManager.path') }}
          </div>
          <div class="break-all font-mono-tabular" style="color: var(--sp-ink);">
            {{ infoModalState.fileInfo?.src }}
          </div>
        </div>
        <div>
          <div class="mb-0.5" style="color: var(--sp-ink-muted);">
            {{ $t('apps.uploadsFileManager.uploadTime') }}
          </div>
          <div class="font-mono-tabular" style="color: var(--sp-ink);">
            {{ timeFormat(infoModalState.fileInfo?.createTime) }}
          </div>
        </div>
        <div v-if="infoModalState.fileInfo?.inUse && infoModalState.fileInfo?.refs?.length">
          <div class="mb-0.5" style="color: var(--sp-ink-muted);">
            {{ $t('apps.uploadsFileManager.usedBySites') }}
          </div>
          <div style="color: var(--sp-accent);">
            {{ infoModalState.fileInfo.refs.join('、') }}
          </div>
        </div>
      </div>
    </RoundCardModal>
  </div>
</template>

<style scoped>
.sp-file-manager {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.sp-fm-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.sp-segment-group {
  display: inline-flex;
  padding: 5px;
  gap: 2px;
  border-radius: var(--sp-ui-radius);
  border: none;
  box-shadow: inset 0 0 0 1px var(--sp-border);
  background-color: var(--sp-subtle);
}

.sp-segment-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 32px;
  border: none;
  background: transparent;
  padding: 0 14px;
  border-radius: max(0px, calc(var(--sp-ui-radius) - 5px));
  font-size: 12.5px;
  font-weight: 500;
  color: var(--sp-ink-secondary);
  cursor: pointer;
}

.sp-segment-btn.is-active {
  background-color: var(--sp-surface);
  color: var(--sp-accent);
}

.sp-fm-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}

.sp-fm-filter-group {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.sp-fm-filter-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 32px;
  padding: 0 14px;
  border-radius: var(--sp-ui-radius-xs);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
  color: var(--sp-ink-secondary);
  font-size: 12.5px;
  font-weight: 500;
  cursor: pointer;
  transition: border-color var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease);
}

.sp-fm-filter-pill:hover {
  border-color: var(--sp-hover-border);
  color: var(--sp-ink);
}

.sp-fm-filter-pill.is-active {
  border-color: var(--sp-accent);
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
  font-weight: 600;
}

.sp-fm-filter-count {
  font-size: 11px;
  opacity: 0.78;
}

.sp-fm-batch-delete-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 32px;
  padding: 0 12px;
  border-radius: var(--sp-ui-radius-xs);
  border: 1px solid color-mix(in srgb, var(--sp-crimson) 32%, transparent);
  background-color: color-mix(in srgb, var(--sp-crimson) 8%, transparent);
  color: var(--sp-crimson);
  font-size: 12.5px;
  font-weight: 500;
  cursor: pointer;
  transition: border-color var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease),
              transform var(--sp-dur-fast) var(--sp-ease);
}

.sp-fm-batch-delete-btn:hover:not(:disabled) {
  border-color: var(--sp-crimson);
  background-color: color-mix(in srgb, var(--sp-crimson) 14%, transparent);
}

.sp-fm-batch-delete-btn:active:not(:disabled) {
  transform: scale(0.98);
}

.sp-fm-batch-delete-btn:focus-visible {
  outline: 2px solid var(--sp-crimson);
  outline-offset: 1px;
}

.sp-fm-batch-delete-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.sp-fm-search {
  width: 220px;
  max-width: 100%;
  flex: 0 1 220px;
}

.sp-fm-empty-filter {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 36px 16px;
  font-size: 13px;
  color: var(--sp-ink-muted);
}

@media (max-width: 540px) {
  .sp-fm-search {
    width: 100%;
    flex: 1 1 100%;
  }
}

.sp-fm-tip {
  font-size: 12px;
  line-height: 1.5;
  color: var(--sp-ink-secondary);
}

.sp-fm-grid {
  display: grid;
  gap: 10px;
}

.sp-fm-grid.is-icon {
  grid-template-columns: repeat(auto-fill, minmax(126px, 1fr));
}

.sp-fm-grid.is-wallpaper {
  grid-template-columns: repeat(auto-fill, minmax(168px, 1fr));
}

.sp-fm-card {
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.sp-fm-preview {
  position: relative;
  height: 86px;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}

.sp-fm-grid.is-wallpaper .sp-fm-preview {
  height: 104px;
}

.sp-fm-use-badge {
  position: absolute;
  top: 6px;
  left: 6px;
  font-size: 11px;
  line-height: 1.1;
  padding: 3px 9px;
  border-radius: var(--sp-ui-radius-pill);
  background-color: #0f766e;
  color: #f4f4f5;
}

.sp-fm-meta {
  padding: 8px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  border-top: 1px solid var(--sp-border);
}

.sp-fm-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 4px;
}

.sp-fm-btn {
  width: 28px;
  height: 28px;
  border-radius: var(--sp-ui-radius-xs);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  color: var(--sp-ink-secondary);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: background-color var(--sp-dur-fast) var(--sp-ease), color var(--sp-dur-fast) var(--sp-ease);
}

.sp-fm-btn:hover {
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
}

.sp-fm-btn.is-danger:hover {
  color: var(--sp-crimson);
  background-color: rgba(185, 28, 28, 0.1);
}

.sp-fm-btn.is-disabled {
  opacity: 0.4;
  cursor: not-allowed;
}
</style>
