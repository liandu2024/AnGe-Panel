<script setup lang="ts">
import { computed, nextTick, reactive, ref, watch } from 'vue'
import type { FormInst, FormRules, InputInst } from 'naive-ui'
import { NButton, NForm, NFormItem, NInput, NInputGroup, NSelect, useMessage } from 'naive-ui'
import { VueDraggable } from 'vue-draggable-plus'
import IconEditor from './IconEditor.vue'
import { RoundCardModal, SvgIcon } from '@/components/common'
import { edit, getSiteFavicon } from '@/api/panel/itemIcon'
import { getList as getGroupList } from '@/api/panel/itemIconGroup'
import { capitalizeFirst, extractDomainParts, extractPrimaryDomainLabel, isSafeNavigationUrl, normalizeNavigationUrl } from '@/utils/cmn'
import { isApiErrorNotified } from '@/utils/request/apiMessage'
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

interface ExtraLinkDraft extends Panel.ItemExtraLink {
  _uid?: number
}

let extraLinkUidSeq = 0
let titleFetchSeq = 0
let groupFetchSeq = 0

function nextExtraLinkUid(): number {
  extraLinkUidSeq += 1
  return extraLinkUidSeq
}

const ms = useMessage()
const submitLoading = ref(false)
const getTitleLoading = ref(false)
const activeTab = ref<EditModalTab>('link')
const editorSessionKey = ref(0)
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
    urlTitle: t('panelHome.defaultLink'),
    lanUrl: '',
    extraLinks: [],
    description: '',
    note: '',
    openMethod: 2,
  }
}

function normalizeInitialExtraLinks(item?: Panel.Info | null): ExtraLinkDraft[] {
  if (!item)
    return []
  if (Array.isArray(item.extraLinks)) {
    return item.extraLinks
      .filter(lk => Boolean(lk && (lk.url || lk.title)))
      .map(lk => ({
        _uid: nextExtraLinkUid(),
        title: (lk.title || '').trim(),
        url: (lk.url || '').trim(),
      }))
  }
  const legacyLan = (item.lanUrl || '').trim()
  if (legacyLan)
    return [{ _uid: nextExtraLinkUid(), title: t('panelHome.lanLink'), url: legacyLan }]
  return []
}

const model = ref<Panel.Info>(createDefaultModel())
const formRef = ref<FormInst | null>(null)
const urlInputRef = ref<InputInst | null>(null)
const titleInputRef = ref<InputInst | null>(null)
const urlServerError = ref('')
const extraLinkErrors = reactive<Record<number, string>>({})
const extraLinkUrlRefs = new Map<number, InputInst>()

function setExtraLinkUrlRef(uid: number | undefined, el: unknown) {
  if (typeof uid !== 'number')
    return
  if (el)
    extraLinkUrlRefs.set(uid, el as InputInst)
  else
    extraLinkUrlRefs.delete(uid)
}

function clearExtraLinkErrors() {
  Object.keys(extraLinkErrors).forEach((k) => {
    delete extraLinkErrors[Number(k)]
  })
}

function getExtraLinkError(link: ExtraLinkDraft): string {
  if (typeof link._uid !== 'number')
    return ''
  return extraLinkErrors[link._uid] || ''
}

function clearExtraLinkError(link: ExtraLinkDraft) {
  if (typeof link._uid === 'number' && extraLinkErrors[link._uid])
    delete extraLinkErrors[link._uid]
}

function focusInputWithScroll(inputInst: InputInst | null | undefined) {
  if (!inputInst)
    return
  const rawEl = (inputInst as unknown as { $el?: HTMLElement }).$el
  rawEl?.scrollIntoView?.({ block: 'center', behavior: 'smooth' })
  inputInst.focus()
}

