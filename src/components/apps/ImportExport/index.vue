<script setup lang="ts">
import { ref } from 'vue'
import type { UploadFileInfo, UploadInst } from 'naive-ui'
import { NAlert, NButton, NCheckbox, NCheckboxGroup, NDivider, NSpace, NUpload, NUploadDragger, useMessage } from 'naive-ui'
import { RoundCardModal, SvgIcon } from '@/components/common'
import type { IconGroup, ImportJsonResult } from '@/utils/jsonImportExport'
import { ConfigVersionLowError, FormatError, exportJson, importJsonString } from '@/utils/jsonImportExport'
import { edit as addGroup, getList as getGroupList } from '@/api/panel/itemIconGroup'
import type { ImportOverwriteGroupPayload } from '@/api/panel/itemIcon'
import { addMultiple as addMultipleIcons, getListByGroupId, importOverwrite } from '@/api/panel/itemIcon'
import { usePanelState } from '@/store'
import { normalizeNavigationUrl } from '@/utils/cmn'
import { t } from '@/locales'

interface ItemGroup extends Panel.ItemIconGroup {
  items?: Panel.ItemInfo[]
}

const ms = useMessage()
const panelState = usePanelState()

const appendUploadRef = ref<UploadInst | null>(null)
const overwriteUploadRef = ref<UploadInst | null>(null)
const jsonData = ref<string | null>(null)
const importWarning = ref<string[]>([])
const importRoundModalShow = ref(false)
const exportRoundModalShow = ref(false)
const loading = ref(false)
const uploadLoading = ref(false)
const version = ref(import.meta.env.VITE_APP_VERSION || '2.14')

const importObj = ref<ImportJsonResult | null>(null)
const importItems = ref<string[]>(['icons'])
const checkedItems = ref<string[]>(['icons'])
const importMode = ref<'append' | 'overwrite'>('append')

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

const MAX_IMPORT_FILE_BYTES = 5 * 1024 * 1024

function normalizeImportedUrl(raw?: string): string {
  const s = (raw || '').trim()
  if (!s)
    return ''
  return normalizeNavigationUrl(s)
}

function normalizeImportedExtraLinks(links?: Panel.ItemExtraLink[]): Panel.ItemExtraLink[] | undefined {
  if (!Array.isArray(links))
    return undefined
  return links
    .filter(lk => Boolean(lk && (lk.url || '').trim()))
    .map(lk => ({
      title: (lk.title || '').trim(),
      url: normalizeImportedUrl(lk.url),
    }))
}

async function importIcons(): Promise<string | null> {
  const groups = importObj.value?.geticons()
  const batchSize = 50

  if (!groups || groups.length === 0)
    return t('apps.exportImport.errorConfigFileFormat')

  // 覆盖模式：通过后端单事务原子接口校验并替换全部数据，失败时整批回滚不丢失用户原有数据
  if (importMode.value === 'overwrite') {
    try {
      const payload: ImportOverwriteGroupPayload[] = groups.map((element, gIdx) => ({
        title: (element.title || '').trim(),
        icon: (element.icon || '').trim(),
        description: (element.description || '').trim(),
        sort: (typeof element.sort === 'number' && element.sort > 0) ? element.sort : gIdx + 1,
        groupType: element.groupType || 'website',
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
      }))
      const res = await importOverwrite(payload)
      if (res.code !== 0)
        return res.msg || t('common.failed')
      return null
    }
    catch (error) {
      if (error instanceof Error)
        return `${t('common.failed')}: ${error.message}`
      return t('common.unknownError')
    }
  }

  try {
    // 写入前预检全部分组标题，避免追加模式中途报错产生部分写入
    for (let i = 0; i < groups.length; i++) {
      if (!(groups[i]?.title || '').trim())
        return t('apps.exportImport.errorConfigFileFormat')
    }

    for (let i = 0; i < groups.length; i++) {
      const element = groups[i]
      const createGroupResponse = await addGroup<Panel.ItemIconGroup>({
        title: (element.title || '').trim(),
        icon: (element.icon || '').trim() || undefined,
        description: (element.description || '').trim() || undefined,
        sort: (typeof element.sort === 'number' && element.sort > 0) ? element.sort : i + 1,
        groupType: element.groupType || 'website',
      })

      if (createGroupResponse.code !== 0)
        return createGroupResponse.msg || t('common.failed')

      const groupId = createGroupResponse.data?.id
      if (groupId && element.children?.length) {
        let addIcons: Panel.ItemInfo[] = []
        for (let iconI = 0; iconI < element.children.length; iconI++) {
          const iconElement = element.children[iconI]
          addIcons.push({
            title: iconElement.title,
            sort: (typeof iconElement.sort === 'number' && iconElement.sort > 0) ? iconElement.sort : iconI + 1,
            icon: iconElement.icon,
            url: normalizeImportedUrl(iconElement.url),
            urlTitle: iconElement.urlTitle || '',
            lanUrl: normalizeImportedUrl(iconElement.lanUrl),
            extraLinks: normalizeImportedExtraLinks(iconElement.extraLinks),
            description: iconElement.description,
            note: iconElement.note || '',
            openMethod: iconElement.openMethod || 2,
            pinned: !!(iconElement as unknown as { pinned?: boolean }).pinned,
            itemIconGroupId: groupId,
          })

          if (addIcons.length === batchSize || iconI === element.children.length - 1) {
            const response = await addMultipleIcons(addIcons)
            if (response.code !== 0)
              return response.msg || t('common.failed')
            addIcons = []
          }
        }
      }
    }

    return null
  }
  catch (error) {
    if (error instanceof Error)
      return `${t('common.failed')}: ${error.message}`
    return t('common.unknownError')
  }
}

