<script setup lang="ts">
import { ref } from 'vue'
import type { UploadFileInfo, UploadInst } from 'naive-ui'
import { NAlert, NButton, NCheckbox, NCheckboxGroup, NDivider, NRadioButton, NRadioGroup, NSpace, NUpload, NUploadDragger, useMessage } from 'naive-ui'
import { RoundCardModal, SvgIcon } from '@/components/common'
import type { IconGroup, ImportJsonResult } from '@/utils/jsonImportExport'
import { ConfigVersionLowError, FormatError, importJsonString, normalizeImportedExtraLinks, normalizeImportedUrl } from '@/utils/jsonImportExport'
import type { BrowserBookmarkParseResult } from '@/utils/browserBookmarks'
import { BrowserBookmarkFormatError, isChromiumBookmarksJson, parseBrowserBookmarksHtml, parseChromiumBookmarksJson } from '@/utils/browserBookmarks'
import type { BackupZipImportResult, ImportGroupResult, ImportOverwriteGroupPayload } from '@/api/panel/itemIcon'
import { exportBackupZip, importAppend, importBackupZip, importOverwrite } from '@/api/panel/itemIcon'
import { usePanelState } from '@/store'
import { bytesToSize } from '@/utils/cmn'
import { t } from '@/locales'
import safariIcon from '@/assets/browser_svg/safari.svg'
import chromeIcon from '@/assets/browser_svg/chrome.svg'
import edgeIcon from '@/assets/browser_svg/edge.svg'

const ms = useMessage()
const panelState = usePanelState()

const appendUploadRef = ref<UploadInst | null>(null)
const overwriteUploadRef = ref<UploadInst | null>(null)
const jsonData = ref<string | null>(null)
const importWarning = ref<string[]>([])
const importRoundModalShow = ref(false)
const loading = ref(false)
const exportLoading = ref(false)
const uploadLoading = ref(false)
const version = ref(import.meta.env.VITE_APP_VERSION || '2.30')

const importObj = ref<ImportJsonResult | null>(null)
const pendingZipFile = ref<File | null>(null)
const pendingBookmarkResult = ref<BrowserBookmarkParseResult | null>(null)
const pendingBookmarkFileName = ref('')
const bookmarkTargetType = ref<'website' | 'webpage'>('website')
const importKind = ref<'json' | 'zip' | 'bookmarks'>('json')
const importItems = ref<string[]>(['icons'])
const checkedItems = ref<string[]>(['icons'])
const importMode = ref<'append' | 'overwrite'>('append')

const MAX_IMPORT_JSON_BYTES = 5 * 1024 * 1024
const MAX_IMPORT_BOOKMARK_BYTES = 20 * 1024 * 1024
const MAX_IMPORT_ZIP_BYTES = 256 * 1024 * 1024

function handleFileChangeWithMode(options: { file: UploadFileInfo; fileList: Array<UploadFileInfo> }, mode: 'append' | 'overwrite') {
  importMode.value = mode
  handleFileChange(options)
}

function handleAppendUpload(options: { file: UploadFileInfo; fileList: Array<UploadFileInfo> }) {
  handleFileChangeWithMode(options, 'append')
}

function handleOverwriteUpload(options: { file: UploadFileInfo; fileList: Array<UploadFileInfo> }) {
  handleFileChangeWithMode(options, 'overwrite')
}

