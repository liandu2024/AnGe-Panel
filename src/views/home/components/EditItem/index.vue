<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { FormInst, FormRules } from 'naive-ui'
import { NButton, NForm, NFormItem, NInput, NInputGroup, NSelect, useMessage } from 'naive-ui'
import IconEditor from './IconEditor.vue'
import { RoundCardModal, SvgIcon } from '@/components/common'
import { edit, getSiteFavicon } from '@/api/panel/itemIcon'
import { getList as getGroupList } from '@/api/panel/itemIconGroup'
import { capitalizeFirst, extractDomainParts, isSafeNavigationUrl, normalizeNavigationUrl } from '@/utils/cmn'
import { t } from '@/locales'

type EditModalTab = 'link' | 'icon' | 'note'

interface Props {
  visible: boolean
  itemInfo: Panel.Info | null
  itemGroupId?: number
  groupType?: 'website' | 'webpage'
}

const props = defineProps<Props>()
const emit = defineEmits<{
  (e: 'update:visible', visible: boolean): void
  (e: 'done', item: Panel.Info): void
}>()

const MAX_EXTRA_LINKS = 20
const MAX_NOTE_LENGTH = 4000

const ms = useMessage()
const submitLoading = ref(false)
const getTitleLoading = ref(false)
const activeTab = ref<EditModalTab>('link')
const itemIconGroupOptions = ref<{ label: string; value: number }[]>([])

function createDefaultModel(): Panel.Info {
  return {
    icon: {
      itemType: 2,
      src: '',
      text: '',
      backgroundColor: '#00000000',
      scale: 0,
    },
    title: '',
    url: '',
    lanUrl: '',
    extraLinks: [],
    description: '',
    note: '',
    openMethod: 2,
  }
}

function normalizeInitialExtraLinks(item?: Panel.Info | null): Panel.ItemExtraLink[] {
  if (!item)
    return []
  if (Array.isArray(item.extraLinks)) {
    return item.extraLinks
      .filter(lk => Boolean(lk && (lk.url || lk.title)))
      .map(lk => ({
        title: (lk.title || '').trim(),
        url: (lk.url || '').trim(),
      }))
  }
  const legacyLan = (item.lanUrl || '').trim()
  if (legacyLan)
    return [{ title: t('panelHome.lanLink'), url: legacyLan }]
  return []
}

const model = ref<Panel.Info>(createDefaultModel())
const formRef = ref<FormInst | null>(null)

const rules: FormRules = {
  title: {
    required: true,
    trigger: 'blur',
    message: t('form.required'),
  },
  url: [
    {
      required: true,
      trigger: 'blur',
      type: 'string',
      message: t('form.required'),
    },
    {
      trigger: ['blur', 'change'],
      validator: (_rule, value: string) => {
        if (!value || isSafeNavigationUrl(normalizeNavigationUrl(value)))
          return true
        return new Error(t('iconItem.invalidUrlRule'))
      },
    },
  ],
}

const openMethodOptions = computed(() => [
  { label: t('iconItem.currentPageOpen'), value: 1 },
  { label: t('iconItem.newWindowOpen'), value: 2 },
  { label: t('iconItem.currentPageLayerOpen'), value: 3 },
])

const show = computed({
  get: () => props.visible,
  set: (visible: boolean) => {
    emit('update:visible', visible)
  },
})

const currentGroupType = computed(() => props.groupType || 'website')
const titleMaxLength = computed(() => (currentGroupType.value === 'webpage' ? 100 : 30))
const modalTitle = computed(() => (props.itemInfo?.id ? t('iconItem.edit') : t('iconItem.add')))
const currentGroupTypeText = computed(() => (currentGroupType.value === 'webpage' ? t('common.webpageFav') : t('common.websiteNav')))
const domainParts = computed(() => extractDomainParts(model.value.url))
const capitalizedDomainPrefix = computed(() => capitalizeFirst(domainParts.value.prefix))
const capitalizedDomainName = computed(() => capitalizeFirst(domainParts.value.domain))
const hasNoteContent = computed(() => (model.value.note || '').trim().length > 0)