async function exportIcons(): Promise<IconGroup[]> {
  const [resWebsite, resWebpage] = await Promise.all([
    getGroupList<Common.ListResponse<ItemGroup[]>>('website'),
    getGroupList<Common.ListResponse<ItemGroup[]>>('webpage'),
  ])
  if (resWebsite.code !== 0)
    throw new Error(resWebsite.msg || t('common.failed'))
  if (resWebpage.code !== 0)
    throw new Error(resWebpage.msg || t('common.failed'))

  const allGroups: Array<ItemGroup & { groupType: 'website' | 'webpage'; exportSort: number }> = []
  if (resWebsite.data?.list) {
    allGroups.push(...resWebsite.data.list.map((g, idx) => ({
      ...g,
      groupType: 'website' as const,
      exportSort: idx + 1,
    })))
  }
  if (resWebpage.data?.list) {
    allGroups.push(...resWebpage.data.list.map((g, idx) => ({
      ...g,
      groupType: 'webpage' as const,
      exportSort: idx + 1,
    })))
  }

  if (allGroups.length === 0)
    return []

  return Promise.all(allGroups.map(async (element): Promise<IconGroup> => {
    const res = await getListByGroupId<Common.ListResponse<Panel.ItemInfo[]>>(element.id)
    if (res.code !== 0)
      throw new Error(res.msg || t('common.failed'))

    // 后端已按 pinned DESC, sort ASC, created_at DESC 排好最终展示顺序，导出为连续正整数避免同为 9999 导入后乱序
    const children = (res.data?.list || []).map((iconElement, iIdx) => ({
      icon: iconElement.icon,
      sort: iIdx + 1,
      title: iconElement.title,
      url: iconElement.url,
      urlTitle: iconElement.urlTitle || '',
      lanUrl: iconElement.lanUrl || '',
      extraLinks: Array.isArray(iconElement.extraLinks) ? iconElement.extraLinks : [],
      description: iconElement.description || '',
      note: iconElement.note || '',
      openMethod: iconElement.openMethod || 2,
      pinned: !!iconElement.pinned,
    }))

    return {
      title: element.title as string,
      icon: element.icon || '',
      description: element.description || '',
      sort: element.exportSort,
      groupType: element.groupType,
      children,
    }
  }))
}

function clearUploadInputs() {
  appendUploadRef.value?.clear()
  overwriteUploadRef.value?.clear()
}