const rules = computed<FormRules>(() => ({
  title: {
    required: true,
    trigger: 'blur',
    validator: (_rule, value: string) => {
      if (!(value || '').trim())
        return new Error(t('iconItem.titleRequired'))
      return true
    },
  },
  url: [
    {
      required: true,
      trigger: 'blur',
      type: 'string',
      validator: (_rule, value: string) => {
        if (!(value || '').trim())
          return new Error(t('iconItem.urlRequired'))
        return true
      },
    },
    {
      trigger: ['blur', 'change'],
      validator: (_rule, value: string) => {
        const trimmed = (value || '').trim()
        if (!trimmed || isSafeNavigationUrl(normalizeNavigationUrl(trimmed)))
          return true
        return new Error(t('iconItem.invalidUrlRule'))
      },
    },
  ],
}))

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
const formattedRootUrl = computed(() => {
  const normalized = normalizeNavigationUrl(model.value.url)
  if (!normalized || !/^https?:\/\//i.test(normalized))
    return ''
  try {
    const parsed = new URL(normalized)
    if ((parsed.protocol !== 'http:' && parsed.protocol !== 'https:') || !parsed.host)
      return ''
    return parsed.origin
  }
  catch {
    return ''
  }
})
const formattedMainLinkName = computed(() => extractPrimaryDomainLabel(model.value.url))
const hasNoteContent = computed(() => (model.value.note || '').trim().length > 0)
const draggableExtraLinks = computed<ExtraLinkDraft[]>({
  get: () => (Array.isArray(model.value.extraLinks) ? (model.value.extraLinks as ExtraLinkDraft[]) : []),
  set: (list) => {
    model.value.extraLinks = list
  },
})
const canSortExtraLinks = computed(() => draggableExtraLinks.value.length > 1)

const modalTabs = computed(() => {
  const list: Array<{ key: EditModalTab; label: string; icon: string; dot?: boolean }> = [
    { key: 'link', label: t('iconItem.tabLink'), icon: 'lucide:link-2' },
  ]
  if (currentGroupType.value === 'website')
    list.push({ key: 'icon', label: t('iconItem.tabIcon'), icon: 'lucide:image' })
  list.push({ key: 'note', label: t('iconItem.tabNote'), icon: 'lucide:file-text', dot: hasNoteContent.value })
  return list
})

function handleModalTabKeyDown(e: KeyboardEvent) {
  const tabs = modalTabs.value
  if (tabs.length <= 1)
    return
  const curIdx = tabs.findIndex(item => item.key === activeTab.value)
  if (curIdx < 0)
    return
  let nextIdx = -1
  if (e.key === 'ArrowRight')
    nextIdx = (curIdx + 1) % tabs.length
  else if (e.key === 'ArrowLeft')
    nextIdx = (curIdx - 1 + tabs.length) % tabs.length
  else if (e.key === 'Home')
    nextIdx = 0
  else if (e.key === 'End')
    nextIdx = tabs.length - 1
  if (nextIdx < 0)
    return
  e.preventDefault()
  activeTab.value = tabs[nextIdx].key
  const listEl = (e.currentTarget as HTMLElement | null)?.closest('[role="tablist"]')
  nextTick(() => {
    const btns = listEl?.querySelectorAll<HTMLButtonElement>('[role="tab"]')
    btns?.[nextIdx]?.focus()
  })
}

function formatUrlToRoot() {
  const rootUrl = formattedRootUrl.value
  if (!rootUrl)
    return
  model.value.url = rootUrl
  urlServerError.value = ''
}

function formatMainLinkLabel() {
  const label = formattedMainLinkName.value
  if (!label)
    return
  model.value.urlTitle = label.slice(0, 30)
}

function getFormattedLinkName(rawUrl?: string): string {
  return extractPrimaryDomainLabel(rawUrl)
}

function formatExtraLinkLabel(link: ExtraLinkDraft) {
  const label = extractPrimaryDomainLabel(link.url)
  if (!label)
    return
  link.title = label.slice(0, 30)
  clearExtraLinkError(link)
}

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
  const list = model.value.extraLinks as ExtraLinkDraft[]
  list.push({ _uid: nextExtraLinkUid(), title: '', url: '' })
}

