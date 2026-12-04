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

const ms = useMessage()
const submitLoading = ref(false)
const getTitleLoading = ref(false)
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

function validateAndCleanExtraLinks(): Panel.ItemExtraLink[] | null {
  const raw = Array.isArray(model.value.extraLinks) ? model.value.extraLinks : []
  const cleaned: Panel.ItemExtraLink[] = []
  for (let i = 0; i < raw.length; i++) {
    const title = (raw[i]?.title || '').trim()
    const rawUrl = (raw[i]?.url || '').trim()
    if (!title && !rawUrl)
      continue
    if (!rawUrl) {
      ms.warning(t('iconItem.extraLinkUrlRequired', { index: i + 1 }))
      return null
    }
    const url = normalizeNavigationUrl(rawUrl)
    if (!isSafeNavigationUrl(url)) {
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
    if (props.itemInfo) {
      model.value = {
        ...createDefaultModel(),
        ...props.itemInfo,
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
    style="width: min(640px, 94vw);"
    :title="modalTitle"
  >
    <div class="sp-edit-body">
      <NForm ref="formRef" :model="model" :rules="rules" label-placement="top" size="small">
        <div class="sp-edit-row-2 mb-3">
          <div class="sp-meta-field">
            <span class="sp-meta-label">{{ $t('common.category') }}</span>
            <span class="sp-meta-pill">{{ currentGroupTypeText }}</span>
          </div>
          <div class="sp-meta-field">
            <span class="sp-meta-label">{{ $t('iconItem.iconGroup') }}</span>
            <NSelect v-model:value="model.itemIconGroupId" :options="itemIconGroupOptions" class="flex-1" size="small" />
          </div>
        </div>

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

        <NFormItem v-if="currentGroupType === 'website'" path="icon" :label="$t('common.icon')">
          <IconEditor v-model:item-icon="model.icon" :item-title="model.title" :item-url="model.url" />
        </NFormItem>

        <!-- 更多链接：支持任意多条附带简短说明的链接 -->
        <div class="sp-extra-links-block">
          <div class="sp-extra-links-head">
            <div class="flex items-center gap-2 min-w-0">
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

        <div class="sp-edit-row-2 mt-3">
          <NFormItem path="openMethod" :label="$t('iconItem.openMethod')">
            <NSelect v-model:value="model.openMethod" :options="openMethodOptions" />
          </NFormItem>

          <NFormItem path="description" :label="$t('common.description')">
            <NInput v-model:value="model.description" type="text" show-count clearable :maxlength="100" />
          </NFormItem>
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
.sp-edit-body {
  max-height: min(74dvh, 660px);
  overflow-y: auto;
  padding-right: 4px;
}

.sp-edit-row-2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

@media (max-width: 540px) {
  .sp-edit-row-2 {
    grid-template-columns: 1fr;
  }
}

.sp-meta-field {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 10px;
  border: 1px solid var(--sp-border);
  border-radius: var(--sp-ui-radius-sm);
  background-color: var(--sp-canvas);
}

.sp-meta-label {
  font-size: 12px;
  color: var(--sp-ink-secondary);
  white-space: nowrap;
}

.sp-meta-pill {
  font-size: 12.5px;
  font-weight: 500;
  color: var(--sp-ink);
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
  transition: color var(--sp-dur-fast) var(--sp-ease), border-color var(--sp-dur-fast) var(--sp-ease), background-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-extra-link-del:hover {
  color: var(--sp-crimson);
  border-color: var(--sp-crimson);
  background-color: rgba(185, 28, 28, 0.08);
}

@media (max-width: 540px) {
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