function buildImportGroupsPayloadFromList(groups: IconGroup[] | undefined, overrideGroupType?: 'website' | 'webpage'): ImportOverwriteGroupPayload[] | null {
  if (!groups || groups.length === 0)
    return null

  for (let i = 0; i < groups.length; i++) {
    if (!(groups[i]?.title || '').trim())
      return null
  }

  return groups.map((element, gIdx) => {
    const resolvedGroupType = overrideGroupType || element.groupType || 'website'
    const defaultIcon = 'lucide:folder'
    return {
      title: (element.title || '').trim(),
      icon: overrideGroupType ? defaultIcon : ((element.icon || '').trim() || defaultIcon),
      description: (element.description || '').trim(),
      sort: (typeof element.sort === 'number' && element.sort > 0) ? element.sort : gIdx + 1,
      groupType: resolvedGroupType,
      isPrivate: Boolean(element.isPrivate),
      items: Array.isArray(element.children)
        ? element.children.map((iconElement, iIdx) => ({
          title: iconElement.title,
          sort: (typeof iconElement.sort === 'number' && iconElement.sort > 0) ? iconElement.sort : iIdx + 1,
          icon: iconElement.icon,
          url: normalizeImportedUrl(iconElement.url),
          urlTitle: iconElement.urlTitle || '',
          lanUrl: normalizeImportedUrl(iconElement.lanUrl),
          extraLinks: normalizeImportedExtraLinks(iconElement.extraLinks),
          description: iconElement.description || '',
          note: iconElement.note || '',
          openMethod: iconElement.openMethod || 2,
          pinned: !!(iconElement as unknown as { pinned?: boolean }).pinned,
        }))
        : [],
    }
  })
}

async function submitGroupsImport(payload: ImportOverwriteGroupPayload[] | null): Promise<{ errMsg: string | null; stats?: ImportGroupResult }> {
  if (!payload)
    return { errMsg: t('apps.exportImport.errorConfigFileFormat') }

  try {
    // 覆盖与追加均走后端单事务原子接口：覆盖完整替换，追加按完整域名跳过已有站点并合并同名分组
    const res = importMode.value === 'overwrite'
      ? await importOverwrite<ImportGroupResult>(payload)
      : await importAppend<ImportGroupResult>(payload)
    if (res.code !== 0)
      return { errMsg: res.msg || t('common.failed') }
    return { errMsg: null, stats: res.data }
  }
  catch (error) {
    if (error instanceof Error)
      return { errMsg: `${t('common.failed')}: ${error.message}` }
    return { errMsg: t('common.unknownError') }
  }
}

function clearUploadInputs() {
  appendUploadRef.value?.clear()
  overwriteUploadRef.value?.clear()
}

function isZipBackupFile(file: File): boolean {
  const name = (file.name || '').toLowerCase()
  const type = (file.type || '').toLowerCase()
  return name.endsWith('.zip') || type === 'application/zip' || type === 'application/x-zip-compressed'
}

function isHtmlBookmarkFile(file: File): boolean {
  const name = (file.name || '').toLowerCase()
  const type = (file.type || '').toLowerCase()
  return name.endsWith('.html') || name.endsWith('.htm') || type === 'text/html'
}

function openBookmarkConfirmModal(parsed: BrowserBookmarkParseResult, fileName: string) {
  importKind.value = 'bookmarks'
  pendingBookmarkResult.value = parsed
  pendingBookmarkFileName.value = fileName
  pendingZipFile.value = null
  importObj.value = null
  importItems.value = ['icons']
  checkedItems.value = ['icons']
  importWarning.value = []
  if (parsed.skippedNonWebLinks > 0)
    importWarning.value.push(t('apps.exportImport.bookmarkSkippedTip', { count: parsed.skippedNonWebLinks }))
  if (parsed.skippedDuplicateDomains > 0)
    importWarning.value.push(t('apps.exportImport.bookmarkDuplicateTip', { count: parsed.skippedDuplicateDomains }))
  importRoundModalShow.value = true
}

