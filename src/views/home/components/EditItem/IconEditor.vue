<script setup lang="ts">
import { NButton, NColorPicker, NInput, NSpin, NUpload, NUploadDragger, useMessage, useOsTheme } from 'naive-ui'
import type { InputInst, UploadFileInfo } from 'naive-ui'
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import IconScaleInput from '@/components/common/IconScaleInput/index.vue'
import ItemIcon from '@/components/common/ItemIcon/index.vue'
import { useAppStore, useAuthStore } from '@/store'
import { deletes as deleteUploadedFiles, getList as getUploadedFileList } from '@/api/system/file'
import {
  downloadIconifyIcon,
  downloadIgoutuIcon,
  downloadSiteIcon,
  fetchSiteIconCandidates,
  searchIconifyIcons,
  searchIgoutuIcons,
} from '@/api/panel/itemIcon'
import { apiRespErrMsg } from '@/utils/request/apiMessage'
import { extractDomainParts, isImeComposing, isSafeNavigationUrl, normalizeNavigationUrl } from '@/utils/cmn'
import { clampIconScale } from '@/utils/iconScale'
import { t } from '@/locales'

type EditorTab = 'site' | 'igoutu' | 'iconify' | 'image' | 'text'

const props = defineProps<{
  itemIcon: Panel.ItemIcon | null
  itemTitle?: string
  itemUrl?: string
}>()

const emit = defineEmits<{
  (e: 'update:itemIcon', value: Panel.ItemIcon): void
}>()

const ms = useMessage()
const authStore = useAuthStore()
const appStore = useAppStore()
const osTheme = useOsTheme()

const isDarkNow = computed(() => {
  if (appStore.theme === 'dark')
    return true
  if (appStore.theme === 'light')
    return false
  return osTheme.value === 'dark'
})

const defaultBg = '#00000000'
const swatchColors = [
  '#00000000',
  '#FFFFFF',
  '#F4F4F5',
  '#18181B',
  '#0F766E',
  '#15803D',
  '#B45309',
  '#B91C1C',
]

function normalizeIcon(src?: Panel.ItemIcon | null): Panel.ItemIcon {
  return {
    itemType: src?.itemType ?? 2,
    src: src?.src ?? '',
    text: src?.text ?? '',
    backgroundColor: src?.backgroundColor ?? defaultBg,
    scale: clampIconScale(src?.scale),
  }
}

// 本地已上传 / 已下载图标库与在线搜索状态（前置声明避免 TDZ）
const uploadedIcons = ref<File.Info[]>([])
const uploadedLoading = ref(false)
const deletingFileId = ref<number | null>(null)
const searchKeyword = ref('')
const searchResults = ref<Panel.IgoutuSearchItem[]>([])
const iconifyResults = ref<Panel.IconifySearchItem[]>([])

const searchTotal = ref(0)
const searching = ref(false)
const searchedQuery = ref('')
const downloadingId = ref('')
const searchError = ref('')

const iconifyTotal = ref(0)
const iconifySearchedQuery = ref('')
const iconifySearchError = ref('')

const siteUrlInput = ref((props.itemUrl || '').trim())
const siteUrlInputRef = ref<InputInst | null>(null)
const siteInputError = ref('')
const siteCandidates = ref<Panel.SiteIconCandidate[]>([])
const siteFetching = ref(false)
const siteFetchedUrl = ref('')
const siteError = ref('')
let siteAbort: AbortController | null = null
let siteUrlTouched = false
let isUnmounted = false

function isValidCustomIconSrc(raw: string): boolean {
  const trimmed = raw.trim()
  if (!trimmed)
    return true
  for (let i = 0; i < trimmed.length; i++) {
    const code = trimmed.charCodeAt(i)
    if (code <= 0x20 || code === 0x7F)
      return false
  }
  if (/^data:image\/[a-z0-9.+-]+(?:;[a-z0-9=+-]+)*,/i.test(trimmed))
    return true
  if (trimmed.startsWith('/') && !trimmed.startsWith('//') && !trimmed.startsWith('/\\'))
    return true
  try {
    const parsed = new URL(trimmed)
    return (parsed.protocol === 'http:' || parsed.protocol === 'https:') && Boolean(parsed.host)
  }
  catch {
    return false
  }
}