const modalTabs = computed(() => {
  const list: Array<{ key: EditModalTab; label: string; icon: string; dot?: boolean }> = [
    { key: 'link', label: t('iconItem.tabLink'), icon: 'lucide:link-2' },
  ]
  if (currentGroupType.value === 'website')
    list.push({ key: 'icon', label: t('iconItem.tabIcon'), icon: 'lucide:image' })
  list.push({ key: 'note', label: t('iconItem.tabNote'), icon: 'lucide:file-text', dot: hasNoteContent.value })
  return list
})

function fillTitleWithDomainPrefix() {
  const prefix = capitalizedDomainPrefix.value
  if (!prefix)
    return
  const normalized = normalizeNavigationUrl(model.value.url)
  if (normalized && normalized !== model.value.url)
    model.value.url = normalized
  model.value.title = prefix.slice(0, titleMaxLength.value)
}

function fillTitleWithDomainName() {
  const domain = capitalizedDomainName.value
  if (!domain)
    return
  const normalized = normalizeNavigationUrl(model.value.url)
  if (normalized && normalized !== model.value.url)
    model.value.url = normalized
  model.value.title = domain.slice(0, titleMaxLength.value)
}

function handleAddExtraLink() {
  if (!Array.isArray(model.value.extraLinks))
    model.value.extraLinks = []
  if (model.value.extraLinks.length >= MAX_EXTRA_LINKS) {
    ms.warning(t('iconItem.maxExtraLinksWarn', { max: MAX_EXTRA_LINKS }))
    return
  }
  model.value.extraLinks.push({ title: '', url: '' })
}

function handleRemoveExtraLink(index: number) {
  if (!Array.isArray(model.value.extraLinks))
    return
  model.value.extraLinks.splice(index, 1)
}

function handleExtraLinkUrlBlur(index: number) {
  const link = model.value.extraLinks?.[index]
  if (!link || !link.url)
    return
  link.url = normalizeNavigationUrl(link.url)
}

function handleClearNote() {
  model.value.note = ''
}

function validateAndCleanExtraLinks(): Panel.ItemExtraLink[] | null {
  const raw = Array.isArray(model.value.extraLinks) ? model.value.extraLinks : []
  const cleaned: Panel.ItemExtraLink[] = []
  for (let i = 0; i < raw.length; i++) {
    const title = (raw[i]?.title || '').trim()
    const rawUrl = (raw[i]?.url || '').trim()
    if (!title && !rawUrl)
      continue
    if (!rawUrl) {
      activeTab.value = 'link'
      ms.warning(t('iconItem.extraLinkUrlRequired', { index: i + 1 }))
      return null
    }
    const url = normalizeNavigationUrl(rawUrl)
    if (!isSafeNavigationUrl(url)) {
      activeTab.value = 'link'
      ms.warning(t('iconItem.extraLinkUrlInvalid', { index: i + 1 }))
      return null
    }
    raw[i].url = url
    cleaned.push({ title, url })
  }
  return cleaned
}

async function editApi() {
  const normalizedMainUrl = normalizeNavigationUrl(model.value.url)
  model.value.url = normalizedMainUrl
  if (!isSafeNavigationUrl(normalizedMainUrl)) {
    activeTab.value = 'link'
    ms.warning(t('iconItem.invalidNavUrl'))
    return
  }

  const cleanedExtraLinks = validateAndCleanExtraLinks()
  if (cleanedExtraLinks === null)
    return

  submitLoading.value = true
  try {
    let sanitizedIcon: Panel.ItemIcon | null = null
    if (model.value.icon) {
      sanitizedIcon = { ...model.value.icon }
      if (sanitizedIcon.itemType === 2)
        sanitizedIcon.text = ''
      else if (sanitizedIcon.itemType === 1)
        sanitizedIcon.src = ''
    }
    const payload: Panel.Info = {
      ...model.value,
      url: normalizedMainUrl,
      lanUrl: cleanedExtraLinks[0]?.url || '',
      extraLinks: cleanedExtraLinks,
      note: (model.value.note || '').slice(0, MAX_NOTE_LENGTH),
      icon: sanitizedIcon,
    }
    const { code, data, msg } = await edit<Panel.ItemInfo>(payload)
    if (code === 0) {
      show.value = false
      model.value = createDefaultModel()
      emit('done', data)
    }
    else {
      ms.error(`${t('common.saveFail')}: ${msg}`)
    }
  }
  catch {
    ms.error(t('common.saveFail'))
  }
  finally {
    submitLoading.value = false
  }
}