function handleFileChange(options: { file: UploadFileInfo; fileList: Array<UploadFileInfo> }) {
  const rawFile = options.file.file
  // 立即清空上传组件缓存列表，确保取消或完成后再次选择同一个备份文件也能正常触发 change
  clearUploadInputs()
  if (!rawFile)
    return

  importWarning.value = []
  if (isZipBackupFile(rawFile)) {
    if (rawFile.size <= 0 || rawFile.size > MAX_IMPORT_ZIP_BYTES) {
      ms.error(t('apps.exportImport.errorConfigFileFormat'))
      return
    }
    importKind.value = 'zip'
    pendingZipFile.value = rawFile
    pendingBookmarkResult.value = null
    importObj.value = null
    jsonData.value = null
    importItems.value = ['icons', 'style']
    checkedItems.value = ['icons', 'style']
    importRoundModalShow.value = true
    return
  }

  const isHtml = isHtmlBookmarkFile(rawFile)
  const sizeLimit = isHtml ? MAX_IMPORT_BOOKMARK_BYTES : MAX_IMPORT_JSON_BYTES
  if (rawFile.size <= 0 || rawFile.size > sizeLimit) {
    ms.error(t('apps.exportImport.errorConfigFileFormat'))
    return
  }

  uploadLoading.value = true
  const reader = new FileReader()
  reader.onload = () => {
    if (typeof reader.result === 'string' && reader.result) {
      const content = reader.result
      if (isHtml || /^\s*<!doctype\s+netscape-bookmark-file/i.test(content)) {
        try {
          const parsed = parseBrowserBookmarksHtml(content, {
            defaultGroupTitle: t('apps.exportImport.bookmarkDefaultGroup'),
            readingListTitle: t('apps.exportImport.bookmarkReadingList'),
            groupType: bookmarkTargetType.value,
          })
          openBookmarkConfirmModal(parsed, rawFile.name)
        }
        catch (err) {
          if (err instanceof BrowserBookmarkFormatError)
            ms.error(t('apps.exportImport.bookmarkParseError'))
          else
            ms.error(t('common.failed'))
        }
      }
      else {
        // 兼容直接拖入 Chrome / Edge 原生 Bookmarks JSON 文件
        let handledChromiumJson = false
        try {
          const maybeObj = JSON.parse(content.charCodeAt(0) === 0xFEFF ? content.slice(1) : content)
          if (isChromiumBookmarksJson(maybeObj)) {
            const parsed = parseChromiumBookmarksJson(maybeObj, {
              defaultGroupTitle: t('apps.exportImport.bookmarkDefaultGroup'),
              readingListTitle: t('apps.exportImport.bookmarkReadingList'),
              groupType: bookmarkTargetType.value,
            })
            openBookmarkConfirmModal(parsed, rawFile.name)
            handledChromiumJson = true
          }
        }
        catch {
          // 非 Chromium 书签 JSON，继续交由标准 Sun-Panel / AnGe-Panel JSON 校验
        }

        if (!handledChromiumJson) {
          importKind.value = 'json'
          pendingZipFile.value = null
          pendingBookmarkResult.value = null
          importItems.value = ['icons']
          checkedItems.value = ['icons']
          jsonData.value = content
          importCheck()
        }
      }
    }
    else {
      ms.error(`${t('common.failed')}: ${t('common.repeatLater')}`)
    }
    uploadLoading.value = false
  }
  reader.onerror = () => {
    ms.error(t('common.failed'))
    uploadLoading.value = false
  }
  reader.readAsText(rawFile)
}

function importCheck() {
  importWarning.value = []
  if (!jsonData.value) {
    ms.error(t('apps.exportImport.errorConfigFileFormat'))
    return
  }
  try {
    importObj.value = importJsonString(jsonData.value)
    if (importObj.value) {
      if (!importObj.value.isPassCheckMd5())
        importWarning.value.push(t('apps.exportImport.fileModified'))
      if (!importObj.value.isPassCheckConfigVersionOld())
        importWarning.value.push(t('apps.exportImport.warnConfigFileLow'))
      if (!importObj.value.isPassCheckConfigVersionNew())
        importWarning.value.push(t('apps.exportImport.softwareVersionLow'))
      importRoundModalShow.value = true
    }
  }
  catch (error) {
    if (error instanceof ConfigVersionLowError)
      ms.error(t('apps.exportImport.errorConfigFileLow'))
    else if (error instanceof FormatError)
      ms.error(t('apps.exportImport.errorConfigFileFormat'))
    else
      ms.error(t('common.failed'))
  }
}

async function handleStartExport() {
  if (exportLoading.value)
    return
  exportLoading.value = true
  try {
    const { blob, filename } = await exportBackupZip(version.value)
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = filename
    link.click()
    setTimeout(() => URL.revokeObjectURL(url), 1000)
    ms.success(t('common.exportSuccess'))
  }
  catch (error) {
    if (error instanceof Error && error.message)
      ms.error(`${t('common.failed')}: ${error.message}`)
    else
      ms.error(t('common.failed'))
  }
  finally {
    exportLoading.value = false
  }
}