function resolveTabFromIcon(icon?: Panel.ItemIcon | null): EditorTab {
  if (icon?.itemType === 1)
    return 'text'
  const src = (icon?.src || '').trim()
  if (src.includes('/iconify/'))
    return 'iconify'
  if (src.includes('/igoutu/'))
    return 'igoutu'
  if (/^https?:\/\//i.test(src))
    return 'image'
  return 'site'
}

const localIcon = ref<Panel.ItemIcon>(normalizeIcon(props.itemIcon))
const activeTab = ref<EditorTab>(resolveTabFromIcon(props.itemIcon))
const customImageUrlError = computed(() => {
  const src = (localIcon.value.src || '').trim()
  if (!src)
    return ''
  return isValidCustomIconSrc(src) ? '' : t('iconItem.invalidImageUrl')
})

watch(
  () => props.itemUrl,
  (val) => {
    const nextUrl = (val || '').trim()
    if (!siteUrlTouched || !siteUrlInput.value.trim()) {
      if (siteUrlInput.value !== nextUrl) {
        siteUrlInput.value = nextUrl
        siteCandidates.value = []
        siteFetchedUrl.value = ''
        siteError.value = ''
      }
    }
  },
)

watch(
  () => props.itemIcon,
  (val) => {
    const next = normalizeIcon(val)
    const srcChanged = next.src !== localIcon.value.src
    if (
      next.itemType !== localIcon.value.itemType
      || srcChanged
      || next.text !== localIcon.value.text
      || next.backgroundColor !== localIcon.value.backgroundColor
      || next.scale !== localIcon.value.scale
    )
      localIcon.value = next

    // 外部抓站自动写入了图片图标，若当前停留在文字 Tab 则自动切回对应图片视图
    if (srcChanged && next.itemType === 2 && next.src && activeTab.value === 'text')
      activeTab.value = resolveTabFromIcon(next)
  },
  { deep: true },
)

function emitIcon(patch?: Partial<Panel.ItemIcon>) {
  if (patch)
    localIcon.value = normalizeIcon({ ...localIcon.value, ...patch })
  emit('update:itemIcon', { ...localIcon.value })
}

async function loadUploadedIcons() {
  uploadedLoading.value = true
  try {
    const res = await getUploadedFileList<Common.ListResponse<File.Info[]>>('icon')
    if (res.code === 0 && Array.isArray(res.data?.list))
      uploadedIcons.value = res.data.list
  }
  catch {
    // ignore
  }
  finally {
    uploadedLoading.value = false
  }
}

function isOnlineTab(tab: EditorTab) {
  return tab === 'igoutu' || tab === 'iconify'
}

function cancelSiteFetch() {
  if (siteAbort) {
    siteAbort.abort()
    siteAbort = null
  }
  siteFetching.value = false
}

async function runSiteFetch(rawUrl: string, fromUserAction = false) {
  const trimmed = rawUrl.trim()
  const u = normalizeNavigationUrl(trimmed)
  cancelSiteFetch()
  siteError.value = ''
  siteInputError.value = ''
  if (!trimmed) {
    siteCandidates.value = []
    siteFetchedUrl.value = ''
    if (fromUserAction) {
      siteInputError.value = t('iconItem.siteIconUrlRequired')
      ms.warning(siteInputError.value)
      nextTick(() => siteUrlInputRef.value?.focus())
    }
    return
  }
  if (!isSafeNavigationUrl(u) || u.startsWith('/')) {
    siteCandidates.value = []
    siteFetchedUrl.value = ''
    siteInputError.value = t('iconItem.invalidHttpUrl')
    if (fromUserAction) {
      ms.warning(siteInputError.value)
      nextTick(() => siteUrlInputRef.value?.focus())
    }
    return
  }
  if (siteUrlInput.value !== u)
    siteUrlInput.value = u
  const controller = new AbortController()
  siteAbort = controller
  siteFetching.value = true
  try {
    const res = await fetchSiteIconCandidates(u, { signal: controller.signal })
    if (siteAbort !== controller)
      return
    if (res.code === 0 && res.data) {
      siteCandidates.value = Array.isArray(res.data.items) ? res.data.items : []
      siteFetchedUrl.value = u
    }
    else {
      siteCandidates.value = []
      siteError.value = res.msg || t('iconItem.siteIconFetchFailed')
    }
  }
  catch (err: any) {
    if (controller.signal.aborted)
      return
    siteCandidates.value = []
    siteError.value = err?.message || t('iconItem.siteIconFetchFailed')
  }
  finally {
    if (siteAbort === controller) {
      siteFetching.value = false
      siteAbort = null
    }
  }
}

function handleUseItemUrl() {
  const u = (props.itemUrl || '').trim()
  if (!u)
    return
  siteUrlTouched = false
  siteUrlInput.value = u
  runSiteFetch(u)
}

async function handleSelectSiteIcon(item: Panel.SiteIconCandidate) {
  if (downloadingId.value)
    return
  if (item.downloaded && item.localSrc) {
    emitIcon({ itemType: 2, src: item.localSrc })
    return
  }
  downloadingId.value = item.id
  try {
    const res = await downloadSiteIcon(item.id)
    if (isUnmounted)
      return
    if (res.code === 0 && res.data?.src) {
      emitIcon({ itemType: 2, src: res.data.src })
      item.downloaded = true
      item.localSrc = res.data.src
      loadUploadedIcons()
    }
    else {
      ms.error(`${t('iconItem.igoutuDownloadFailed')}: ${res.msg || ''}`)
    }
  }
  catch (err: any) {
    if (!isUnmounted)
      ms.error(`${t('iconItem.igoutuDownloadFailed')}: ${err?.message || ''}`)
  }
  finally {
    downloadingId.value = ''
  }
}

const EDITOR_TAB_ORDER: EditorTab[] = ['site', 'igoutu', 'iconify', 'image', 'text']

function handleEditorTabKeyDown(e: KeyboardEvent) {
  const curIdx = EDITOR_TAB_ORDER.indexOf(activeTab.value)
  if (curIdx < 0)
    return
  let nextIdx = -1
  if (e.key === 'ArrowRight')
    nextIdx = (curIdx + 1) % EDITOR_TAB_ORDER.length
  else if (e.key === 'ArrowLeft')
    nextIdx = (curIdx - 1 + EDITOR_TAB_ORDER.length) % EDITOR_TAB_ORDER.length
  else if (e.key === 'Home')
    nextIdx = 0
  else if (e.key === 'End')
    nextIdx = EDITOR_TAB_ORDER.length - 1
  if (nextIdx < 0)
    return
  e.preventDefault()
  switchTab(EDITOR_TAB_ORDER[nextIdx])
  const listEl = (e.currentTarget as HTMLElement | null)?.closest('[role="tablist"]')
  nextTick(() => {
    const btns = listEl?.querySelectorAll<HTMLButtonElement>('[role="tab"]')
    btns?.[nextIdx]?.focus()
  })
}

function handleSiteFetchEnter(e: KeyboardEvent) {
  if (isImeComposing(e))
    return
  e.preventDefault()
  runSiteFetch(siteUrlInput.value, true)
}

function handleIconSearchEnter(e: KeyboardEvent) {
  if (isImeComposing(e))
    return
  e.preventDefault()
  runActiveSearch(searchKeyword.value)
}

function switchTab(tab: EditorTab) {
  if (isOnlineTab(activeTab.value) && activeTab.value !== tab)
    cancelSearch()
  if (activeTab.value === 'site' && tab !== 'site')
    cancelSiteFetch()
  activeTab.value = tab
  if (tab === 'text') {
    emitIcon({ itemType: 1 })
  }
  else {
    emitIcon({ itemType: 2 })
    if (uploadedIcons.value.length === 0)
      loadUploadedIcons()
    if (tab === 'site') {
      if (!siteUrlInput.value.trim() && props.itemUrl?.trim())
        siteUrlInput.value = props.itemUrl.trim()
      const target = siteUrlInput.value.trim()
      if (target && siteFetchedUrl.value !== target)
        runSiteFetch(target)
      return
    }
    // 切换在线图标库时若已有关键词且未搜过当前库，自动触发一次搜索避免重复输入
    const q = searchKeyword.value.trim()
    if (tab === 'igoutu' && q && searchedQuery.value !== q)
      runIgoutuSearch(q)
    else if (tab === 'iconify' && q && iconifySearchedQuery.value !== q)
      runIconifySearch(q)
  }
}

const IGOUTU_DARK_MONO_PLATFORMS = new Set([
  'ios7',
  'ios_filled',
  'ios_glyphs',
  'm_outlined',
  'm_rounded',
  'm_sharp',
  'm_two_tone',
  'material',
  'material-outlined',
  'material-rounded',
  'material-sharp',
  'material-two-tone',
  'win10',
  'win8',
  'android',
  'androidl',
  'fluent-systems-regular',
  'fluent-systems-filled',
  'plumpy',
  'glyph-neue',
  'p1em',
  'small',
  'tiny-glyph',
  'sf-regular',
  'sf-regular-filled',
  'sf-black',
  'sf-black-filled',
  'sf-ultralight',
  'sf-ultralight-filled',
])

type DarkInspectKind = 'mono-dark' | 'dark' | 'normal'
const imgToneCache = new Map<string, DarkInspectKind>()
let sharedInspectCanvas: HTMLCanvasElement | null = null
const detectedImageTone = reactive<Record<string, DarkInspectKind>>({})

function inspectImageDarkness(img: HTMLImageElement): DarkInspectKind | null {
  if (!img.complete || img.naturalWidth <= 0 || img.naturalHeight <= 0)
    return null
  try {
    if (!sharedInspectCanvas) {
      sharedInspectCanvas = document.createElement('canvas')
      sharedInspectCanvas.width = 24
      sharedInspectCanvas.height = 24
    }
    const ctx = sharedInspectCanvas.getContext('2d', { willReadFrequently: true })
    if (!ctx)
      return null
    ctx.clearRect(0, 0, 24, 24)
    ctx.drawImage(img, 0, 0, 24, 24)
    const { data } = ctx.getImageData(0, 0, 24, 24)
    let visibleCount = 0
    let darkMonoCount = 0
    let darkCount = 0
    for (let i = 0; i < data.length; i += 4) {
      const a = data[i + 3]
      if (a <= 24)
        continue
      const r = data[i]
      const g = data[i + 1]
      const b = data[i + 2]
      const maxC = Math.max(r, g, b)
      const minC = Math.min(r, g, b)
      const luma = 0.299 * r + 0.587 * g + 0.114 * b
      visibleCount++
      if (maxC <= 55 && maxC - minC <= 24)
        darkMonoCount++
      if (luma <= 58)
        darkCount++
    }
    if (visibleCount === 0)
      return 'normal'
    if (darkMonoCount / visibleCount >= 0.96)
      return 'mono-dark'
    if (darkCount / visibleCount >= 0.88)
      return 'dark'
    return 'normal'
  }
  catch {
    return null
  }
}

function handlePreviewImageLoad(e: Event, url?: string) {
  if (!url)
    return
  const cached = imgToneCache.get(url)
  if (cached) {
    if (detectedImageTone[url] !== cached)
      detectedImageTone[url] = cached
    return
  }
  const img = e.target as HTMLImageElement | null
  if (!img)
    return
  const kind = inspectImageDarkness(img)
  if (!kind)
    return
  if (imgToneCache.size >= 500)
    imgToneCache.clear()
  imgToneCache.set(url, kind)
  detectedImageTone[url] = kind
}

function isMonoLocalIcon(src?: string) {
  if (!src)
    return false
  const lower = src.toLowerCase()
  return lower.includes('/iconify-mono--') || lower.includes('/igoutu-mono-')
}

function isIgoutuMono(item: Panel.IgoutuSearchItem) {
  if (!item.isColor || item.isMono || isMonoLocalIcon(item.localSrc))
    return true
  if (IGOUTU_DARK_MONO_PLATFORMS.has((item.platform || '').trim().toLowerCase()))
    return true
  return detectedImageTone[item.previewUrl] === 'mono-dark'
}

function needsLightPlateInDark(url?: string, excludeMono = false) {
  if (!isDarkNow.value || !url)
    return false
  if (excludeMono && isMonoLocalIcon(url))
    return false
  const kind = detectedImageTone[url]
  return kind === 'mono-dark' || kind === 'dark'
}

const downloadedIgoutuIcons = computed(() => {
  const kw = searchKeyword.value.trim().toLowerCase()
  return uploadedIcons.value.filter((item) => {
    if (!kw)
      return true
    return (item.fileName || '').toLowerCase().includes(kw) || (item.src || '').toLowerCase().includes(kw)
  })
})

function isIconSelected(src?: string) {
  return Boolean(src) && localIcon.value.itemType === 2 && localIcon.value.src === src
}

function getDeleteTooltip(item: File.Info): string {
  if (item.inUse && item.refs && item.refs.length > 0) {
    const shown = item.refs.slice(0, 3).join('、')
    const suffix = item.refs.length > 3 ? ` 等 ${item.refCount || item.refs.length} 处` : ''
    return `正在被使用（${shown}${suffix}），无法删除`
  }
  if (isIconSelected(item.src))
    return '当前正在编辑选中，无法删除'
  return '删除本地图标'
}

function isDeleteBlocked(item: File.Info): boolean {
  return Boolean(item.inUse) || isIconSelected(item.src)
}

async function handleDeleteUploadedIcon(item: File.Info) {
  if (!item.id || isDeleteBlocked(item) || deletingFileId.value !== null)
    return
  deletingFileId.value = item.id
  try {
    const res = await deleteUploadedFiles([item.id])
    if (res.code === 0) {
      // 同步清除在线搜索结果中的已下载缓存标记，避免再次点击命中 404
      searchResults.value.forEach((s) => {
        if (s.localSrc && s.localSrc === item.src) {
          s.downloaded = false
          s.localSrc = ''
        }
      })
      iconifyResults.value.forEach((s) => {
        if (s.localSrc && s.localSrc === item.src) {
          s.downloaded = false
          s.localSrc = ''
        }
      })
      siteCandidates.value.forEach((s) => {
        if (s.localSrc && s.localSrc === item.src) {
          s.downloaded = false
          s.localSrc = ''
        }
      })
      ms.success(t('common.deleteSuccess'))
      await loadUploadedIcons()
    }
    else {
      ms.error(res.msg || t('common.deleteFail'))
    }
  }
  catch (e: any) {
    ms.error(e?.message || t('common.deleteFail'))
  }
  finally {
    deletingFileId.value = null
  }
}

// 在线搜索定时与取消控制（350ms 防抖 + AbortController 自动取消过期请求）
let searchTimer: ReturnType<typeof setTimeout> | null = null
let searchAbort: AbortController | null = null
let skipNextSearchWatch = false

const itemDomainParts = computed(() => extractDomainParts(props.itemUrl))
const itemDomainPrefix = computed(() => itemDomainParts.value.prefix)
const itemDomainCore = computed(() => itemDomainParts.value.domain)

function runActiveSearch(rawQuery: string) {
  if (activeTab.value === 'iconify')
    runIconifySearch(rawQuery)
  else
    runIgoutuSearch(rawQuery)
}

function handleUseItemDomainPrefix() {
  const prefix = itemDomainPrefix.value
  if (!prefix)
    return
  if (searchKeyword.value !== prefix)
    skipNextSearchWatch = true
  searchKeyword.value = prefix
  runActiveSearch(prefix)
}

function handleUseItemDomain() {
  const domain = itemDomainCore.value
  if (!domain)
    return
  if (searchKeyword.value !== domain)
    skipNextSearchWatch = true
  searchKeyword.value = domain
  runActiveSearch(domain)
}

function handleUseItemTitle() {
  const title = (props.itemTitle || '').trim()
  if (!title)
    return
  if (searchKeyword.value !== title)
    skipNextSearchWatch = true
  searchKeyword.value = title
  runActiveSearch(title)
}

function cancelSearch() {
  if (searchTimer) {
    clearTimeout(searchTimer)
    searchTimer = null
  }
  if (searchAbort) {
    searchAbort.abort()
    searchAbort = null
  }
  searching.value = false
}

async function runIgoutuSearch(rawQuery: string) {
  const q = rawQuery.trim()
  cancelSearch()
  searchError.value = ''
  if (!q) {
    searchResults.value = []
    searchTotal.value = 0
    searchedQuery.value = ''
    return
  }
  const controller = new AbortController()
  searchAbort = controller
  searching.value = true
  try {
    const res = await searchIgoutuIcons(q, { amount: 40, offset: 0, signal: controller.signal })
    if (searchAbort !== controller)
      return
    if (res.code === 0 && res.data) {
      searchResults.value = Array.isArray(res.data.items) ? res.data.items : []
      searchTotal.value = Number(res.data.total || 0)
      searchedQuery.value = q
    }
    else {
      searchResults.value = []
      searchTotal.value = 0
      searchError.value = res.msg || t('iconItem.igoutuSearchFailed')
    }
  }
  catch (err: any) {
    if (controller.signal.aborted)
      return
    searchResults.value = []
    searchTotal.value = 0
    searchError.value = err?.message || t('iconItem.igoutuSearchFailed')
  }
  finally {
    if (searchAbort === controller) {
      searching.value = false
      searchAbort = null
    }
  }
}

async function runIconifySearch(rawQuery: string) {
  const q = rawQuery.trim()
  cancelSearch()
  iconifySearchError.value = ''
  if (!q) {
    iconifyResults.value = []
    iconifyTotal.value = 0
    iconifySearchedQuery.value = ''
    return
  }
  const controller = new AbortController()
  searchAbort = controller
  searching.value = true
  try {
    const res = await searchIconifyIcons(q, { limit: 48, signal: controller.signal })
    if (searchAbort !== controller)
      return
    if (res.code === 0 && res.data) {
      iconifyResults.value = Array.isArray(res.data.items) ? res.data.items : []
      iconifyTotal.value = Number(res.data.total || 0)
      iconifySearchedQuery.value = q
    }
    else {
      iconifyResults.value = []
      iconifyTotal.value = 0
      iconifySearchError.value = res.msg || t('iconItem.iconifySearchFailed')
    }
  }
  catch (err: any) {
    if (controller.signal.aborted)
      return
    iconifyResults.value = []
    iconifyTotal.value = 0
    iconifySearchError.value = err?.message || t('iconItem.iconifySearchFailed')
  }
  finally {
    if (searchAbort === controller) {
      searching.value = false
      searchAbort = null
    }
  }
}

watch(searchKeyword, (kw) => {
  if (!isOnlineTab(activeTab.value))
    return
  if (skipNextSearchWatch) {
    skipNextSearchWatch = false
    return
  }
  if (searchTimer) {
    clearTimeout(searchTimer)
    searchTimer = null
  }
  const q = kw.trim()
  if (!q) {
    cancelSearch()
    searchResults.value = []
    searchTotal.value = 0
    searchedQuery.value = ''
    searchError.value = ''
    iconifyResults.value = []
    iconifyTotal.value = 0
    iconifySearchedQuery.value = ''
    iconifySearchError.value = ''
    return
  }
  searchTimer = setTimeout(() => {
    searchTimer = null
    runActiveSearch(q)
  }, 350)
})

async function handleSelectIgoutu(item: Panel.IgoutuSearchItem) {
  if (downloadingId.value)
    return
  // 已经下载到本地直接选中复用
  if (item.downloaded && item.localSrc) {
    emitIcon({ itemType: 2, src: item.localSrc })
    return
  }
  downloadingId.value = item.id
  try {
    const res = await downloadIgoutuIcon({
      id: item.id,
      name: item.name,
      commonName: item.commonName,
      platform: item.platform,
      category: item.category,
    })
    if (isUnmounted)
      return
    if (res.code === 0 && res.data?.src) {
      emitIcon({ itemType: 2, src: res.data.src })
      item.downloaded = true
      item.localSrc = res.data.src
      loadUploadedIcons()
    }
    else {
      ms.error(`${t('iconItem.igoutuDownloadFailed')}: ${res.msg || ''}`)
    }
  }
  catch (err: any) {
    if (!isUnmounted)
      ms.error(`${t('iconItem.igoutuDownloadFailed')}: ${err?.message || ''}`)
  }
  finally {
    downloadingId.value = ''
  }
}

async function handleSelectIconify(item: Panel.IconifySearchItem) {
  if (downloadingId.value)
    return
  if (item.downloaded && item.localSrc) {
    emitIcon({ itemType: 2, src: item.localSrc })
    return
  }
  downloadingId.value = item.id
  try {
    const res = await downloadIconifyIcon({
      prefix: item.prefix,
      name: item.name,
      collection: item.collection,
    })
    if (isUnmounted)
      return
    if (res.code === 0 && res.data?.src) {
      emitIcon({ itemType: 2, src: res.data.src })
      item.downloaded = true
      item.localSrc = res.data.src
      loadUploadedIcons()
    }
    else {
      ms.error(`${t('iconItem.igoutuDownloadFailed')}: ${res.msg || ''}`)
    }
  }
  catch (err: any) {
    if (!isUnmounted)
      ms.error(`${t('iconItem.igoutuDownloadFailed')}: ${err?.message || ''}`)
  }
  finally {
    downloadingId.value = ''
  }
}

function handlePickLocalIcon(src: string) {
  emitIcon({ itemType: 2, src })
}

function handleUploadFinish({
  file,
  event,
}: {
  file: UploadFileInfo
  event?: ProgressEvent
}) {
  try {
    const res = JSON.parse((event?.target as XMLHttpRequest).response)
    if (res.code === 0 && res.data?.imageUrl) {
      emitIcon({ itemType: 2, src: res.data.imageUrl })
      loadUploadedIcons()
    }
    else {
      apiRespErrMsg(res)
    }
  }
  catch {
    ms.error(t('common.uploadFail'))
  }
  return file
}

onMounted(() => {
  loadUploadedIcons()
})

onBeforeUnmount(() => {
  isUnmounted = true
  cancelSearch()
  cancelSiteFetch()
})
</script>

<template>
  <div class="sp-icon-editor w-full">
    <!-- 五段式图标来源切换器 -->
    <div class="sp-segmented" role="tablist" :aria-label="$t('iconItem.tabIcon')">
      <button
        type="button"
        role="tab"
        :tabindex="activeTab === 'site' ? 0 : -1"
        :aria-selected="activeTab === 'site'"
        class="sp-segmented-item"
        :class="{ 'is-active': activeTab === 'site' }"
        @click="switchTab('site')"
        @keydown="handleEditorTabKeyDown"
      >
        {{ $t('iconItem.siteIconTab') }}
      </button>
      <button
        type="button"
        role="tab"
        :tabindex="activeTab === 'igoutu' ? 0 : -1"
        :aria-selected="activeTab === 'igoutu'"
        class="sp-segmented-item"
        :class="{ 'is-active': activeTab === 'igoutu' }"
        @click="switchTab('igoutu')"
        @keydown="handleEditorTabKeyDown"
      >
        {{ $t('iconItem.igoutuTab') }}
      </button>
      <button
        type="button"
        role="tab"
        :tabindex="activeTab === 'iconify' ? 0 : -1"
        :aria-selected="activeTab === 'iconify'"
        class="sp-segmented-item"
        :class="{ 'is-active': activeTab === 'iconify' }"
        @click="switchTab('iconify')"
        @keydown="handleEditorTabKeyDown"
      >
        {{ $t('iconItem.iconifyOnlineIcon') }}
      </button>
      <button
        type="button"
        role="tab"
        :tabindex="activeTab === 'image' ? 0 : -1"
        :aria-selected="activeTab === 'image'"
        class="sp-segmented-item"
        :class="{ 'is-active': activeTab === 'image' }"
        @click="switchTab('image')"
        @keydown="handleEditorTabKeyDown"
      >
        {{ $t('iconItem.localOrExternalTab') }}
      </button>
      <button
        type="button"
        role="tab"
        :tabindex="activeTab === 'text' ? 0 : -1"
        :aria-selected="activeTab === 'text'"
        class="sp-segmented-item"
        :class="{ 'is-active': activeTab === 'text' }"
        @click="switchTab('text')"
        @keydown="handleEditorTabKeyDown"
      >
        {{ $t('iconItem.textIconTab') }}
      </button>
    </div>

    <!-- 实时预览 + 像素加减调节 + 背景色 -->
    <div class="sp-preview-row">
      <div class="sp-preview-well sp-checkerboard">
        <ItemIcon :item-icon="localIcon" :size="60" />
      </div>

      <div class="sp-preview-controls">
        <div class="sp-control-line">
          <span class="sp-control-label">{{ $t('iconItem.scaleLabel') }}</span>
          <IconScaleInput
            :model-value="localIcon.scale"
            @update:model-value="(v) => emitIcon({ scale: v })"
          />
        </div>
        <div class="sp-control-hint">
          {{ $t('iconItem.scaleHint') }}
        </div>

        <div class="sp-control-line mt-2">
          <span class="sp-control-label">{{ $t('common.backgroundColor') }}</span>
          <div class="w-[140px]">
            <NColorPicker
              :value="localIcon.backgroundColor"
              size="small"
              :modes="['hex']"
              :swatches="swatchColors"
              @update:value="(v: string) => emitIcon({ backgroundColor: v })"
            />
          </div>
          <NButton
            v-if="localIcon.backgroundColor !== defaultBg"
            size="tiny"
            quaternary
            @click="emitIcon({ backgroundColor: defaultBg })"
          >
            {{ $t('common.reset') }}
          </NButton>
        </div>
      </div>
    </div>

    <!-- 模式 0：从目标网站抓取多清晰度站点图标（Favicon / Apple Touch / SVG / 公网高清源） -->
    <div v-if="activeTab === 'site'" class="sp-igoutu-box">
      <div class="sp-igoutu-search-bar">
        <NInput
          ref="siteUrlInputRef"
          v-model:value="siteUrlInput"
          size="small"
          clearable
          :status="(siteInputError || siteError) ? 'error' : undefined"
          :input-props="{ 'type': 'url', 'inputmode': 'url', 'autocorrect': 'off', 'autocapitalize': 'none', 'spellcheck': false, 'enterkeyhint': 'go', 'aria-invalid': (siteInputError || siteError) ? 'true' : undefined }"
          :placeholder="$t('iconItem.siteIconPlaceholder')"
          @update:value="() => { siteUrlTouched = true; siteInputError = ''; siteError = '' }"
          @keydown.enter="handleSiteFetchEnter"
        >
          <template #prefix>
            <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" class="w-3.5 h-3.5 opacity-60">
              <circle cx="10" cy="10" r="7" />
              <path d="M3.5 10h13M10 3c2 2.2 2 11.8 0 14M10 3c-2 2.2-2 11.8 0 14" stroke-linecap="round" />
            </svg>
          </template>
        </NInput>
        <NButton
          size="small"
          secondary
          :disabled="!(itemUrl || '').trim()"
          :title="$t('iconItem.useItemUrlTitle')"
          @click="handleUseItemUrl"
        >
          {{ $t('iconItem.useItemUrl') }}
        </NButton>
        <NButton
          size="small"
          type="primary"
          :disabled="!siteUrlInput.trim()"
          :loading="siteFetching"
          @click="runSiteFetch(siteUrlInput, true)"
        >
          {{ $t('iconItem.siteIconFetch') }}
        </NButton>
      </div>

      <!-- 站点候选图标网格 -->
      <div v-if="siteFetching || siteError || siteCandidates.length > 0 || (siteFetchedUrl && siteFetchedUrl === siteUrlInput.trim())" class="sp-section-block">
        <div class="sp-section-head">
          <span>{{ $t('iconItem.siteIconResults') }}</span>
          <span v-if="!siteFetching && siteCandidates.length > 0" class="font-mono-tabular">
            {{ $t('iconItem.igoutuTotalCount', { count: String(siteCandidates.length) }) }}
          </span>
        </div>

        <div v-if="siteFetching" class="sp-empty-state">
          <NSpin size="small" />
          <span>{{ $t('iconItem.siteIconFetching') }}</span>
        </div>

        <div v-else-if="siteError" class="sp-empty-state sp-error-text">
          <span>{{ siteError }}</span>
        </div>

        <div v-else-if="siteCandidates.length > 0" class="sp-igoutu-grid">
          <button
            v-for="item in siteCandidates"
            :key="item.id"
            type="button"
            class="sp-igoutu-cell"
            :class="{ 'is-selected': item.localSrc && isIconSelected(item.localSrc) }"
            :disabled="downloadingId !== ''"
            :title="`${item.host} · ${item.label} (${item.source})`"
            @click="handleSelectSiteIcon(item)"
          >
            <div class="sp-igoutu-thumb" :class="{ 'is-light-plate': needsLightPlateInDark(item.previewUrl) }">
              <NSpin v-if="downloadingId === item.id" size="small" />
              <img
                v-else
                :src="item.previewUrl"
                :alt="item.label"
                loading="lazy"
                decoding="async"
                class="sp-igoutu-img"
                @load="handlePreviewImageLoad($event, item.previewUrl)"
              >
            </div>
            <span class="sp-igoutu-name">{{ item.label }}</span>
            <span v-if="item.downloaded" class="sp-igoutu-badge">
              {{ $t('iconItem.igoutuDownloaded') }}
            </span>
            <span v-else class="sp-igoutu-meta">
              {{ item.source }}
            </span>
          </button>
        </div>

        <div v-else class="sp-empty-state">
          <span>{{ $t('iconItem.siteIconNoMatch') }}</span>
        </div>
      </div>

      <!-- 本地已存图标快速复用 -->
      <div v-if="uploadedIcons.length > 0" class="sp-section-block">
        <div class="sp-section-head">
          <span>{{ $t('iconItem.localSavedIcons') }}</span>
          <span class="font-mono-tabular">
            {{ uploadedIcons.length > 24 ? $t('iconItem.topNOfTotal', { shown: 24, total: uploadedIcons.length }) : uploadedIcons.length }}
          </span>
        </div>
        <div class="sp-local-strip">
          <div
            v-for="item in uploadedIcons.slice(0, 24)"
            :key="item.id || item.src"
            class="sp-local-chip"
            :class="{ 'is-selected': isIconSelected(item.src) }"
            :title="item.fileName"
            @click="handlePickLocalIcon(item.src)"
          >
            <img
              :src="item.src"
              :alt="item.fileName"
              loading="lazy"
              class="sp-local-chip-img"
              :class="{
                'sp-mono-invert': isDarkNow && isMonoLocalIcon(item.src),
                'is-light-plate': needsLightPlateInDark(item.src, true),
              }"
              @load="handlePreviewImageLoad($event, item.src)"
            >
            <span class="sp-local-chip-name">{{ item.fileName }}</span>
            <button
              type="button"
              class="sp-local-chip-del"
              :class="{ 'is-blocked': isDeleteBlocked(item) }"
              :disabled="isDeleteBlocked(item) || deletingFileId === item.id"
              :title="getDeleteTooltip(item)"
              @click.stop="handleDeleteUploadedIcon(item)"
            >
              <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" class="w-3 h-3">
                <path d="M3.5 4.5h9M6 4.5V3.2h4v1.3M5 4.5l.5 8h5l.5-8" stroke-linecap="round" stroke-linejoin="round" />
              </svg>
            </button>
          </div>
        </div>
      </div>

      <div class="sp-igoutu-footer">
        <span>{{ $t('iconItem.siteIconFooterLeft') }}</span>
        <span>{{ $t('iconItem.autoSaveLocalLib') }}</span>
      </div>
    </div>

    <!-- 模式 1 & 2：igoutu.cn / Iconify 在线图标搜索与本地已下载复用 -->
    <div v-else-if="activeTab === 'igoutu' || activeTab === 'iconify'" class="sp-igoutu-box">
      <div class="sp-igoutu-search-bar">
        <NInput
          v-model:value="searchKeyword"
          size="small"
          clearable
          :input-props="{ type: 'search', enterkeyhint: 'search', autocorrect: 'off', autocapitalize: 'none', spellcheck: false }"
          :placeholder="activeTab === 'iconify' ? $t('iconItem.iconifySearchPlaceholder') : $t('iconItem.igoutuSearchPlaceholder')"
          @keydown.enter="handleIconSearchEnter"
        >
          <template #prefix>
            <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" class="w-3.5 h-3.5 opacity-60">
              <circle cx="9" cy="9" r="5.5" />
              <path d="m13.5 13.5 3.5 3.5" stroke-linecap="round" />
            </svg>
          </template>
        </NInput>
        <NButton
          size="small"
          secondary
          :disabled="!itemDomainPrefix"
          :title="itemDomainPrefix ? $t('iconItem.useItemDomainPrefixTitle', { prefix: itemDomainPrefix }) : $t('iconItem.useItemDomainPrefixTitleEmpty')"
          @click="handleUseItemDomainPrefix"
        >
          {{ $t('iconItem.useItemDomainPrefix') }}
        </NButton>
        <NButton
          size="small"
          secondary
          :disabled="!itemDomainCore"
          :title="itemDomainCore ? $t('iconItem.useItemDomainTitle', { domain: itemDomainCore }) : $t('iconItem.useItemDomainTitleEmpty')"
          @click="handleUseItemDomain"
        >
          {{ $t('iconItem.useItemDomain') }}
        </NButton>
        <NButton
          size="small"
          secondary
          :disabled="!(itemTitle || '').trim()"
          :title="$t('iconItem.useItemTitleTip')"
          @click="handleUseItemTitle"
        >
          {{ $t('iconItem.useItemTitle') }}
        </NButton>
        <NButton size="small" type="primary" :loading="searching" @click="runActiveSearch(searchKeyword)">
          {{ $t('common.search') }}
        </NButton>
      </div>

      <!-- 已下载 / 已上传本地图标复用条 -->
      <div v-if="downloadedIgoutuIcons.length > 0" class="sp-section-block">
        <div class="sp-section-head">
          <span>{{ $t('iconItem.localSavedIcons') }}</span>
          <span class="font-mono-tabular">
            {{ downloadedIgoutuIcons.length > 24 ? $t('iconItem.topNOfTotal', { shown: 24, total: downloadedIgoutuIcons.length }) : downloadedIgoutuIcons.length }}
          </span>
        </div>
        <div class="sp-local-strip">
          <div
            v-for="item in downloadedIgoutuIcons.slice(0, 24)"
            :key="item.id || item.src"
            class="sp-local-chip"
            :class="{ 'is-selected': isIconSelected(item.src) }"
            :title="item.fileName"
            @click="handlePickLocalIcon(item.src)"
          >
            <img
              :src="item.src"
              :alt="item.fileName"
              loading="lazy"
              class="sp-local-chip-img"
              :class="{
                'sp-mono-invert': isDarkNow && isMonoLocalIcon(item.src),
                'is-light-plate': needsLightPlateInDark(item.src, true),
              }"
              @load="handlePreviewImageLoad($event, item.src)"
            >
            <span class="sp-local-chip-name">{{ item.fileName }}</span>
            <button
              type="button"
              class="sp-local-chip-del"
              :class="{ 'is-blocked': isDeleteBlocked(item) }"
              :disabled="isDeleteBlocked(item) || deletingFileId === item.id"
              :title="getDeleteTooltip(item)"
              @click.stop="handleDeleteUploadedIcon(item)"
            >
              <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" class="w-3 h-3">
                <path d="M3.5 4.5h9M6 4.5V3.2h4v1.3M5 4.5l.5 8h5l.5-8" stroke-linecap="round" stroke-linejoin="round" />
              </svg>
            </button>
          </div>
        </div>
      </div>

      <!-- igoutu 在线搜索结果网格 -->
      <div v-if="activeTab === 'igoutu' && (searching || searchError || searchKeyword.trim())" class="sp-section-block">
        <div v-if="searchKeyword.trim()" class="sp-section-head">
          <span>{{ $t('iconItem.igoutuOnlineResults') }}</span>
          <span v-if="!searching && searchedQuery === searchKeyword.trim() && searchTotal > 0" class="font-mono-tabular">
            {{ $t('iconItem.igoutuTotalCount', { count: String(searchTotal) }) }}
          </span>
        </div>

        <div v-if="searching" class="sp-empty-state">
          <NSpin size="small" />
          <span>{{ $t('iconItem.igoutuSearching') }}</span>
        </div>

        <div v-else-if="searchError" class="sp-empty-state sp-error-text">
          <span>{{ searchError }}</span>
        </div>

        <div v-else-if="searchResults.length > 0" class="sp-igoutu-grid">
          <button
            v-for="item in searchResults"
            :key="item.id"
            type="button"
            class="sp-igoutu-cell"
            :class="{ 'is-selected': item.localSrc && isIconSelected(item.localSrc) }"
            :disabled="downloadingId !== ''"
            :title="`${item.name}${item.platform ? ` (${item.platform})` : ''}`"
            @click="handleSelectIgoutu(item)"
          >
            <div
              class="sp-igoutu-thumb"
              :class="{ 'is-light-plate': isDarkNow && !isIgoutuMono(item) && detectedImageTone[item.previewUrl] === 'dark' }"
            >
              <NSpin v-if="downloadingId === item.id" size="small" />
              <img
                v-else
                :src="item.previewUrl"
                :alt="item.name"
                loading="lazy"
                decoding="async"
                class="sp-igoutu-img"
                :class="{ 'sp-mono-invert': isDarkNow && isIgoutuMono(item) }"
                @load="handlePreviewImageLoad($event, item.previewUrl)"
              >
            </div>
            <span class="sp-igoutu-name">{{ item.name }}</span>
            <span v-if="item.downloaded" class="sp-igoutu-badge">
              {{ $t('iconItem.igoutuDownloaded') }}
            </span>
            <span v-else-if="item.platform" class="sp-igoutu-meta">
              {{ item.platform }}
            </span>
          </button>
        </div>

        <div v-else-if="searchedQuery === searchKeyword.trim()" class="sp-empty-state">
          <span>{{ $t('iconItem.igoutuNoMatch') }}</span>
        </div>
      </div>

      <!-- Iconify 在线搜索结果网格 -->
      <div v-if="activeTab === 'iconify' && (searching || iconifySearchError || searchKeyword.trim())" class="sp-section-block">
        <div v-if="searchKeyword.trim()" class="sp-section-head">
          <span>{{ $t('iconItem.igoutuOnlineResults') }}</span>
          <span v-if="!searching && iconifySearchedQuery === searchKeyword.trim() && iconifyTotal > 0" class="font-mono-tabular">
            {{ $t('iconItem.igoutuTotalCount', { count: String(iconifyTotal) }) }}
          </span>
        </div>

        <div v-if="searching" class="sp-empty-state">
          <NSpin size="small" />
          <span>{{ $t('iconItem.iconifySearching') }}</span>
        </div>

        <div v-else-if="iconifySearchError" class="sp-empty-state sp-error-text">
          <span>{{ iconifySearchError }}</span>
        </div>

        <div v-else-if="iconifyResults.length > 0" class="sp-igoutu-grid">
          <button
            v-for="item in iconifyResults"
            :key="item.id"
            type="button"
            class="sp-igoutu-cell"
            :class="{ 'is-selected': item.localSrc && isIconSelected(item.localSrc) }"
            :disabled="downloadingId !== ''"
            :title="`${item.id} (${item.collection})`"
            @click="handleSelectIconify(item)"
          >
            <div class="sp-igoutu-thumb">
              <NSpin v-if="downloadingId === item.id" size="small" />
              <img
                v-else
                :src="item.previewUrl"
                :alt="item.name"
                loading="lazy"
                decoding="async"
                class="sp-igoutu-img"
                :class="{ 'sp-mono-invert': isDarkNow && !item.palette }"
              >
            </div>
            <span class="sp-igoutu-name">{{ item.name }}</span>
            <span v-if="item.downloaded" class="sp-igoutu-badge">
              {{ $t('iconItem.igoutuDownloaded') }}
            </span>
            <span v-else class="sp-igoutu-meta">
              {{ item.prefix }}
            </span>
          </button>
        </div>

        <div v-else-if="iconifySearchedQuery === searchKeyword.trim()" class="sp-empty-state">
          <span>{{ $t('iconItem.iconifyNoMatch') }}</span>
        </div>
      </div>

      <!-- 协议来源署名 -->
      <div class="sp-igoutu-footer">
        <a
          v-if="activeTab === 'iconify'"
          href="https://icon-sets.iconify.design/"
          target="_blank"
          rel="noopener noreferrer"
          class="sp-attribution-link"
        >
          Icons by icon-sets.iconify.design
        </a>
        <a
          v-else
          href="https://igoutu.cn/icons"
          target="_blank"
          rel="noopener noreferrer"
          class="sp-attribution-link"
        >
          Icons by igoutu.cn
        </a>
        <span>{{ $t('iconItem.autoSaveLocalLib') }}</span>
      </div>
    </div>

    <!-- 模式 2：本地上传或自定义图片 URL -->
    <div v-else-if="activeTab === 'image'" class="sp-image-box">
      <NInput
        :value="localIcon.src"
        size="small"
        clearable
        :status="customImageUrlError ? 'error' : undefined"
        :input-props="{ 'aria-invalid': customImageUrlError ? 'true' : undefined }"
        :placeholder="$t('iconItem.inputIconUrlOrUpload')"
        @update:value="(v: string) => emitIcon({ itemType: 2, src: v })"
        @blur="() => { if (customImageUrlError) ms.warning(customImageUrlError) }"
      />

      <NUpload
        action="/api/file/uploadImg?fileType=icon"
        :show-file-list="false"
        name="imgfile"
        accept="image/*"
        :headers="{ token: authStore.token as string }"
        class="mt-2.5"
        @finish="handleUploadFinish"
      >
        <NUploadDragger class="sp-upload-dragger">
          <div class="flex items-center justify-center gap-2 py-2">
            <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" class="w-4 h-4 opacity-70">
              <path d="M10 13V4m0 0L6.5 7.5M10 4l3.5 3.5M4 13.5v1.5A1.5 1.5 0 0 0 5.5 16.5h9a1.5 1.5 0 0 0 1.5-1.5v-1.5" stroke-linecap="round" stroke-linejoin="round" />
            </svg>
            <span class="text-xs">{{ $t('iconItem.uploadDragHint', { action: $t('iconItem.selectUpload') }) }}</span>
          </div>
        </NUploadDragger>
      </NUpload>

      <div v-if="uploadedIcons.length > 0" class="sp-section-block mt-3">
        <div class="sp-section-head">
          <span>{{ $t('iconItem.pickUploadedIcons') }}</span>
          <span class="font-mono-tabular">{{ uploadedIcons.length }}</span>
        </div>
        <div class="sp-igoutu-grid sp-igoutu-grid--compact">
          <button
            v-for="item in uploadedIcons"
            :key="item.id || item.src"
            type="button"
            class="sp-igoutu-cell"
            :class="{ 'is-selected': isIconSelected(item.src) }"
            :title="item.fileName"
            @click="handlePickLocalIcon(item.src)"
          >
            <div class="sp-igoutu-thumb" :class="{ 'is-light-plate': needsLightPlateInDark(item.src, true) }">
              <img
                :src="item.src"
                :alt="item.fileName"
                loading="lazy"
                class="sp-igoutu-img"
                :class="{ 'sp-mono-invert': isDarkNow && isMonoLocalIcon(item.src) }"
                @load="handlePreviewImageLoad($event, item.src)"
              >
            </div>
            <span class="sp-igoutu-name">{{ item.fileName }}</span>
          </button>
        </div>
      </div>
    </div>

    <!-- 模式 3：文字图标 -->
    <div v-else class="sp-text-box">
      <NInput
        :value="localIcon.text"
        size="small"
        clearable
        :maxlength="6"
        show-count
        :placeholder="$t('iconItem.textIconPlaceholder')"
        @update:value="(v: string) => emitIcon({ itemType: 1, text: v })"
      />
    </div>
  </div>