function handleRemoveExtraLink(index: number) {
  if (!Array.isArray(model.value.extraLinks))
    return
  const removed = (model.value.extraLinks as ExtraLinkDraft[])[index]
  if (removed && typeof removed._uid === 'number') {
    delete extraLinkErrors[removed._uid]
    extraLinkUrlRefs.delete(removed._uid)
  }
  model.value.extraLinks.splice(index, 1)
}

function handleMoveExtraLink(index: number, delta: -1 | 1, e?: KeyboardEvent) {
  const list = draggableExtraLinks.value
  const targetIndex = index + delta
  if (targetIndex < 0 || targetIndex >= list.length)
    return
  const nextList = [...list]
  const [moved] = nextList.splice(index, 1)
  nextList.splice(targetIndex, 0, moved)
  draggableExtraLinks.value = nextList
  const listEl = (e?.currentTarget as HTMLElement | null)?.closest('.sp-extra-links-list')
  nextTick(() => {
    const handles = listEl?.querySelectorAll<HTMLElement>('.sp-extra-link-drag')
    handles?.[targetIndex]?.focus()
  })
}

function handleExtraLinkUrlBlur(index: number) {
  const link = (model.value.extraLinks as ExtraLinkDraft[] | undefined)?.[index]
  if (!link)
    return
  const trimmed = (link.url || '').trim()
  if (!trimmed) {
    if ((link.title || '').trim() && typeof link._uid === 'number')
      extraLinkErrors[link._uid] = t('iconItem.extraLinkUrlRequired', { index: index + 1 })
    return
  }
  const normalized = normalizeNavigationUrl(trimmed)
  link.url = normalized
  if (typeof link._uid === 'number') {
    if (!isSafeNavigationUrl(normalized))
      extraLinkErrors[link._uid] = t('iconItem.extraLinkUrlInvalid', { index: index + 1 })
    else
      delete extraLinkErrors[link._uid]
  }
}

function handleClearNote() {
  model.value.note = ''
}

function validateAndCleanExtraLinks(silentToast = false): Panel.ItemExtraLink[] | null {
  clearExtraLinkErrors()
  const raw = Array.isArray(model.value.extraLinks) ? (model.value.extraLinks as ExtraLinkDraft[]) : []
  const cleaned: Panel.ItemExtraLink[] = []
  let firstInvalidUid: number | null = null
  let firstErrMsg = ''

  for (let i = 0; i < raw.length; i++) {
    const item = raw[i]
    const uid = typeof item._uid === 'number' ? item._uid : nextExtraLinkUid()
    item._uid = uid
    const title = (item?.title || '').trim()
    const rawUrl = (item?.url || '').trim()
    if (!title && !rawUrl)
      continue
    if (!rawUrl) {
      const errMsg = t('iconItem.extraLinkUrlRequired', { index: i + 1 })
      extraLinkErrors[uid] = errMsg
      if (firstInvalidUid === null)
        firstInvalidUid = uid
      if (!firstErrMsg)
        firstErrMsg = errMsg
      continue
    }
    const url = normalizeNavigationUrl(rawUrl)
    if (!isSafeNavigationUrl(url)) {
      const errMsg = t('iconItem.extraLinkUrlInvalid', { index: i + 1 })
      extraLinkErrors[uid] = errMsg
      if (firstInvalidUid === null)
        firstInvalidUid = uid
      if (!firstErrMsg)
        firstErrMsg = errMsg
      continue
    }
    item.url = url
    cleaned.push({ title, url })
  }

  if (firstInvalidUid !== null) {
    activeTab.value = 'link'
    if (!silentToast && firstErrMsg)
      ms.warning(firstErrMsg)
    nextTick(() => {
      if (!silentToast)
        focusInputWithScroll(extraLinkUrlRefs.get(firstInvalidUid!))
    })
    return null
  }
  return cleaned
}