function handleValidateButtonClick(e: MouseEvent) {
  e.preventDefault()
  formRef.value?.validate((errors) => {
    if (!errors)
      editApi()

    else
      activeTab.value = 'link'
  })
}

async function getTitleByUrl(url: string, silent = false) {
  const target = normalizeNavigationUrl(url)
  if (!target)
    return
  if (model.value.url !== target)
    model.value.url = target
  if (!isSafeNavigationUrl(target))
    return
  getTitleLoading.value = true
  try {
    const { code, data } = await getSiteFavicon<{ iconUrl?: string; pageTitle?: string }>(target)
    if (!show.value)
      return
    if (code === 0 && data.pageTitle) {
      model.value.title = data.pageTitle
    }
    else if (!silent) {
      ms.warning(t('iconItem.getTitleFallback'))
      model.value.title = target
    }
  }
  catch {
    if (show.value && !silent) {
      ms.warning(t('iconItem.getTitleFailFallback'))
      model.value.title = target
    }
  }
  finally {
    getTitleLoading.value = false
  }
}

function handleUrlBlur() {
  if (!show.value || !model.value.url)
    return
  const normalized = normalizeNavigationUrl(model.value.url)
  if (normalized && normalized !== model.value.url)
    model.value.url = normalized
  if (model.value.title)
    return
  getTitleByUrl(model.value.url, true)
}

function getGroupListOptions() {
  getGroupList<Common.ListResponse<Panel.ItemIconGroup[]>>(currentGroupType.value).then(({ data, code, msg }) => {
    if (code === 0) {
      itemIconGroupOptions.value = (data.list || []).map(el => ({
        value: el.id as number,
        label: el.title as string,
      }))
      if (!model.value.itemIconGroupId && itemIconGroupOptions.value.length > 0)
        model.value.itemIconGroupId = itemIconGroupOptions.value[0].value
    }
    else {
      ms.error(`${t('iconItem.getGroupFail')}: ${msg}`)
    }
  })
}

watch(() => props.visible, (newValue) => {
  if (newValue) {
    activeTab.value = 'link'
    if (props.itemInfo) {
      model.value = {
        ...createDefaultModel(),
        ...props.itemInfo,
        note: props.itemInfo.note || '',
        icon: props.itemInfo.icon ? { ...props.itemInfo.icon } : createDefaultModel().icon,
        extraLinks: normalizeInitialExtraLinks(props.itemInfo),
      }
    }
    else {
      model.value = createDefaultModel()
    }
    if (props.itemGroupId)
      model.value.itemIconGroupId = props.itemGroupId
    getGroupListOptions()
  }
}, { immediate: true })
</script>