</template>

<style scoped>
.sp-icon-editor {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.sp-segmented {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 4px;
  padding: 5px;
  background-color: var(--sp-subtle);
  border: none;
  box-shadow: inset 0 0 0 1px var(--sp-border);
  border-radius: var(--sp-ui-radius);
}

@media (max-width: 540px) {
  .sp-segmented {
    grid-template-columns: repeat(3, 1fr);
  }
}

.sp-segmented-item {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 32px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--sp-ink-secondary);
  font-size: 12.5px;
  font-weight: 500;
  padding: 4px;
  white-space: nowrap;
  border-radius: max(0px, calc(var(--sp-ui-radius) - 5px));
  cursor: pointer;
  transition: background-color var(--sp-dur-fast) var(--sp-ease), color var(--sp-dur-fast) var(--sp-ease), border-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-segmented-item:hover:not(.is-active) {
  color: var(--sp-ink);
}

.sp-segmented-item.is-active {
  background-color: var(--sp-surface);
  color: var(--sp-ink);
  border-color: var(--sp-border);
  box-shadow: var(--sp-shadow-sm);
}

.sp-preview-row {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  padding: 12px;
  background-color: var(--sp-canvas);
  border: 1px solid var(--sp-border);
  border-radius: var(--sp-ui-radius);
}

.sp-preview-well {
  width: 72px;
  height: 72px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--sp-border);
  border-radius: var(--sp-ui-radius);
  overflow: hidden;
}