async function editApi() {
  urlServerError.value = ''
  const normalizedMainUrl = normalizeNavigationUrl(model.value.url)
  model.value.url = normalizedMainUrl
  if (!isSafeNavigationUrl(normalizedMainUrl)) {
    activeTab.value = 'link'
    urlServerError.value = t('iconItem.invalidNavUrl')
    ms.warning(urlServerError.value)
    nextTick(() => focusInputWithScroll(urlInputRef.value))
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
    const cleanedUrlTitle = (model.value.urlTitle || '').trim().slice(0, 30)
    const persistedUrlTitle = (!cleanedUrlTitle || cleanedUrlTitle === t('panelHome.defaultLink')) ? '' : cleanedUrlTitle
    const payload: Panel.Info = {
      ...model.value,
      title: (model.value.title || '').trim(),
      url: normalizedMainUrl,
      urlTitle: persistedUrlTitle,
      lanUrl: cleanedExtraLinks[0]?.url || '',
      extraLinks: cleanedExtraLinks,
      note: (model.value.note || '').slice(0, MAX_NOTE_LENGTH),
      icon: sanitizedIcon,
    }
    const res = await edit<Panel.ItemInfo>(payload)
    const { code, data, msg } = res
    if (code === 0) {
      show.value = false
      model.value = createDefaultModel()
      emit('done', data)
    }
    else if (/链接|連結|地址|url|重复|重複|duplicate/i.test(msg || '')) {
      activeTab.value = 'link'
      urlServerError.value = msg || t('common.saveFail')
      if (!isApiErrorNotified(res))
        ms.error(`${t('common.saveFail')}: ${msg}`)
      nextTick(() => focusInputWithScroll(urlInputRef.value))
    }
    else if (!isApiErrorNotified(res)) {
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

function focusFirstMainFormError(errors: Array<Array<{ field?: string; message?: string }>>) {
  const flatErrors = errors.flat()
  const fields = new Set(flatErrors.map(e => e.field))
  const firstMsg = flatErrors.find(e => e.field === 'url')?.message
    || flatErrors.find(e => e.field === 'title')?.message
    || flatErrors[0]?.message
  if (firstMsg)
    ms.warning(firstMsg)
  activeTab.value = 'link'
  nextTick(() => {
    if (fields.has('url'))
      focusInputWithScroll(urlInputRef.value)
    else if (fields.has('title'))
      focusInputWithScroll(titleInputRef.value)
  })
}

function handleValidateButtonClick(e: MouseEvent) {
  e.preventDefault()
  urlServerError.value = ''
  formRef.value?.validate((errors) => {
    if (!errors) {
      editApi()
    }
    else {
      // 同步标出附加链接中的填写错误，避免修完主字段后才二次暴露
      validateAndCleanExtraLinks(true)
      focusFirstMainFormError(errors)
    }
  })
}

async function getTitleByUrl(url: string, silent = false) {
  const target = normalizeNavigationUrl(url)
  if (!target)
    return
  if (model.value.url !== target)
    model.value.url = target
  if (!isSafeNavigationUrl(target)) {
    if (!silent) {
      urlServerError.value = t('iconItem.invalidNavUrl')
      ms.warning(urlServerError.value)
      nextTick(() => focusInputWithScroll(urlInputRef.value))
    }
    return
  }
  const seq = ++titleFetchSeq
  const requestedUrl = target
  getTitleLoading.value = true
  try {
    const { code, data } = await getSiteFavicon<{ iconUrl?: string; pageTitle?: string }>(target)
    if (!show.value || seq !== titleFetchSeq || normalizeNavigationUrl(model.value.url) !== requestedUrl)
      return
    if (code === 0 && data.pageTitle) {
      // 失焦静默抓取时若用户已手动输入标题，绝不覆盖
      if (!silent || !(model.value.title || '').trim())
        model.value.title = data.pageTitle
    }
    else if (!silent) {
      ms.warning(t('iconItem.getTitleFallback'))
      model.value.title = target
    }
  }
  catch {
    if (show.value && seq === titleFetchSeq && !silent) {
      ms.warning(t('iconItem.getTitleFailFallback'))
      model.value.title = target
    }
  }
  finally {
    if (seq === titleFetchSeq)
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
  const seq = ++groupFetchSeq
  getGroupList<Common.ListResponse<Panel.ItemIconGroup[]>>(currentGroupType.value).then(({ data, code, msg }) => {
    if (seq !== groupFetchSeq || !show.value)
      return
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
  }).catch(() => {
    if (seq === groupFetchSeq && show.value)
      ms.error(t('iconItem.getGroupFail'))
  })
}

watch(() => props.visible, (newValue) => {
  if (newValue) {
    titleFetchSeq += 1
    getTitleLoading.value = false
    editorSessionKey.value += 1
    activeTab.value = 'link'
    urlServerError.value = ''
    clearExtraLinkErrors()
    extraLinkUrlRefs.clear()
    if (props.itemInfo) {
      model.value = {
        ...createDefaultModel(),
        ...props.itemInfo,
        urlTitle: (props.itemInfo.urlTitle || '').trim() || t('panelHome.defaultLink'),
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
    nextTick(() => {
      formRef.value?.restoreValidation()
    })
  }
  else {
    titleFetchSeq += 1
    getTitleLoading.value = false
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
    <div class="sp-modal-tabs" role="tablist" :aria-label="modalTitle">
      <button
        v-for="tab in modalTabs"
        :id="`sp-edit-tab-${tab.key}`"
        :key="tab.key"
        type="button"
        role="tab"
        :tabindex="activeTab === tab.key ? 0 : -1"
        :aria-selected="activeTab === tab.key"
        :aria-controls="`sp-edit-panel-${tab.key}`"
        class="sp-modal-tab"
        :class="{ 'is-active': activeTab === tab.key }"
        @click="activeTab = tab.key"
        @keydown="handleModalTabKeyDown"
      >
        <SvgIcon :icon="tab.icon" class="sp-modal-tab-icon" />
        <span>{{ tab.label }}</span>
        <span v-if="tab.dot" class="sp-modal-tab-dot" aria-hidden="true" />
      </button>
    </div>

    <div class="sp-edit-body">
      <NForm ref="formRef" :model="model" :rules="rules" label-placement="top" size="small">
        <!-- 页签 1：链接（地址、标题、打开方式、描述信息、更多链接） -->
        <div
          v-show="activeTab === 'link'"
          id="sp-edit-panel-link"
          role="tabpanel"
          aria-labelledby="sp-edit-tab-link"
          class="sp-tab-pane"
        >
          <NFormItem
            path="url"
            :label="$t('iconItem.url')"
            :validation-status="urlServerError ? 'error' : undefined"
            :feedback="urlServerError || undefined"
          >
            <NInputGroup>
              <NInput
                ref="urlInputRef"
                v-model:value="model.url"
                type="text"
                clearable
                :maxlength="1000"
                :input-props="{ type: 'url', inputmode: 'url', autocorrect: 'off', autocapitalize: 'none', spellcheck: false, enterkeyhint: 'next' }"
                placeholder="https://example.com"
                @update:value="urlServerError = ''"
                @blur="handleUrlBlur"
              />
              <NButton
                :disabled="!formattedRootUrl"
                :title="formattedRootUrl ? $t('iconItem.formatUrlTip', { value: formattedRootUrl }) : $t('iconItem.formatUrlEmptyTip')"
                @mousedown.prevent
                @click="formatUrlToRoot"
              >
                {{ $t('iconItem.formatUrl') }}
              </NButton>
            </NInputGroup>
          </NFormItem>

          <NFormItem path="title" :label="$t('common.title')">
            <NInputGroup class="sp-title-input-group">
              <NInput ref="titleInputRef" v-model:value="model.title" type="text" show-count clearable :maxlength="titleMaxLength" class="sp-title-input" />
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
            <NFormItem path="urlTitle" :label="$t('iconItem.mainLinkLabel')">
              <NInputGroup>
                <NInput
                  v-model:value="model.urlTitle"
                  type="text"
                  clearable
                  :maxlength="30"
                  :placeholder="$t('panelHome.defaultLink')"
                />
                <NButton
                  :disabled="!formattedMainLinkName"
                  :title="formattedMainLinkName ? $t('iconItem.formatLinkNameTip', { value: formattedMainLinkName }) : $t('iconItem.formatUrlEmptyTip')"
                  @mousedown.prevent
                  @click="formatMainLinkLabel"
                >
                  {{ $t('iconItem.formatUrl') }}
                </NButton>
              </NInputGroup>
            </NFormItem>

            <NFormItem path="openMethod" :label="$t('iconItem.openMethod')">
              <NSelect v-model:value="model.openMethod" :options="openMethodOptions" />
            </NFormItem>
          </div>

          <NFormItem path="description" :label="$t('common.description')">
            <NInput v-model:value="model.description" type="text" show-count clearable :maxlength="100" />
          </NFormItem>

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

            <VueDraggable
              v-if="draggableExtraLinks.length > 0"
              v-model="draggableExtraLinks"
              tag="div"
              class="sp-extra-links-list"
              draggable=".sp-extra-link-row"
              handle=".sp-extra-link-drag"
              ghost-class="sp-extra-link-row-ghost"
              chosen-class="sp-extra-link-row-chosen"
              :animation="180"
              :disabled="!canSortExtraLinks"
            >
              <div
                v-for="(link, idx) in draggableExtraLinks"
                :key="link._uid ?? idx"
                class="sp-extra-link-row"
              >
                <span
                  class="sp-extra-link-drag"
                  :class="{ 'is-disabled': !canSortExtraLinks }"
                  role="button"
                  :tabindex="canSortExtraLinks ? 0 : -1"
                  :title="canSortExtraLinks ? $t('iconItem.dragSortLink') : undefined"
                  :aria-label="$t('iconItem.dragSortLink')"
                  :aria-disabled="!canSortExtraLinks"
                  @keydown.up.prevent="handleMoveExtraLink(idx, -1, $event)"
                  @keydown.down.prevent="handleMoveExtraLink(idx, 1, $event)"
                >
                  <SvgIcon icon="lucide:grip-vertical" class="text-[15px]" />
                </span>
                <NInput
                  v-model:value="link.title"
                  size="small"
                  :maxlength="30"
                  :placeholder="$t('iconItem.extraLinkLabelPlaceholder')"
                  class="sp-extra-link-label"
                  @update:value="clearExtraLinkError(link)"
                />
                <NInputGroup class="flex-1 min-w-0">
                  <NInput
                    :ref="(el: unknown) => setExtraLinkUrlRef(link._uid, el)"
                    v-model:value="link.url"
                    size="small"
                    clearable
                    :maxlength="1000"
                    :status="getExtraLinkError(link) ? 'error' : undefined"
                    :input-props="{
                      'type': 'url',
                      'inputmode': 'url',
                      'autocorrect': 'off',
                      'autocapitalize': 'none',
                      'spellcheck': false,
                      'aria-invalid': getExtraLinkError(link) ? 'true' : undefined,
                    }"
                    placeholder="https://..."
                    @update:value="clearExtraLinkError(link)"
                    @blur="handleExtraLinkUrlBlur(idx)"
                  />
                  <NButton
                    size="small"
                    :disabled="!getFormattedLinkName(link.url)"
                    :title="getFormattedLinkName(link.url) ? $t('iconItem.formatLinkNameTip', { value: getFormattedLinkName(link.url) }) : $t('iconItem.formatUrlEmptyTip')"
                    @mousedown.prevent
                    @click="formatExtraLinkLabel(link)"
                  >
                    {{ $t('iconItem.formatUrl') }}
                  </NButton>
                </NInputGroup>
                <button
                  type="button"
                  class="sp-extra-link-del"
                  :title="$t('iconItem.removeLink')"
                  :aria-label="$t('iconItem.removeLink')"
                  @click="handleRemoveExtraLink(idx)"
                >
                  <SvgIcon icon="lucide:trash-2" class="text-[14px]" />
                </button>
              </div>
            </VueDraggable>
          </div>
        </div>

        <!-- 页签 2：图标管理（仅网站导航显示，随弹窗会话重建彻底杜绝跨卡片状态串台） -->
        <div
          v-if="currentGroupType === 'website' && props.visible"
          v-show="activeTab === 'icon'"
          id="sp-edit-panel-icon"
          role="tabpanel"
          aria-labelledby="sp-edit-tab-icon"
          class="sp-tab-pane sp-icon-pane"
        >
          <IconEditor :key="editorSessionKey" v-model:item-icon="model.icon" :item-title="model.title" :item-url="model.url" />
        </div>

        <!-- 页签 3：多行备注 -->
        <div
          v-show="activeTab === 'note'"
          id="sp-edit-panel-note"
          role="tabpanel"
          aria-labelledby="sp-edit-tab-note"
          class="sp-tab-pane sp-note-pane"
        >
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
  padding: 3px 4px 3px 10px;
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
  border-radius: max(0px, calc(var(--sp-ui-radius-sm) - 4px)) !important;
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
  padding: 5px;
  margin-bottom: 14px;
  background-color: var(--sp-subtle);
  border: none;
  box-shadow: inset 0 0 0 1px var(--sp-border);
  border-radius: var(--sp-ui-radius);
}

.sp-modal-tab {
  position: relative;
  flex: 1 1 0;
  height: 32px;
  padding: 0 12px;
  border: 1px solid transparent;
  border-radius: max(0px, calc(var(--sp-ui-radius) - 5px));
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
  margin-right: -6px;
  padding-right: 6px;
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
  grid-template-columns: 1fr 1fr;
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
  border-radius: var(--sp-ui-radius-xs);
  transition: background-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-extra-link-row-chosen {
  background-color: var(--sp-subtle);
}

.sp-extra-link-row-ghost {
  opacity: 0.45;
  background-color: var(--sp-accent-tint);
  outline: 1px dashed var(--sp-accent);
  outline-offset: -1px;
}

.sp-extra-link-drag {
  width: 22px;
  height: 28px;
  flex-shrink: 0;
  border-radius: var(--sp-ui-radius-xs);
  color: var(--sp-ink-muted);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: grab;
  touch-action: none;
  user-select: none;
  transition:
    color var(--sp-dur-fast) var(--sp-ease),
    background-color var(--sp-dur-fast) var(--sp-ease),
    opacity var(--sp-dur-fast) var(--sp-ease);
}

.sp-extra-link-drag :deep(svg) {
  pointer-events: none;
}

.sp-extra-link-drag:hover:not(.is-disabled) {
  color: var(--sp-ink);
  background-color: var(--sp-subtle);
}

.sp-extra-link-drag:active:not(.is-disabled) {
  cursor: grabbing;
  color: var(--sp-accent);
  background-color: var(--sp-accent-tint);
}

.sp-extra-link-drag:focus-visible {
  outline: 2px solid var(--sp-accent);
  outline-offset: -2px;
}

.sp-extra-link-drag.is-disabled {
  opacity: 0.35;
  cursor: default;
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
    padding: 3px 4px 3px 8px;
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
    flex: 1 1 calc(100% - 28px);
    width: auto;
  }
}
</style>