<template>
  <RoundCardModal
    v-model:show="show"
    size="small"
    style="width: min(660px, 94vw);"
    :title="modalTitle"
  >
    <template #header-extra>
      <div class="sp-header-crumb" :title="`${currentGroupTypeText} → ${$t('iconItem.iconGroup')}`">
        <span class="sp-header-cat">{{ currentGroupTypeText }}</span>
        <SvgIcon icon="lucide:chevron-right" class="sp-header-arrow" />
        <NSelect
          v-model:value="model.itemIconGroupId"
          :options="itemIconGroupOptions"
          size="tiny"
          :consistent-menu-width="false"
          class="sp-header-group-select"
        />
      </div>
    </template>

    <!-- 顶部分页签：链接 / 图标 / 备注 -->
    <div class="sp-modal-tabs" role="tablist">
      <button
        v-for="tab in modalTabs"
        :key="tab.key"
        type="button"
        role="tab"
        :aria-selected="activeTab === tab.key"
        class="sp-modal-tab"
        :class="{ 'is-active': activeTab === tab.key }"
        @click="activeTab = tab.key"
      >
        <SvgIcon :icon="tab.icon" class="sp-modal-tab-icon" />
        <span>{{ tab.label }}</span>
        <span v-if="tab.dot" class="sp-modal-tab-dot" aria-hidden="true" />
      </button>
    </div>

    <div class="sp-edit-body">
      <NForm ref="formRef" :model="model" :rules="rules" label-placement="top" size="small">
        <!-- 页签 1：链接（地址、标题、打开方式、描述信息、更多链接） -->
        <div v-show="activeTab === 'link'" class="sp-tab-pane">
          <NFormItem path="url" :label="$t('iconItem.url')">
            <NInput
              v-model:value="model.url"
              type="text"
              clearable
              :maxlength="1000"
              placeholder="https://example.com"
              @blur="handleUrlBlur"
            />
          </NFormItem>

          <NFormItem path="title" :label="$t('common.title')">
            <NInputGroup class="sp-title-input-group">
              <NInput v-model:value="model.title" type="text" show-count clearable :maxlength="titleMaxLength" class="sp-title-input" />
              <NButton
                :disabled="!capitalizedDomainPrefix"
                :title="capitalizedDomainPrefix ? $t('iconItem.getDomainPrefixTip', { value: capitalizedDomainPrefix }) : $t('iconItem.getDomainPrefixEmptyTip')"
                @mousedown.prevent
                @click="fillTitleWithDomainPrefix"
              >
                {{ $t('iconItem.getDomainPrefix') }}
              </NButton>
              <NButton
                :disabled="!capitalizedDomainName"
                :title="capitalizedDomainName ? $t('iconItem.getDomainNameTip', { value: capitalizedDomainName }) : $t('iconItem.getDomainNameEmptyTip')"
                @mousedown.prevent
                @click="fillTitleWithDomainName"
              >
                {{ $t('iconItem.getDomainName') }}
              </NButton>
              <NButton
                :disabled="!model.url"
                :loading="getTitleLoading"
                @mousedown.prevent
                @click="getTitleByUrl(model.url, false)"
              >
                {{ $t('iconItem.getTitle') }}
              </NButton>
            </NInputGroup>
          </NFormItem>

          <div class="sp-edit-row-2">
            <NFormItem path="openMethod" :label="$t('iconItem.openMethod')">
              <NSelect v-model:value="model.openMethod" :options="openMethodOptions" />
            </NFormItem>

            <NFormItem path="description" :label="$t('common.description')">
              <NInput v-model:value="model.description" type="text" show-count clearable :maxlength="100" />
            </NFormItem>
          </div>

          <!-- 更多链接：支持任意多条附带简短说明的链接 -->
          <div class="sp-extra-links-block">
            <div class="sp-extra-links-head">
              <div class="flex items-center gap-2 min-w-0 flex-wrap">
                <span class="sp-extra-links-title">{{ $t('iconItem.extraLinksTitle') }}</span>
                <span class="sp-extra-links-hint">{{ $t('iconItem.extraLinksHint') }}</span>
              </div>
              <NButton size="tiny" secondary @click="handleAddExtraLink">
                <template #icon>
                  <SvgIcon icon="lucide:plus" />
                </template>
                {{ $t('iconItem.addLink') }}
              </NButton>
            </div>

            <div v-if="model.extraLinks && model.extraLinks.length > 0" class="sp-extra-links-list">
              <div
                v-for="(link, idx) in model.extraLinks"
                :key="idx"
                class="sp-extra-link-row"
              >
                <NInput
                  v-model:value="link.title"
                  size="small"
                  :maxlength="30"
                  :placeholder="$t('iconItem.extraLinkLabelPlaceholder')"
                  class="sp-extra-link-label"
                />
                <NInput
                  v-model:value="link.url"
                  size="small"
                  clearable
                  :maxlength="1000"
                  placeholder="https://..."
                  class="flex-1 min-w-0"
                  @blur="handleExtraLinkUrlBlur(idx)"
                />
                <button
                  type="button"
                  class="sp-extra-link-del"
                  :title="$t('iconItem.removeLink')"
                  @click="handleRemoveExtraLink(idx)"
                >
                  <SvgIcon icon="material-symbols:delete" class="text-[14px]" />
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- 页签 2：图标管理（仅网站导航显示） -->
        <div v-if="currentGroupType === 'website'" v-show="activeTab === 'icon'" class="sp-tab-pane sp-icon-pane">
          <IconEditor v-model:item-icon="model.icon" :item-title="model.title" :item-url="model.url" />
        </div>

        <!-- 页签 3：多行备注 -->
        <div v-show="activeTab === 'note'" class="sp-tab-pane sp-note-pane">
          <div class="sp-note-head">
            <div class="flex flex-col gap-0.5 min-w-0">
              <span class="sp-note-title">{{ $t('iconItem.noteLabel') }}</span>
              <span class="sp-note-hint">{{ $t('iconItem.noteHint') }}</span>
            </div>
            <NButton
              v-if="hasNoteContent"
              size="tiny"
              quaternary
              @click="handleClearNote"
            >
              {{ $t('iconItem.clearNote') }}
            </NButton>
          </div>
          <NInput
            v-model:value="model.note"
            type="textarea"
            :maxlength="MAX_NOTE_LENGTH"
            show-count
            :autosize="{ minRows: 10, maxRows: 16 }"
            :placeholder="$t('iconItem.notePlaceholder')"
            class="sp-note-textarea"
          />
        </div>
      </NForm>
    </div>

    <template #footer>
      <div class="flex items-center justify-end gap-2">
        <NButton size="small" @mousedown.prevent @click="show = false">
          {{ $t('common.cancel') }}
        </NButton>
        <NButton size="small" type="primary" :loading="submitLoading" @click="handleValidateButtonClick">
          {{ $t('common.save') }}
        </NButton>
      </div>
    </template>
  </RoundCardModal>
