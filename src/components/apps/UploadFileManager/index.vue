<script setup lang="ts">
import { NButton, NEllipsis, NImage, NImageGroup, NSpin, useDialog, useMessage } from 'naive-ui'
import { computed, onMounted, ref } from 'vue'
import { deletes, getList } from '@/api/system/file'
import { set as savePanelConfig } from '@/api/panel/userConfig'
import { RoundCardModal, SvgIcon } from '@/components/common'
import { copyToClipboard, timeFormat } from '@/utils/cmn'
import { t } from '@/locales'
import { usePanelState } from '@/store'

interface InfoModalState {
  show: boolean
  fileInfo: File.Info | null
}

const imageList = ref<File.Info[]>([])
const ms = useMessage()
const dialog = useDialog()
const panelStore = usePanelState()
const loading = ref(false)

const currentFileType = ref<'icon' | 'wallpaper'>('icon')
const currentTypeLabel = computed(() => (currentFileType.value === 'wallpaper' ? t('apps.baseSettings.wallpaper') : t('common.icon')))

const infoModalState = ref<InfoModalState>({
  show: false,
  fileInfo: null,
})

let fileListSeq = 0

async function getFileList() {
  const seq = ++fileListSeq
  const reqType = currentFileType.value
  loading.value = true
  try {
    const { code, data } = await getList<Common.ListResponse<File.Info[]>>(reqType)
    if (seq !== fileListSeq || reqType !== currentFileType.value)
      return
    if (code === 0)
      imageList.value = data.list || []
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
    onPositiveClick: () => {
      if (item.id)
        deleteImage(item.id)
    },
  })
}

async function deleteImage(id: number) {
  try {
    const { code, msg } = await deletes([id])
    if (code === 0) {
      await getFileList()
      ms.success(t('common.deleteSuccess'))
    }
    else {
      ms.error(msg || t('common.deleteFail'))
    }
  }
  catch {
    ms.error(t('common.failed'))
  }
}

function handleInfoClick(fileInfo: File.Info) {
  infoModalState.value.fileInfo = fileInfo
  infoModalState.value.show = true
}

function handleSetWallpaper(imgSrc: string) {
  panelStore.panelConfig.backgroundImageSrc = imgSrc
  panelStore.panelConfig.cleanCanvasMode = false
  panelStore.recordState()
  savePanelConfig({ panel: panelStore.panelConfig }).then(({ code, msg }) => {
    if (code === 0)
      ms.success(t('apps.uploadsFileManager.setWallpaperSuccess'))
    else
      ms.error(msg || t('common.saveFail'))
  })
}

onMounted(() => {
  getFileList()
})
</script>

<template>
  <div class="sp-file-manager">
    <div class="sp-fm-header">
      <div class="sp-segment-group">
        <button
          type="button"
          class="sp-segment-btn"
          :class="{ 'is-active': currentFileType === 'icon' }"
          @click="handleSwitchType('icon')"
        >
          {{ $t('apps.uploadsFileManager.iconAssets') }}
        </button>
        <button
          type="button"
          class="sp-segment-btn"
          :class="{ 'is-active': currentFileType === 'wallpaper' }"
          @click="handleSwitchType('wallpaper')"
        >
          {{ $t('apps.uploadsFileManager.wallpapers') }}
        </button>
      </div>

      <div class="flex items-center gap-2">
        <span class="text-xs font-mono-tabular" style="color: var(--sp-ink-muted);">
          {{ $t('apps.uploadsFileManager.itemCount', { type: currentTypeLabel, count: imageList.length }) }}
        </span>
        <NButton size="tiny" secondary :loading="loading" @click="getFileList">
          {{ $t('common.refresh') }}
        </NButton>
      </div>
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

    <NImageGroup v-else>
      <div class="sp-fm-grid" :class="currentFileType === 'wallpaper' ? 'is-wallpaper' : 'is-icon'">
        <div v-for="item in imageList" :key="item.id ?? item.src" class="sp-fm-card">
          <div class="sp-fm-preview sp-checkerboard">
            <NImage
              :lazy="true"
              :src="item.src"
              :img-props="{ style: currentFileType === 'wallpaper' ? 'width:100%;height:100%;object-fit:cover;' : 'max-width:56px;max-height:56px;object-fit:contain;' }"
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
                @click="copyImageUrl(item.src)"
              >
                <SvgIcon icon="ion-copy" class="text-[13px]" />
              </button>
              <button
                type="button"
                class="sp-fm-btn"
                :title="timeFormat(item.createTime)"
                @click="handleInfoClick(item)"
              >
                <SvgIcon icon="mdi-information-box-outline" class="text-[14px]" />
              </button>
              <button
                v-if="currentFileType === 'wallpaper'"
                type="button"
                class="sp-fm-btn"
                :title="$t('apps.uploadsFileManager.setWallpaper')"
                @click="handleSetWallpaper(item.src)"
              >
                <SvgIcon icon="lucide:wallpaper" class="text-[13px]" />
              </button>
              <button
                type="button"
                class="sp-fm-btn is-danger"
                :class="{ 'is-disabled': item.inUse }"
                :title="item.inUse ? $t('apps.uploadsFileManager.inUseTooltip', { refs: (item.refs || []).join('、') }) : $t('common.delete')"
                @click="handleDelete(item)"
              >
                <SvgIcon icon="material-symbols-delete" class="text-[14px]" />
              </button>
            </div>
          </div>
        </div>
      </div>
    </NImageGroup>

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
  gap: 12px;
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
  padding: 2px;
  gap: 2px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
}

.sp-segment-btn {
  border: none;
  background: transparent;
  padding: 5px 14px;
  border-radius: var(--sp-ui-radius-xs);
  font-size: 12.5px;
  font-weight: 500;
  color: var(--sp-ink-secondary);
  cursor: pointer;
}

.sp-segment-btn.is-active {
  background-color: var(--sp-surface);
  color: var(--sp-accent);
  box-shadow: var(--sp-shadow-sm);
}

.sp-fm-tip {
  padding: 9px 12px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  font-size: 12px;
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
  font-size: 10px;
  line-height: 1;
  padding: 3px 6px;
  border-radius: var(--sp-ui-radius-pill);
  background-color: var(--sp-accent);
  color: #FFFFFF;
}

.dark .sp-fm-use-badge {
  color: #0B0C0E;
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
  width: 26px;
  height: 26px;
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
