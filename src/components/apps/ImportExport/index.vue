<script setup lang="ts">
import { ref } from 'vue'
import type { UploadFileInfo } from 'naive-ui'
import { NAlert, NButton, NCheckbox, NCheckboxGroup, NDivider, NSpace, NUpload, NUploadDragger, useMessage } from 'naive-ui'
import { RoundCardModal, SvgIcon } from '@/components/common'
import type { IconGroup, ImportJsonResult } from '@/utils/jsonImportExport'
import { ConfigVersionLowError, FormatError, exportJson, importJsonString } from '@/utils/jsonImportExport'
import { edit as addGroup, deletes as deleteGroups, getList as getGroupList } from '@/api/panel/itemIconGroup'
import { addMultiple as addMultipleIcons, deletes as deleteIcons, getListByGroupId } from '@/api/panel/itemIcon'
import { usePanelState } from '@/store'
import { t } from '@/locales'

interface ItemGroup extends Panel.ItemIconGroup {
  items?: Panel.ItemInfo[]
}

const ms = useMessage()
const panelState = usePanelState()

const jsonData = ref<string | null>(null)
const importWarning = ref<string[]>([])
const importRoundModalShow = ref(false)
const exportRoundModalShow = ref(false)
const loading = ref(false)
const uploadLoading = ref(false)
const version = ref('1.00')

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

async function importIcons(): Promise<string | null> {
  const groups = importObj.value?.geticons()
  const batchSize = 50
  let tempGroupId: number | null = null

  if (!groups)
    return null

  if (importMode.value === 'overwrite') {
    try {
      const tempRes = await addGroup<Panel.ItemIconGroup>({
        title: '__IMPORT_TEMP__',
        sort: 999999,
        groupType: 'website',
      })
      if (tempRes.code === 0 && tempRes.data?.id)
        tempGroupId = tempRes.data.id as number
    }
    catch {
      // ignore temp group error
    }

    async function deleteAllGroupsOnce() {
      const [{ code: code1, data: data1 }, { code: code2, data: data2 }] = await Promise.all([
        getGroupList<Common.ListResponse<ItemGroup[]>>('website'),
        getGroupList<Common.ListResponse<ItemGroup[]>>('webpage'),
      ])

      const allExistingGroups: ItemGroup[] = []
      if (code1 === 0 && data1?.list)
        allExistingGroups.push(...data1.list)
      if (code2 === 0 && data2?.list)
        allExistingGroups.push(...data2.list)

      const groupIds = allExistingGroups
        .filter(g => (g.title || '') !== '__IMPORT_TEMP__')
        .map(g => Number(g.id))
        .filter(id => Number.isFinite(id) && id > 0)

      if (groupIds.length === 0)
        return 0

      for (const gid of groupIds) {
        const iconRes = await getListByGroupId<Common.ListResponse<Panel.ItemInfo[]>>(gid)
        if (iconRes.code === 0 && iconRes.data?.list) {
          const iconIds = iconRes.data.list
            .map(i => Number(i.id))
            .filter(id => Number.isFinite(id) && id > 0)
          if (iconIds.length > 0)
            await deleteIcons(iconIds)
        }
      }

      for (const gid of groupIds)
        await deleteGroups([gid])

      return groupIds.length
    }

    for (let round = 1; round <= 3; round++) {
      const deletedCount = await deleteAllGroupsOnce()
      if (deletedCount === 0)
        break
    }
  }

  try {
    for (let i = 0; i < groups.length; i++) {
      const element = groups[i]
      const createGroupResponse = await addGroup<Panel.ItemIconGroup>({
        title: element.title,
        sort: element.sort,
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
            sort: iconElement.sort,
            icon: iconElement.icon,
            url: iconElement.url,
            lanUrl: iconElement.lanUrl,
            extraLinks: Array.isArray(iconElement.extraLinks) ? iconElement.extraLinks : undefined,
            description: iconElement.description,
            note: iconElement.note || '',
            openMethod: iconElement.openMethod,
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

    if (importMode.value === 'overwrite' && tempGroupId)
      await deleteGroups([tempGroupId])

    return null
  }
  catch (error) {
    if (error instanceof Error)
      return `${t('common.failed')}: ${error.message}`
    return t('common.unknownError')
  }
}

async function exportIcons(): Promise<IconGroup[]> {
  const iconGroups: IconGroup[] = []
  const [{ code: code1, data: data1 }, { code: code2, data: data2 }] = await Promise.all([
    getGroupList<Common.ListResponse<ItemGroup[]>>('website'),
    getGroupList<Common.ListResponse<ItemGroup[]>>('webpage'),
  ])

  const allGroups: Array<ItemGroup & { groupType: 'website' | 'webpage' }> = []
  if (code1 === 0 && data1?.list)
    allGroups.push(...data1.list.map(g => ({ ...g, groupType: 'website' as const })))
  if (code2 === 0 && data2?.list)
    allGroups.push(...data2.list.map(g => ({ ...g, groupType: 'webpage' as const })))

  if (allGroups.length === 0)
    return []

  await Promise.all(allGroups.map(async (element) => {
    const group: IconGroup = {
      title: element.title as string,
      sort: (element.sort || 0) as number,
      groupType: element.groupType,
      children: [],
    }
    const res = await getListByGroupId<Common.ListResponse<Panel.ItemInfo[]>>(element.id)
    if (res.code === 0 && res.data?.list) {
      for (const iconElement of res.data.list) {
        group.children.push({
          icon: iconElement.icon,
          sort: iconElement.sort || 99999,
          title: iconElement.title,
          url: iconElement.url,
          lanUrl: iconElement.lanUrl || '',
          extraLinks: Array.isArray(iconElement.extraLinks) ? iconElement.extraLinks : [],
          description: iconElement.description || '',
          note: iconElement.note || '',
          openMethod: iconElement.openMethod || 1,
          pinned: !!iconElement.pinned,
        })
      }
    }
    iconGroups.push(group)
  }))

  return iconGroups
}

function handleFileChange(options: { file: UploadFileInfo; fileList: Array<UploadFileInfo> }) {
  if (!options.file.file)
    return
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
  reader.readAsText(options.file.file)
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
    jsonData.value = exportResult.string()
    exportResult.exportFile()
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
        accept=".sun-panel.json,.sunpanel.json,.json"
        directory-dnd
        :default-upload="false"
        :show-file-list="false"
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
        accept=".sun-panel.json,.sunpanel.json,.json"
        directory-dnd
        :default-upload="false"
        :show-file-list="false"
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

    <div class="text-center pt-1">
      <a
        href="https://hslr-s.github.io/sun-panel-tool-page/#/"
        target="_blank"
        rel="noopener noreferrer"
        class="text-xs underline"
        style="color: var(--sp-accent);"
      >
        {{ $t('apps.exportImport.transmuteStandard') }}
      </a>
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
  gap: 14px;
}

.sp-io-notice {
  padding: 10px 12px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  font-size: 12.5px;
  color: var(--sp-ink-secondary);
}

.sp-io-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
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