function handleFileChange(options: { file: UploadFileInfo; fileList: Array<UploadFileInfo> }) {
  const rawFile = options.file.file
  // 立即清空上传组件缓存列表，确保取消或完成后再次选择同一个备份文件也能正常触发 change
  clearUploadInputs()
  if (!rawFile)
    return
  if (rawFile.size > MAX_IMPORT_FILE_BYTES) {
    ms.error(t('apps.exportImport.errorConfigFileFormat'))
    return
  }
  uploadLoading.value = true
  const reader = new FileReader()
  reader.onload = () => {
    if (reader.result) {
      jsonData.value = reader.result as string
      importCheck()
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
  loading.value = true
  try {
    const exportResult = exportJson(version.value)
    if (checkedItems.value.includes('icons')) {
      const iconGroups = await exportIcons()
      exportResult.addIconsData(iconGroups)
    }
    jsonData.value = exportResult.exportFile()
    exportRoundModalShow.value = false
    ms.success(t('common.exportSuccess'))
  }
  catch {
    ms.error(t('common.failed'))
  }
  finally {
    loading.value = false
  }
}

async function handleStartImport() {
  loading.value = true
  try {
    if (checkedItems.value.includes('icons')) {
      const errMsg = await importIcons()
      if (errMsg !== null) {
        ms.error(`${t('common.failed')}: ${errMsg}`)
        return
      }
    }
    importRoundModalShow.value = false
    panelState.bumpGroupsVersion()
    ms.success(t('common.importSuccess'))
  }
  finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="sp-io-wrap">
    <div class="sp-io-notice">
      {{ $t('apps.exportImport.tip') }}
    </div>

    <div class="sp-io-grid">
      <NUpload
        ref="appendUploadRef"
        accept=".sun-panel.json,.sunpanel.json,.json,application/json"
        directory-dnd
        :default-upload="false"
        :show-file-list="false"
        :file-list="[]"
        @change="handleAppendUpload"
      >
        <NUploadDragger class="sp-io-dragger">
          <div class="sp-io-icon-box">
            <SvgIcon icon="lucide:file-plus-2" class="text-[20px]" />
          </div>
          <div class="sp-io-title">
            {{ $t('apps.exportImport.appendImport') }}
          </div>
          <div class="sp-io-desc">
            {{ $t('apps.exportImport.appendImportDesc') }}
          </div>
          <NButton type="primary" size="small" :loading="uploadLoading">
            {{ $t('apps.exportImport.selectAppendFile') }}
          </NButton>
        </NUploadDragger>
      </NUpload>

      <NUpload
        ref="overwriteUploadRef"
        accept=".sun-panel.json,.sunpanel.json,.json,application/json"
        directory-dnd
        :default-upload="false"
        :show-file-list="false"
        :file-list="[]"
        @change="handleOverwriteUpload"
      >
        <NUploadDragger class="sp-io-dragger">
          <div class="sp-io-icon-box is-warn">
            <SvgIcon icon="lucide:file-warning" class="text-[20px]" />
          </div>
          <div class="sp-io-title">
            {{ $t('apps.exportImport.overwriteImport') }}
          </div>
          <div class="sp-io-desc">
            {{ $t('apps.exportImport.overwriteImportDesc') }}
          </div>
          <NButton type="warning" size="small" secondary :loading="uploadLoading">
            {{ $t('apps.exportImport.selectOverwriteFile') }}
          </NButton>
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
      <NButton type="primary" size="small" secondary @click="exportRoundModalShow = true">
        <template #icon>
          <SvgIcon icon="lucide:download" />
        </template>
        {{ $t('apps.exportImport.export') }}
      </NButton>
    </div>

    <RoundCardModal v-model:show="importRoundModalShow" style="max-width: 420px; width: 92vw;" :title="$t('apps.exportImport.import')">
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

      <NDivider title-placement="left">
        {{ $t('apps.exportImport.selectImportData') }}
      </NDivider>

      <NSpace justify="center">
        <NCheckboxGroup v-model:value="checkedItems">
          <NCheckbox v-if="importItems.includes('icons')" value="icons" :label="$t('apps.exportImport.moduleIcon')" />
          <NCheckbox v-if="importItems.includes('style')" value="style" :label="$t('apps.exportImport.moduleStyle')" />
        </NCheckboxGroup>
      </NSpace>

      <template #footer>
        <div class="flex justify-end gap-2">
          <NButton size="small" secondary @click="importRoundModalShow = false">
            {{ $t('common.cancel') }}
          </NButton>
          <NButton type="primary" size="small" :disabled="checkedItems.length === 0" :loading="loading" @click="handleStartImport">
            {{ $t('common.continue') }}
          </NButton>
        </div>
      </template>
    </RoundCardModal>

    <RoundCardModal v-model:show="exportRoundModalShow" style="max-width: 420px; width: 92vw;" :title="$t('apps.exportImport.export')">
      <NDivider title-placement="left">
        {{ $t('apps.exportImport.selectExportData') }}
      </NDivider>

      <NSpace justify="center">
        <NCheckboxGroup v-model:value="checkedItems">
          <NCheckbox v-if="importItems.includes('icons')" value="icons" :label="$t('apps.exportImport.moduleIcon')" />
          <NCheckbox v-if="importItems.includes('style')" value="style" :label="$t('apps.exportImport.moduleStyle')" />
        </NCheckboxGroup>
      </NSpace>

      <template #footer>
        <div class="flex justify-end gap-2">
          <NButton size="small" secondary @click="exportRoundModalShow = false">
            {{ $t('common.cancel') }}
          </NButton>
          <NButton type="primary" size="small" :disabled="checkedItems.length === 0" :loading="loading" @click="handleStartExport">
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
  gap: 16px;
}

.sp-io-notice {
  padding: 10px 12px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  font-size: 12.5px;
  line-height: 1.5;
  color: var(--sp-ink-secondary);
}

.sp-io-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.sp-io-dragger {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  padding: 22px 14px !important;
  gap: 8px;
}

.sp-io-icon-box {
  width: 40px;
  height: 40px;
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
  color: var(--sp-ink);
}

.sp-io-desc {
  font-size: 12px;
  color: var(--sp-ink-muted);
  margin-bottom: 4px;
}

.sp-io-export-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 14px 16px;
  border-radius: var(--sp-ui-radius);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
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

@media (max-width: 640px) {
  .sp-io-grid {
    grid-template-columns: 1fr;
  }
}
</style>