async function handleStartImport() {
  loading.value = true
  try {
    if (importKind.value === 'zip') {
      if (!pendingZipFile.value) {
        ms.error(t('apps.exportImport.errorConfigFileFormat'))
        return
      }
      const res = await importBackupZip(pendingZipFile.value, {
        mode: importMode.value,
        importIcons: checkedItems.value.includes('icons'),
        importStyle: checkedItems.value.includes('style'),
      })
      if (res.code !== 0) {
        ms.error(`${t('common.failed')}: ${res.msg || t('common.failed')}`)
        return
      }
      const stats: BackupZipImportResult | undefined = res.data
      importRoundModalShow.value = false
      pendingZipFile.value = null
      if (checkedItems.value.includes('icons'))
        panelState.bumpGroupsVersion()
      if (stats?.styleRestored)
        await panelState.updatePanelConfigByCloud()
      if (stats && (stats.groups > 0 || stats.files > 0 || stats.styleRestored || (stats.skippedItems || 0) > 0)) {
        const skipped = stats.skippedItems || 0
        if (stats.items === 0 && stats.files === 0 && !stats.styleRestored && skipped > 0) {
          ms.success(t('apps.exportImport.importAllSkipped', { skipped }))
        }
        else if (skipped > 0) {
          const key = stats.styleRestored
            ? 'apps.exportImport.zipImportSummaryWithStyleAndSkipped'
            : 'apps.exportImport.zipImportSummaryWithSkipped'
          ms.success(t(key, {
            groups: stats.groups,
            items: stats.items,
            skipped,
            files: stats.files,
          }))
        }
        else {
          const key = stats.styleRestored
            ? 'apps.exportImport.zipImportSummaryWithStyle'
            : 'apps.exportImport.zipImportSummary'
          ms.success(t(key, {
            groups: stats.groups,
            items: stats.items,
            files: stats.files,
          }))
        }
      }
      else {
        ms.success(t('common.importSuccess'))
      }
      return
    }

    if (importKind.value === 'bookmarks') {
      const parsed = pendingBookmarkResult.value
      if (!parsed) {
        ms.error(t('apps.exportImport.bookmarkParseError'))
        return
      }
      const payload = buildImportGroupsPayloadFromList(parsed.groups, bookmarkTargetType.value)
      const { errMsg, stats } = await submitGroupsImport(payload)
      if (errMsg !== null) {
        ms.error(`${t('common.failed')}: ${errMsg}`)
        return
      }
      importRoundModalShow.value = false
      pendingBookmarkResult.value = null
      panelState.bumpGroupsVersion()
      const importedGroups = stats?.groups ?? parsed.groups.length
      const importedItems = stats?.items ?? parsed.totalItems
      const totalSkipped = (stats?.skippedItems || 0) + (parsed.skippedDuplicateDomains || 0)
      if (importedItems === 0 && totalSkipped > 0) {
        ms.success(t('apps.exportImport.importAllSkipped', { skipped: totalSkipped }))
      }
      else if (totalSkipped > 0) {
        ms.success(t('apps.exportImport.bookmarkImportSuccessWithSkipped', {
          groups: importedGroups,
          items: importedItems,
          skipped: totalSkipped,
        }))
      }
      else {
        ms.success(t('apps.exportImport.bookmarkImportSuccess', {
          groups: importedGroups,
          items: importedItems,
        }))
      }
      return
    }

    if (checkedItems.value.includes('icons')) {
      const payload = buildImportGroupsPayloadFromList(importObj.value?.geticons())
      const { errMsg, stats } = await submitGroupsImport(payload)
      if (errMsg !== null) {
        ms.error(`${t('common.failed')}: ${errMsg}`)
        return
      }
      importRoundModalShow.value = false
      panelState.bumpGroupsVersion()
      const skipped = stats?.skippedItems || 0
      if ((stats?.items || 0) === 0 && skipped > 0) {
        ms.success(t('apps.exportImport.importAllSkipped', { skipped }))
      }
      else if (skipped > 0) {
        ms.success(t('apps.exportImport.importSuccessWithSkipped', {
          groups: stats?.groups || 0,
          items: stats?.items || 0,
          skipped,
        }))
      }
      else {
        ms.success(t('common.importSuccess'))
      }
      return
    }
    importRoundModalShow.value = false
    panelState.bumpGroupsVersion()
    ms.success(t('common.importSuccess'))
  }
  catch (error) {
    if (error instanceof Error && error.message)
      ms.error(`${t('common.failed')}: ${error.message}`)
    else
      ms.error(t('common.failed'))
  }
  finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="sp-io-wrap">
    <div class="sp-io-notice">
      <div>{{ $t('apps.exportImport.tipLine1') }}</div>
      <div>{{ $t('apps.exportImport.tipLine2') }}</div>
      <div class="sp-io-notice-line">
        <span>{{ $t('apps.exportImport.tipLine3Prefix') }}</span>
        <span class="sp-io-inline-browser">
          <img :src="safariIcon" class="sp-io-browser-icon" alt="">
          <span>Safari</span>
        </span>
        <span class="sp-io-inline-sep">/</span>
        <span class="sp-io-inline-browser">
          <img :src="chromeIcon" class="sp-io-browser-icon" alt="">
          <span>Chrome</span>
        </span>
        <span class="sp-io-inline-sep">/</span>
        <span class="sp-io-inline-browser">
          <img :src="edgeIcon" class="sp-io-browser-icon" alt="">
          <span>Edge</span>
        </span>
        <span>{{ $t('apps.exportImport.tipLine3Suffix') }}</span>
      </div>
      <div>{{ $t('apps.exportImport.tipLine4') }}</div>
    </div>

    <div class="sp-io-grid">
      <NUpload
        ref="appendUploadRef"
        accept=".zip,.html,.htm,.sun-panel.json,.sunpanel.json,.json,application/zip,text/html,application/json"
        directory-dnd
        :default-upload="false"
        :show-file-list="false"
        :file-list="[]"
        @change="handleAppendUpload"
      >
        <NUploadDragger class="sp-io-dragger">
          <div class="sp-io-icon-box">
            <SvgIcon icon="lucide:file-plus-2" class="text-[19px]" />
          </div>
          <div class="sp-io-card-body">
            <div class="sp-io-title">
              {{ $t('apps.exportImport.appendImport') }}
            </div>
            <div class="sp-io-desc">
              {{ $t('apps.exportImport.appendImportDesc') }}
            </div>
            <NButton type="primary" size="small" :loading="uploadLoading">
              {{ $t('apps.exportImport.selectAppendFile') }}
            </NButton>
          </div>
        </NUploadDragger>
      </NUpload>

      <NUpload
        ref="overwriteUploadRef"
        accept=".zip,.html,.htm,.sun-panel.json,.sunpanel.json,.json,application/zip,text/html,application/json"
        directory-dnd
        :default-upload="false"
        :show-file-list="false"
        :file-list="[]"
        @change="handleOverwriteUpload"
      >
        <NUploadDragger class="sp-io-dragger">
          <div class="sp-io-icon-box is-warn">
            <SvgIcon icon="lucide:file-warning" class="text-[19px]" />
          </div>
          <div class="sp-io-card-body">
            <div class="sp-io-title">
              {{ $t('apps.exportImport.overwriteImport') }}
            </div>
            <div class="sp-io-desc">
              {{ $t('apps.exportImport.overwriteImportDesc') }}
            </div>
            <NButton type="warning" size="small" secondary :loading="uploadLoading">
              {{ $t('apps.exportImport.selectOverwriteFile') }}
            </NButton>
          </div>
        </NUploadDragger>
      </NUpload>
    </div>

    <div class="sp-io-export-bar">
      <div>
        <div class="text-[13.5px] font-semibold" style="color: var(--sp-ink);">
          {{ $t('apps.exportImport.backupExport') }}
        </div>
        <div class="text-xs mt-0.5" style="color: var(--sp-ink-muted);">
          {{ $t('apps.exportImport.backupExportDesc') }}
        </div>
      </div>
      <NButton type="primary" size="small" secondary :loading="exportLoading" @click="handleStartExport">
        <template #icon>
          <SvgIcon icon="lucide:download" />
        </template>
        {{ $t('apps.exportImport.export') }}
      </NButton>
    </div>

    <div class="sp-io-guide-box">
      <div class="sp-io-guide-head">
        <SvgIcon icon="lucide:info" class="text-[14px] shrink-0" />
        <span>{{ $t('apps.exportImport.browserGuideTitle') }}</span>
      </div>
      <div class="sp-io-guide-list">
        <div class="sp-io-guide-row">
          <span class="sp-io-browser-tag">
            <img :src="safariIcon" class="sp-io-browser-icon" alt="">
            <span>Safari</span>
          </span>
          <span class="sp-io-guide-text">{{ $t('apps.exportImport.browserGuideSafari') }}</span>
        </div>
        <div class="sp-io-guide-row">
          <span class="sp-io-browser-tag">
            <img :src="chromeIcon" class="sp-io-browser-icon" alt="">
            <span>Chrome</span>
          </span>
          <span class="sp-io-guide-text">{{ $t('apps.exportImport.browserGuideChrome') }}</span>
        </div>
        <div class="sp-io-guide-row">
          <span class="sp-io-browser-tag">
            <img :src="edgeIcon" class="sp-io-browser-icon" alt="">
            <span>Edge</span>
          </span>
          <span class="sp-io-guide-text">{{ $t('apps.exportImport.browserGuideEdge') }}</span>
        </div>
      </div>
    </div>

    <RoundCardModal v-model:show="importRoundModalShow" style="max-width: 440px; width: 92vw;" :title="$t('apps.exportImport.import')">
      <div v-if="importWarning.length > 0" class="mb-3">
        <NAlert :title="$t('common.warning')" type="warning">
          <div v-for="(text, index) in importWarning" :key="index">
            {{ text }}
          </div>
        </NAlert>
      </div>

      <div class="sp-mode-banner" :class="importMode === 'overwrite' ? 'is-warn' : 'is-safe'">
        <SvgIcon :icon="importMode === 'overwrite' ? 'lucide:alert-triangle' : 'lucide:check-circle-2'" class="text-[16px] shrink-0" />
        <span>
          {{ importMode === 'overwrite' ? $t('apps.exportImport.overwriteModeBanner') : $t('apps.exportImport.appendModeBanner') }}
        </span>
      </div>

      <div v-if="importKind === 'zip' && pendingZipFile" class="sp-zip-file-pill">
        <SvgIcon icon="lucide:folder-up" class="text-[15px] shrink-0" />
        <span class="truncate">{{ pendingZipFile.name }}</span>
        <span class="shrink-0 opacity-75">{{ bytesToSize(pendingZipFile.size) }}</span>
      </div>

      <div v-if="importKind === 'bookmarks' && pendingBookmarkResult" class="sp-zip-file-pill">
        <SvgIcon icon="lucide:file-text" class="text-[15px] shrink-0" />
        <span class="truncate">{{ pendingBookmarkFileName }}</span>
        <span class="shrink-0 opacity-80">
          {{ $t('apps.exportImport.bookmarkPreviewCount', { groups: pendingBookmarkResult.groups.length, items: pendingBookmarkResult.totalItems }) }}
        </span>
      </div>

      <template v-if="importKind === 'bookmarks'">
        <NDivider title-placement="left">
          {{ $t('apps.exportImport.bookmarkTargetCategory') }}
        </NDivider>

        <NSpace justify="center">
          <NRadioGroup v-model:value="bookmarkTargetType" size="small">
            <NRadioButton value="website">
              {{ $t('common.websiteNav') }}
            </NRadioButton>
            <NRadioButton value="webpage">
              {{ $t('common.webpageFav') }}
            </NRadioButton>
          </NRadioGroup>
        </NSpace>
      </template>

      <template v-else>
        <NDivider title-placement="left">
          {{ $t('apps.exportImport.selectImportData') }}
        </NDivider>

        <NSpace justify="center">
          <NCheckboxGroup v-model:value="checkedItems">
            <NCheckbox v-if="importItems.includes('icons')" value="icons" :label="importKind === 'zip' ? $t('apps.exportImport.moduleIconWithAssets') : $t('apps.exportImport.moduleIcon')" />
            <NCheckbox v-if="importItems.includes('style')" value="style" :label="$t('apps.exportImport.moduleStyleWithBg')" />
          </NCheckboxGroup>
        </NSpace>
      </template>

      <template #footer>
        <div class="flex justify-end gap-2">
          <NButton size="small" secondary @click="importRoundModalShow = false">
            {{ $t('common.cancel') }}
          </NButton>
          <NButton
            type="primary"
            size="small"
            :disabled="importKind !== 'bookmarks' && checkedItems.length === 0"
            :loading="loading"
            @click="handleStartImport"
          >
            {{ $t('common.continue') }}
          </NButton>
        </div>
      </template>
    </RoundCardModal>
  </div>
</template>

<style scoped>
.sp-io-wrap {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.sp-io-notice {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 12.5px;
  line-height: 1.55;
  color: var(--sp-ink-secondary);
}

.sp-io-notice-line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
}

.sp-io-inline-browser {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-weight: 500;
  color: var(--sp-ink);
}

.sp-io-inline-sep {
  color: var(--sp-ink-muted);
  opacity: 0.7;
}

.sp-io-browser-icon {
  width: 14px;
  height: 14px;
  display: block;
  flex-shrink: 0;
}

.sp-io-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.sp-io-dragger {
  display: flex;
  flex-direction: row;
  align-items: flex-start;
  text-align: left;
  padding: 14px 12px !important;
  gap: 10px;
}

.sp-io-card-body {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  min-width: 0;
  flex: 1;
  gap: 3px;
}

.sp-io-icon-box {
  width: 38px;
  height: 38px;
  margin-top: 1px;
  flex-shrink: 0;
  border-radius: var(--sp-ui-radius);
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
  display: flex;
  align-items: center;
  justify-content: center;
}

.sp-io-icon-box.is-warn {
  background-color: rgba(180, 83, 9, 0.12);
  color: var(--sp-amber);
}

.sp-io-title {
  font-size: 14px;
  font-weight: 600;
  line-height: 1.35;
  color: var(--sp-ink);
}

.sp-io-desc {
  font-size: 12px;
  line-height: 1.45;
  color: var(--sp-ink-muted);
  margin-bottom: 6px;
}

.sp-io-export-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 16px;
  border-radius: var(--sp-ui-radius);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
}

.sp-io-guide-box {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding: 12px 16px;
  border-radius: var(--sp-ui-radius);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
}

.sp-io-guide-head {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  font-weight: 600;
  color: var(--sp-ink);
}

.sp-io-guide-list {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.sp-io-guide-row {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 12px;
  line-height: 1.5;
}

.sp-io-browser-tag {
  display: inline-flex;
  align-items: center;
  justify-content: flex-start;
  gap: 5px;
  min-width: 82px;
  padding: 2px 8px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
  color: var(--sp-ink);
  font-size: 11.5px;
  font-weight: 600;
  flex-shrink: 0;
}

.sp-io-guide-text {
  color: var(--sp-ink-secondary);
}

.sp-mode-banner {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 12px;
  border-radius: var(--sp-ui-radius-sm);
  font-size: 12.5px;
}

.sp-mode-banner.is-safe {
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
}

.sp-mode-banner.is-warn {
  background-color: rgba(180, 83, 9, 0.12);
  color: var(--sp-amber);
}

.sp-zip-file-pill {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 10px;
  padding: 8px 10px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  color: var(--sp-ink-secondary);
  font-size: 12px;
}

@media (max-width: 640px) {
  .sp-io-grid {
    grid-template-columns: 1fr;
  }
}
</style>