.sp-preview-controls {
  flex: 1;
  min-width: 0;
}

.sp-control-line {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.sp-control-label {
  font-size: 12px;
  font-weight: 500;
  color: var(--sp-ink-secondary);
  min-width: 52px;
}

.sp-control-hint {
  margin-top: 4px;
  font-size: 11px;
  color: var(--sp-ink-muted);
  line-height: 1.4;
}

.sp-igoutu-box {
  border: 1px solid var(--sp-border);
  border-radius: var(--sp-ui-radius);
  background-color: var(--sp-surface);
  padding: 10px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.sp-igoutu-search-bar {
  display: flex;
  align-items: center;
  gap: 6px;
}

@media (max-width: 540px) {
  .sp-igoutu-search-bar {
    flex-wrap: wrap;
  }

  .sp-igoutu-search-bar :deep(.n-input) {
    flex: 1 0 100%;
    width: 100%;
  }

  .sp-igoutu-search-bar :deep(.n-button) {
    flex: 1 1 auto;
  }
}

.sp-section-block {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.sp-section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 11.5px;
  color: var(--sp-ink-muted);
  padding: 0 2px;
}

.sp-local-strip {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  max-height: 82px;
  overflow-y: auto;
}

.sp-local-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 150px;
  padding: 4px 6px 4px 6px;
  border: 1px solid var(--sp-border);
  border-radius: var(--sp-ui-radius-xs);
  background-color: var(--sp-canvas);
  cursor: pointer;
  transition: border-color var(--sp-dur-fast) var(--sp-ease),
              box-shadow var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-local-chip:hover {
  border-color: var(--sp-hover-border);
  box-shadow: 0 0 8px var(--sp-hover-ring);
  background-color: var(--sp-subtle);
}

.sp-local-chip.is-selected {
  border-color: var(--sp-accent);
  background-color: var(--sp-accent-tint);
}

.sp-local-chip-img {
  width: 18px;
  height: 18px;
  object-fit: contain;
  flex-shrink: 0;
}

.sp-local-chip-img.is-light-plate {
  background-color: rgba(226, 232, 240, 0.90);
  border-radius: 4px;
  padding: 2px;
  box-sizing: border-box;
}

.sp-local-chip-name {
  font-size: 12px;
  color: var(--sp-ink);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.sp-local-chip-del {
  border: none;
  background: transparent;
  color: var(--sp-ink-muted);
  cursor: pointer;
  padding: 2px;
  display: inline-flex;
  align-items: center;
  border-radius: var(--sp-ui-radius-xs);
}

.sp-local-chip-del:hover:not(:disabled) {
  color: var(--sp-crimson);
}

.sp-local-chip-del.is-blocked {
  opacity: 0.28;
  cursor: not-allowed;
}

.sp-igoutu-grid {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 8px;
  max-height: 224px;
  overflow-y: auto;
  padding: 2px;
}

.sp-igoutu-grid--compact {
  max-height: 168px;
}

@media (max-width: 540px) {
  .sp-igoutu-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

.sp-igoutu-cell {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  padding: 8px 6px;
  border: 1px solid var(--sp-border);
  border-radius: var(--sp-ui-radius-sm);
  background-color: var(--sp-canvas);
  cursor: pointer;
  text-align: center;
  transition: border-color var(--sp-dur-fast) var(--sp-ease),
              box-shadow var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease),
              transform var(--sp-dur-fast) var(--sp-ease);
}

.sp-igoutu-cell:hover:not(:disabled) {
  border-color: var(--sp-hover-border);
  box-shadow: 0 0 10px var(--sp-hover-ring);
  background-color: var(--sp-subtle);
  transform: translateY(-1px);
}

.sp-igoutu-cell.is-selected {
  border-color: var(--sp-accent);
  background-color: var(--sp-accent-tint);
}

.sp-igoutu-cell:disabled {
  opacity: 0.6;
  cursor: wait;
}

.sp-igoutu-thumb {
  width: 38px;
  height: 38px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: var(--sp-ui-radius-xs);
  transition: background-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-igoutu-thumb.is-light-plate {
  background-color: rgba(226, 232, 240, 0.90);
  padding: 3px;
  box-sizing: border-box;
}

.sp-igoutu-img {
  width: 34px;
  height: 34px;
  object-fit: contain;
  display: block;
}

.sp-mono-invert {
  filter: brightness(0) invert(0.95);
}

.sp-igoutu-name {
  width: 100%;
  font-size: 11px;
  color: var(--sp-ink);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.sp-igoutu-meta {
  font-size: 10px;
  color: var(--sp-ink-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 100%;
}

.sp-igoutu-badge {
  font-size: 10px;
  color: var(--sp-accent);
  font-weight: 500;
}

.sp-empty-state {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 22px 12px;
  font-size: 12px;
  color: var(--sp-ink-muted);
  text-align: center;
}

.sp-error-text {
  color: var(--sp-crimson);
}

.sp-igoutu-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-top: 1px solid var(--sp-border);
  padding-top: 8px;
  font-size: 11px;
  color: var(--sp-ink-muted);
}

.sp-attribution-link {
  color: var(--sp-ink-secondary);
  text-decoration: none;
  transition: color var(--sp-dur-fast) var(--sp-ease);
}

.sp-attribution-link:hover {
  color: var(--sp-accent);
}

.sp-upload-dragger {
  padding: 8px 12px !important;
  border-radius: var(--sp-ui-radius-sm) !important;
}
</style>