</template>

<style scoped>
/* 右上角：分类 → 分组 紧凑内联面包屑（紧邻关闭 ×） */
.sp-header-crumb {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 4px 2px 10px;
  margin-right: 4px;
  border: 1px solid var(--sp-border);
  border-radius: var(--sp-ui-radius-sm);
  background-color: var(--sp-canvas);
  max-width: 260px;
}

.sp-header-cat {
  font-size: 12px;
  font-weight: 500;
  color: var(--sp-ink-secondary);
  white-space: nowrap;
  flex-shrink: 0;
}

.sp-header-arrow {
  font-size: 13px;
  color: var(--sp-ink-muted);
  flex-shrink: 0;
}

.sp-header-group-select {
  min-width: 96px;
  max-width: 156px;
}

.sp-header-group-select :deep(.n-base-selection) {
  --n-border: none !important;
  --n-border-hover: none !important;
  --n-border-active: none !important;
  --n-border-focus: none !important;
  --n-box-shadow-active: none !important;
  --n-box-shadow-focus: none !important;
  --n-color: transparent !important;
  --n-color-active: transparent !important;
  --n-height: 24px !important;
  background-color: transparent !important;
  border-radius: var(--sp-ui-radius-xs) !important;
}

.sp-header-group-select :deep(.n-base-selection:hover) {
  background-color: var(--sp-subtle) !important;
}

.sp-header-group-select :deep(.n-base-selection-label) {
  background-color: transparent !important;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--sp-ink);
}

.sp-header-group-select :deep(.n-base-selection-input) {
  padding-left: 6px !important;
  padding-right: 22px !important;
}

/* 顶部三页签分段控制器 */
.sp-modal-tabs {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 3px;
  margin-bottom: 14px;
  background-color: var(--sp-subtle);
  border: 1px solid var(--sp-border);
  border-radius: var(--sp-ui-radius-sm);
}

.sp-modal-tab {
  position: relative;
  flex: 1 1 0;
  height: 32px;
  padding: 0 12px;
  border: 1px solid transparent;
  border-radius: var(--sp-ui-radius-xs);
  background: transparent;
  color: var(--sp-ink-secondary);
  font-size: 13px;
  font-weight: 500;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  cursor: pointer;
  transition:
    color var(--sp-dur-fast) var(--sp-ease),
    background-color var(--sp-dur-fast) var(--sp-ease),
    border-color var(--sp-dur-fast) var(--sp-ease),
    box-shadow var(--sp-dur-fast) var(--sp-ease);
}

.sp-modal-tab:hover:not(.is-active) {
  color: var(--sp-ink);
}

.sp-modal-tab:focus-visible {
  outline: 2px solid var(--sp-accent);
  outline-offset: -2px;
}

.sp-modal-tab.is-active {
  background-color: var(--sp-surface);
  border-color: var(--sp-border);
  color: var(--sp-ink);
  font-weight: 600;
  box-shadow: var(--sp-shadow-sm);
}

.sp-modal-tab-icon {
  font-size: 14px;
  opacity: 0.78;
}

.sp-modal-tab.is-active .sp-modal-tab-icon {
  color: var(--sp-accent);
  opacity: 1;
}

.sp-modal-tab-dot {
  width: 6px;
  height: 6px;
  border-radius: 999px;
  background-color: var(--sp-accent);
  flex-shrink: 0;
}

.sp-edit-body {
  min-height: 356px;
  max-height: min(68dvh, 600px);
  overflow-y: auto;
  padding-right: 4px;
}

.sp-tab-pane {
  display: flex;
  flex-direction: column;
}

.sp-icon-pane {
  padding-top: 2px;
}

.sp-edit-row-2 {
  display: grid;
  grid-template-columns: 1fr 1.35fr;
  gap: 12px;
}

.sp-extra-links-block {
  padding: 10px 12px;
  border: 1px solid var(--sp-border);
  border-radius: var(--sp-ui-radius);
  background-color: var(--sp-canvas);
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.sp-extra-links-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}

.sp-extra-links-title {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--sp-ink);
  white-space: nowrap;
}

.sp-extra-links-hint {
  font-size: 11.5px;
  color: var(--sp-ink-muted);
}

.sp-extra-links-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.sp-extra-link-row {
  display: flex;
  align-items: center;
  gap: 6px;
}

.sp-extra-link-label {
  width: 136px;
  flex-shrink: 0;
}

.sp-extra-link-del {
  width: 28px;
  height: 28px;
  flex-shrink: 0;
  border: 1px solid var(--sp-border);
  border-radius: var(--sp-ui-radius-xs);
  background-color: var(--sp-surface);
  color: var(--sp-ink-muted);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition:
    color var(--sp-dur-fast) var(--sp-ease),
    border-color var(--sp-dur-fast) var(--sp-ease),
    background-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-extra-link-del:hover {
  color: var(--sp-crimson);
  border-color: var(--sp-crimson);
  background-color: rgba(185, 28, 28, 0.08);
}

/* 备注页签 */
.sp-note-pane {
  gap: 10px;
}

.sp-note-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.sp-note-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--sp-ink);
}

.sp-note-hint {
  font-size: 12px;
  color: var(--sp-ink-muted);
  line-height: 1.45;
}

.sp-note-textarea :deep(textarea) {
  line-height: 1.65;
  font-size: 13px;
}

@media (max-width: 540px) {
  .sp-header-crumb {
    padding: 2px 2px 2px 8px;
    gap: 3px;
    max-width: 195px;
  }

  .sp-header-cat {
    font-size: 11.5px;
  }

  .sp-header-group-select {
    min-width: 72px;
    max-width: 112px;
  }

  .sp-edit-row-2 {
    grid-template-columns: 1fr;
  }

  .sp-title-input-group {
    flex-wrap: wrap;
    row-gap: 6px;
  }

  .sp-title-input-group :deep(.sp-title-input) {
    flex: 1 0 100%;
    width: 100%;
  }

  .sp-title-input-group :deep(.n-button) {
    flex: 1 1 auto;
  }

  .sp-extra-link-row {
    flex-wrap: wrap;
  }

  .sp-extra-link-label {
    width: 100%;
  }
}
</style>
