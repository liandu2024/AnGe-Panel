<script setup lang="ts">
import { VueDraggable } from 'vue-draggable-plus'
import type { DropdownOption } from 'naive-ui'
import { NBackTop, NDropdown, NEllipsis, NModal, NSkeleton, NSpin, useDialog, useMessage } from 'naive-ui'
import { computed, defineAsyncComponent, h, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import AppIcon from './components/AppIcon/index.vue'
import { Clock, SearchBox } from '@/components/deskModule'
import { SvgIcon } from '@/components/common'
import { deletes, edit, getListWithGroups, saveSortBatch } from '@/api/panel/itemIcon'
import { edit as editGroupApi, saveSort as saveGroupSortApi } from '@/api/panel/itemIconGroup'
import { copyToClipboard, isImeComposing, isSafeNavigationUrl, resetMobileViewportScale, sanitizeFooterHtml, setTitle, toSafeCssUrl, updateLocalUserInfo } from '@/utils/cmn'
import { renderLanguageOptionIcon } from '@/utils/choiceIcons'
import { languageOptions } from '@/utils/defaultData'
import type { Language } from '@/store/modules/app/helper'
import { useAppStore, useAuthStore, usePanelState } from '@/store'
import { resolveBackgroundImageSrc } from '@/store/modules/panel/helper'
import { PanelPanelConfigStyleEnum } from '@/enums'
import { VisitMode } from '@/enums/auth'
import { router } from '@/router'
import { t } from '@/locales'

interface ItemGroup extends Panel.ItemIconGroup {
  items?: Panel.ItemInfo[]
}

const AppStarter = defineAsyncComponent(() => import('./components/AppStarter/index.vue'))
const EditItem = defineAsyncComponent(() => import('./components/EditItem/index.vue'))

const ms = useMessage()
const dialog = useDialog()
const panelState = usePanelState()
const authStore = useAuthStore()
const appStore = useAppStore()

const scrollContainerRef = ref<HTMLElement | undefined>(undefined)
const mainContentRef = ref<HTMLElement | null>(null)
const groupRefs = ref<Record<number, HTMLElement | null>>({})
const groupDotMap = ref<Record<number, number>>({})
const isMobile = ref(typeof window !== 'undefined' ? window.innerWidth <= 640 : false)
const isLoading = ref(true)

const editItemInfoShow = ref<boolean>(false)
const editItemMounted = ref<boolean>(false)
const editItemInfoData = ref<Panel.ItemInfo | null>(null)
const windowShow = ref<boolean>(false)
const windowSrc = ref<string>('')
const windowTitle = ref<string>('')
const windowIframeRef = ref<HTMLIFrameElement | null>(null)
const windowIframeIsLoad = ref<boolean>(false)

const dropdownMenuX = ref(0)
const dropdownMenuY = ref(0)
const dropdownShow = ref(false)
const currentRightSelectItem = ref<Panel.ItemInfo | null>(null)
const currentAddItemIconGroupId = ref<number | undefined>()

const GROUP_TYPE_STORAGE_KEY = 'sp_home_active_group_type'
const SKELETON_LAYOUT_STORAGE_KEY = 'sp_home_skeleton_layout_v1'
const COLLAPSED_GROUPS_STORAGE_KEY = 'sp_home_collapsed_groups_v1'
const ACTIVE_LINK_SLOT_STORAGE_KEY = 'sp_home_active_link_slot_v1'
type SkeletonLayoutCache = Partial<Record<'website' | 'webpage', number[]>>
type ActiveLinkSlot = number

function loadSavedLinkSlot(): ActiveLinkSlot {
  try {
    const raw = window.localStorage.getItem(ACTIVE_LINK_SLOT_STORAGE_KEY)
    const num = Number(raw)
    if (Number.isInteger(num) && num >= 0)
      return num
  }
  catch {
    // ignore storage errors
  }
  return 0
}

function saveActiveLinkSlot(slot: ActiveLinkSlot) {
  try {
    window.localStorage.setItem(ACTIVE_LINK_SLOT_STORAGE_KEY, String(slot))
  }
  catch {
    // ignore storage errors
  }
}

function loadCollapsedGroupMap(): Record<number, boolean> {
  try {
    const raw = window.localStorage.getItem(COLLAPSED_GROUPS_STORAGE_KEY)
    if (!raw)
      return {}
    const parsed = JSON.parse(raw)
    if (!Array.isArray(parsed))
      return {}
    const next: Record<number, boolean> = {}
    for (const item of parsed) {
      const id = Number(item)
      if (Number.isFinite(id) && id > 0)
        next[id] = true
    }
    return next
  }
  catch {
    return {}
  }
}

function saveCollapsedGroupMap(map: Record<number, boolean>) {
  try {
    const ids = Object.keys(map)
      .filter(key => map[Number(key)])
      .map(key => Number(key))
      .filter(id => Number.isFinite(id) && id > 0)
    window.localStorage.setItem(COLLAPSED_GROUPS_STORAGE_KEY, JSON.stringify(ids))
  }
  catch {
    // ignore storage errors
  }
}

function loadSavedGroupType(): 'website' | 'webpage' {
  try {
    const saved = window.localStorage.getItem(GROUP_TYPE_STORAGE_KEY)
    if (saved === 'webpage' || saved === 'website')
      return saved
  }
  catch {
    // ignore storage errors
  }
  return 'website'
}

function loadSkeletonLayoutCache(): SkeletonLayoutCache {
  try {
    const raw = window.localStorage.getItem(SKELETON_LAYOUT_STORAGE_KEY)
    if (!raw)
      return {}
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object')
      return {}
    const result: SkeletonLayoutCache = {}
    for (const key of ['website', 'webpage'] as const) {
      const list = parsed[key]
      if (Array.isArray(list)) {
        const sanitized = list
          .map(n => Number(n))
          .filter(n => Number.isFinite(n) && n > 0)
          .slice(0, 3)
          .map(n => Math.min(36, Math.round(n)))
        if (sanitized.length > 0)
          result[key] = sanitized
      }
    }
    return result
  }
  catch {
    return {}
  }
}

const skeletonLayoutCache = ref<SkeletonLayoutCache>(loadSkeletonLayoutCache())

function saveSkeletonLayoutHint(groupType: 'website' | 'webpage', groupList: ItemGroup[]) {
  const counts = groupList
    .map(g => (Array.isArray(g.items) ? g.items.length : 0))
    .filter(count => count > 0)
    .slice(0, 3)
    .map(count => Math.min(36, count))
  const nextCache: SkeletonLayoutCache = { ...skeletonLayoutCache.value }
  if (counts.length > 0)
    nextCache[groupType] = counts
  else
    delete nextCache[groupType]
  skeletonLayoutCache.value = nextCache
  try {
    window.localStorage.setItem(SKELETON_LAYOUT_STORAGE_KEY, JSON.stringify(nextCache))
  }
  catch {
    // ignore storage errors
  }
}

const settingModalShow = ref(false)
const appStarterMounted = ref(false)
const websiteTabRef = ref<HTMLButtonElement | null>(null)
const webpageTabRef = ref<HTMLButtonElement | null>(null)
const mobileSearchExpanded = ref(false)
const mobileSearchOverlayRef = ref<HTMLElement | null>(null)
const mobileSearchBoxRef = ref<{ focus?: () => void; hasOpenPopover?: () => boolean; closePopover?: () => void } | null>(null)
const mobileToolsExpanded = ref(false)
const mobileToolsOverlayRef = ref<HTMLElement | null>(null)
const mobileThemeDropdownShow = ref(false)
const mobileLanguageDropdownShow = ref(false)
const mobileNetworkDropdownShow = ref(false)
const activeLinkSlot = ref<ActiveLinkSlot>(loadSavedLinkSlot())
const maxLinkCountByType = ref<{ website: number; webpage: number }>({ website: 1, webpage: 1 })
const linkCountProbedByType = ref<{ website: boolean; webpage: boolean }>({ website: false, webpage: false })
let otherTypeLinkProbeSeq = 0
const items = ref<ItemGroup[]>([])
const filterItems = ref<ItemGroup[]>([])
const currentGroupType = ref<'website' | 'webpage'>(loadSavedGroupType())
const currentSearchKeyword = ref('')
let loadSeq = 0
let resizeRafId: number | null = null

const isLoggedIn = computed(() => authStore.visitMode === VisitMode.VISIT_MODE_LOGIN)
const isCleanMode = computed(() => panelState.panelConfig.cleanCanvasMode === true)
const showTopTitle = computed(() => panelState.panelConfig.topHeaderShow !== false)
const showTopClock = computed(() => panelState.panelConfig.topClockShow !== false)
const showHeroHeader = computed(() => showTopTitle.value || showTopClock.value)
const effectiveBackgroundSrc = computed(() => resolveBackgroundImageSrc(panelState.panelConfig.backgroundImageSrc))
const effectiveBackgroundCss = computed(() => toSafeCssUrl(effectiveBackgroundSrc.value))
const isSearching = computed(() => currentSearchKeyword.value.trim() !== '' && Boolean(panelState.panelConfig.searchBoxSearchIcon))
const dragGroupName = computed(() => `panel-items-${currentGroupType.value}`)
const groupDragName = computed(() => `panel-groups-${currentGroupType.value}`)
const safeFooterHtml = computed(() => sanitizeFooterHtml(panelState.panelConfig.footerHtml || ''))
const skeletonGroups = computed(() => {
  const type = currentGroupType.value
  const isWebpage = type === 'webpage'
  const isInfoStyle = !isWebpage && panelState.panelConfig.iconStyle === PanelPanelConfigStyleEnum.info
  const maxPerGroup = isWebpage
    ? 8
    : isInfoStyle
      ? (isMobile.value ? 6 : 12)
      : (isMobile.value ? 12 : 33)

  const cached = skeletonLayoutCache.value[type]
  const rawCounts = (cached && cached.length > 0)
    ? cached
    : isWebpage
      ? [6]
      : isInfoStyle
        ? (isMobile.value ? [4, 2] : [8, 4])
        : (isMobile.value ? [8, 4] : [11, 6])

  return rawCounts.map((count, index) => ({
    index,
    count: Math.max(1, Math.min(maxPerGroup, count)),
  }))
})
const isDragging = ref(false)
const isSavingSort = ref(false)
const isGroupDragging = ref(false)
const isSavingGroupSort = ref(false)
const editingGroupId = ref<number | null>(null)
const editingGroupTitle = ref('')
const groupTitleError = ref('')
const isSavingGroupTitle = ref(false)
const groupTitleInputRef = ref<HTMLInputElement | null>(null)
const isEditingBrandTitle = ref(false)
const editingBrandTitle = ref('')
const brandTitleError = ref('')
const isSavingBrandTitle = ref(false)
const brandTitleInputRef = ref<HTMLInputElement | null>(null)
let suppressBrandBlurCommit = false
const collapsedGroupMap = ref<Record<number, boolean>>(loadCollapsedGroupMap())
const canDragGroups = computed(() =>
  isLoggedIn.value
  && !isSearching.value
  && !mobileSearchExpanded.value
  && !mobileToolsExpanded.value
  && !isSavingSort.value
  && !isSavingGroupSort.value
  && editingGroupId.value === null,
)
const hasToggleableGroups = computed(() => !isSearching.value && items.value.length > 0)
const allGroupsCollapsed = computed(() =>
  hasToggleableGroups.value && items.value.every(g => Boolean(g.id && collapsedGroupMap.value[g.id])),
)
const draggableGroups = computed<ItemGroup[]>({
  get: () => filterItems.value,
  set: (next) => {
    if (isSearching.value)
      return
    items.value = next
    filterItems.value = next
  },
})
let dragResetTimer: ReturnType<typeof setTimeout> | null = null
let dragChosenActive = false
let dragStartedDuringChoose = false
let isPrimaryPointerDown = false
let isCancellingSortableDrag = false
let dragSnapshot: Array<{ id?: number; items: Panel.ItemInfo[] }> | null = null
let groupDragSnapshot: ItemGroup[] | null = null
let groupSortSeq = 0
let suppressGroupToggleUntil = 0
let suppressBlurCommit = false
const DBLCLICK_DELAY_MS = 220
let groupTitleClickTimer: ReturnType<typeof setTimeout> | null = null
let itemClickTimer: ReturnType<typeof setTimeout> | null = null
const collapseCleanupMap = new WeakMap<HTMLElement, () => void>()
const activeCollapseTimers = new Set<ReturnType<typeof setTimeout>>()
let mainResizeObserver: ResizeObserver | null = null
let touchLongPressTimer: ReturnType<typeof setTimeout> | null = null
let resetLongPressFlagTimer: ReturnType<typeof setTimeout> | null = null
let touchStartX = 0
let touchStartY = 0
let touchLongPressTriggered = false
let suppressClickUntil = 0
let suppressOutsideClickUntil = 0
let suppressOutsideCloseUntil = 0
let mobileSearchOutsideTouchActive = false
let mobileSearchOutsideTouchMoved = false
let mobileSearchOutsideTouchHadSecondaryMenu = false
let mobileSearchOutsideTouchStartX = 0
let mobileSearchOutsideTouchStartY = 0
let suppressMobileSearchOutsideClickUntil = 0

function clearTouchLongPress() {
  if (touchLongPressTimer !== null) {
    clearTimeout(touchLongPressTimer)
    touchLongPressTimer = null
  }
}

function clearResetLongPressFlagTimer() {
  if (resetLongPressFlagTimer !== null) {
    clearTimeout(resetLongPressFlagTimer)
    resetLongPressFlagTimer = null
  }
}

function clearPendingGroupTitleClick() {
  if (groupTitleClickTimer !== null) {
    clearTimeout(groupTitleClickTimer)
    groupTitleClickTimer = null
  }
}

function clearPendingItemClick() {
  if (itemClickTimer !== null) {
    clearTimeout(itemClickTimer)
    itemClickTimer = null
  }
}

function cancelPendingSortableDrag() {
  if (isCancellingSortableDrag || typeof document === 'undefined')
    return
  const shouldCancel = isPrimaryPointerDown || dragChosenActive || isDragging.value || isGroupDragging.value
  isPrimaryPointerDown = false
  setSortingCursor(false)
  if (!shouldCancel)
    return
  isCancellingSortableDrag = true
  try {
    // 先复位本地 chosen 标记，避免合成 mouseup 触发 handleDragUnchoose 误置 suppressClickUntil 拦截后续点击
    dragChosenActive = false
    dragStartedDuringChoose = false
    document.dispatchEvent(new MouseEvent('mouseup', { bubbles: true, cancelable: true }))
    if (typeof PointerEvent !== 'undefined')
      document.dispatchEvent(new PointerEvent('pointerup', { bubbles: true, cancelable: true }))
  }
  finally {
    isCancellingSortableDrag = false
  }
}

function isMobileSearchOpen(): boolean {
  return Boolean(isMobile.value && panelState.panelConfig.searchBoxShow && mobileSearchExpanded.value)
}

function isMobileToolsOpen(): boolean {
  return Boolean(isMobile.value && mobileToolsExpanded.value)
}

function isMobileOverlayOpen(): boolean {
  return isMobileSearchOpen() || isMobileToolsOpen()
}

function hasOpenMobileSecondaryMenu(): boolean {
  if (isMobileToolsOpen() && (mobileThemeDropdownShow.value || mobileLanguageDropdownShow.value || mobileNetworkDropdownShow.value))
    return true
  if (isMobileSearchOpen() && Boolean(mobileSearchBoxRef.value?.hasOpenPopover?.()))
    return true
  return false
}

function shouldDismissMobileOverlayOnOutsideTarget(target: EventTarget | null): boolean {
  if (!isMobileOverlayOpen() || !(target instanceof Node))
    return false
  // 点击在展开的搜索框（含搜索引擎弹出条）或展开的工具栏内部：保持展开，正常交互
  if (isMobileSearchOpen() && mobileSearchOverlayRef.value?.contains(target))
    return false
  if (isMobileToolsOpen() && mobileToolsOverlayRef.value?.contains(target))
    return false
  if (target instanceof Element) {
    // 放行由展开工具栏触发的主题/网络下拉菜单，避免选菜单项时被误判为外部空白
    if (isMobileToolsOpen() && target.closest('.n-dropdown-menu, .n-dropdown, .v-binder-follower-content'))
      return false
    // 有其他弹窗/抽屉打开时交由模态层自行处理
    if (target.closest('[role="dialog"], [aria-modal="true"], .n-modal, .n-dialog, .n-drawer'))
      return false
    // 正在用关键词筛选站内项目且无二级弹出条时，允许直接点击筛选出的站点图标或网页收藏跳转
    if (!hasOpenMobileSecondaryMenu() && isMobileSearchOpen() && isSearching.value && target.closest('.sp-item-anchor, .sp-webpage-link'))
      return false
  }
  return true
}

function closeMobileSecondaryMenus() {
  mobileThemeDropdownShow.value = false
  mobileLanguageDropdownShow.value = false
  mobileNetworkDropdownShow.value = false
  mobileSearchBoxRef.value?.closePopover?.()
}

function dismissTopmostMobileOverlay(hadSecondaryMenu = false) {
  // 存在打开的二级下拉/弹出菜单时，仅关闭二级菜单，保持当前一级展开态不变
  if (hadSecondaryMenu || hasOpenMobileSecondaryMenu()) {
    closeMobileSecondaryMenus()
    return
  }
  closeActiveMobileOverlays()
}

function closeActiveMobileOverlays() {
  if (mobileSearchExpanded.value)
    closeMobileSearch()
  if (mobileToolsExpanded.value)
    closeMobileTools()
}

function resetMobileSearchOutsideTouch() {
  mobileSearchOutsideTouchActive = false
  mobileSearchOutsideTouchMoved = false
  mobileSearchOutsideTouchHadSecondaryMenu = false
}

function handleDocumentTouchStartCapture(e: TouchEvent) {
  if (dropdownShow.value && !touchLongPressTriggered) {
    // 松手后用户发起全新一次触摸时，立即解除防误关窗口，点击菜单外空白处可即时关闭
    suppressOutsideCloseUntil = 0
  }
  else if (!dropdownShow.value && !touchLongPressTriggered) {
    // 菜单已关闭后发起的新一次正常触摸，立即解除上一次关菜单带来的防透传拦截
    suppressClickUntil = 0
    suppressOutsideClickUntil = 0
  }

  // 每一次全新触摸开始时立即解除上一次外部收起残留的防透传窗口，避免吞掉紧接着的正常点击
  suppressMobileSearchOutsideClickUntil = 0

  if (!isMobileOverlayOpen()) {
    resetMobileSearchOutsideTouch()
    return
  }

  if (e.touches.length === 1 && shouldDismissMobileOverlayOnOutsideTarget(e.target)) {
    const touch = e.touches[0]
    mobileSearchOutsideTouchActive = true
    mobileSearchOutsideTouchMoved = false
    // 捕获阶段优先快照二级菜单态，防止组件 clickoutside 在 touchstart 冒泡时提前关掉导致 touchend 误关一级层
    mobileSearchOutsideTouchHadSecondaryMenu = hasOpenMobileSecondaryMenu()
    mobileSearchOutsideTouchStartX = touch.clientX
    mobileSearchOutsideTouchStartY = touch.clientY
  }
  else {
    resetMobileSearchOutsideTouch()
  }
}

function handleDocumentTouchMoveCapture(e: TouchEvent) {
  if (!mobileSearchOutsideTouchActive)
    return
  if (e.touches.length !== 1) {
    mobileSearchOutsideTouchMoved = true
    return
  }
  const touch = e.touches[0]
  if (Math.hypot(touch.clientX - mobileSearchOutsideTouchStartX, touch.clientY - mobileSearchOutsideTouchStartY) > 10)
    mobileSearchOutsideTouchMoved = true
}

function handleDocumentTouchEndCapture(e: TouchEvent) {
  if (!mobileSearchOutsideTouchActive)
    return
  const moved = mobileSearchOutsideTouchMoved
  const hadSecondaryMenu = mobileSearchOutsideTouchHadSecondaryMenu
  resetMobileSearchOutsideTouch()
  if (moved || !isMobileOverlayOpen())
    return
  // 手机端（含 iOS Safari 纯空白区）轻点外部任意区域：逐级收起（先关二级菜单，再收起一级展开层），且不触发其他动作
  suppressMobileSearchOutsideClickUntil = Date.now() + 500
  if (e.cancelable)
    e.preventDefault()
  e.stopPropagation()
  dismissTopmostMobileOverlay(hadSecondaryMenu)
}

function handleDocumentTouchCancelCapture() {
  resetMobileSearchOutsideTouch()
}

function handleDocumentPointerDownCapture(e: PointerEvent) {
  if (e.button === 0)
    isPrimaryPointerDown = true
  // 桌面端菜单已关闭后用户发起新的点击交互时，立即清零残留防透传窗口，避免吞掉紧接着的正常点击
  if (e.pointerType !== 'touch' && !dropdownShow.value && !touchLongPressTriggered) {
    suppressClickUntil = 0
    suppressOutsideClickUntil = 0
  }
  if (e.pointerType !== 'touch')
    suppressMobileSearchOutsideClickUntil = 0
}

function handleDocumentMouseDownCapture(e: MouseEvent) {
  if (Date.now() < suppressMobileSearchOutsideClickUntil) {
    e.preventDefault()
    e.stopPropagation()
    return
  }
  if (e.button !== 0 || mobileSearchOutsideTouchActive)
    return
  // 排除点击在浏览器原生滚动条轨道上的情况
  if (e.clientX >= document.documentElement.clientWidth)
    return
  if (!shouldDismissMobileOverlayOnOutsideTarget(e.target))
    return
  suppressMobileSearchOutsideClickUntil = Date.now() + 500
  e.preventDefault()
  e.stopPropagation()
  dismissTopmostMobileOverlay()
}

function handleDocumentPointerUpCapture() {
  isPrimaryPointerDown = false
}

function handleWindowBlur() {
  clearPendingItemClick()
  clearPendingGroupTitleClick()
  cancelPendingSortableDrag()
}

function handleDocumentVisibilityChange() {
  if (document.hidden) {
    clearPendingItemClick()
    clearPendingGroupTitleClick()
    cancelPendingSortableDrag()
  }
}

function handleDocumentClickCapture(e: MouseEvent) {
  if (Date.now() < suppressMobileSearchOutsideClickUntil) {
    // 移动端展开层/二级菜单点外部关闭后紧随其后的合成 click 一律拦截，不触发底层图标/按钮/分组折叠等任何动作
    suppressMobileSearchOutsideClickUntil = 0
    e.preventDefault()
    e.stopPropagation()
    return
  }
  if (shouldDismissMobileOverlayOnOutsideTarget(e.target)) {
    // 兜底拦截未经过 touch/mousedown 路径的程序化外部点击
    e.preventDefault()
    e.stopPropagation()
    dismissTopmostMobileOverlay()
    return
  }
  if (Date.now() < suppressOutsideClickUntil) {
    // 菜单点外部关闭后紧随其后的合成 click 一律拦截在捕获阶段，杜绝透传触发底层图标/按钮/收藏行
    suppressOutsideClickUntil = 0
    suppressClickUntil = 0
    e.preventDefault()
    e.stopPropagation()
  }
}

function handleItemTouchStart(e: TouchEvent, item: Panel.ItemInfo) {
  if (!isMobile.value || e.touches.length !== 1)
    return
  // 菜单或移动端顶栏展开层处于打开状态时，触摸外部图标仅用于关闭浮层，不启动新长按计时
  if (dropdownShow.value || shouldDismissMobileOverlayOnOutsideTarget(e.target))
    return
  clearTouchLongPress()
  clearResetLongPressFlagTimer()
  touchLongPressTriggered = false
  const touch = e.touches[0]
  touchStartX = touch.clientX
  touchStartY = touch.clientY
  touchLongPressTimer = setTimeout(() => {
    touchLongPressTimer = null
    touchLongPressTriggered = true
    const now = Date.now()
    suppressClickUntil = now + 1500
    suppressOutsideCloseUntil = now + 1500
    if (typeof navigator !== 'undefined' && typeof navigator.vibrate === 'function')
      navigator.vibrate(12)
    currentRightSelectItem.value = item
    const x = Math.max(16, Math.min(window.innerWidth - 16, Math.round(touchStartX)))
    const y = Math.max(16, Math.min(window.innerHeight - 16, Math.round(touchStartY)))
    if (dropdownShow.value) {
      dropdownShow.value = false
      nextTick(() => {
        dropdownMenuX.value = x
        dropdownMenuY.value = y
        dropdownShow.value = true
      })
    }
    else {
      dropdownMenuX.value = x
      dropdownMenuY.value = y
      dropdownShow.value = true
    }
  }, 420)
}

function handleItemTouchMove(e: TouchEvent) {
  if (touchLongPressTimer === null || e.touches.length !== 1)
    return
  const touch = e.touches[0]
  if (Math.hypot(touch.clientX - touchStartX, touch.clientY - touchStartY) > 10)
    clearTouchLongPress()
}

function handleItemTouchEnd(e: TouchEvent) {
  clearTouchLongPress()
  if (touchLongPressTriggered) {
    // 阻断移动端浏览器在 touchend 后合成 mousedown/mouseup/click 幽灵事件把刚弹出的菜单瞬间关闭
    if (e.cancelable)
      e.preventDefault()
    const now = Date.now()
    suppressClickUntil = now + 700
    suppressOutsideCloseUntil = now + 700
    clearResetLongPressFlagTimer()
    // 延迟一个宏任务重置标记，覆盖当前 touchend 冒泡到 document（Naive UI evtd clickoutside）的阶段
    resetLongPressFlagTimer = setTimeout(() => {
      touchLongPressTriggered = false
      resetLongPressFlagTimer = null
    }, 0)
  }
}

const mainContainerStyle = computed(() => {
  const mt = Number(panelState.panelConfig.marginTop ?? 35)
  const mb = Number(panelState.panelConfig.marginBottom ?? 35)
  const mx = Number(panelState.panelConfig.marginX ?? 50)
  const maxWidth = (panelState.panelConfig.maxWidth ?? 1300) + (panelState.panelConfig.maxWidthUnit || 'px')

  if (isMobile.value) {
    return {
      marginTop: `calc(${mt}px + env(safe-area-inset-top, 0px))`,
      marginBottom: `calc(${mb}px + env(safe-area-inset-bottom, 0px))`,
      paddingTop: '0px',
      paddingBottom: '0px',
      maxWidth,
    }
  }

  return {
    marginTop: `${mt}px`,
    marginBottom: `${mb}px`,
    paddingTop: '0px',
    paddingBottom: '0px',
    paddingLeft: `${mx}px`,
    paddingRight: `${mx}px`,
    maxWidth,
  }
})

const iconGridGapStyle = computed(() => ({
  '--sp-icon-row-gap': `${panelState.panelConfig.iconRowGapPx ?? 15}px`,
  '--sp-icon-col-gap': `${panelState.panelConfig.iconColGapPx ?? 5}px`,
}))

const heroBrandStyle = computed<Record<string, string>>(() => {
  const cfg = panelState.panelConfig
  const titleSize = Number(cfg.topHeaderTitleSizePx ?? 28)
  const timeSize = Number(cfg.topClockTimeSizePx ?? 28)
  const dateSize = Number(cfg.topClockDateSizePx ?? 15)
  return {
    'marginBottom': `${cfg.searchToBelowGapPx ?? 35}px`,
    '--sp-hero-title-size': `${titleSize}px`,
    '--sp-hero-title-weight': cfg.topHeaderTitleBold === false ? '400' : '600',
    '--sp-hero-sep-width': cfg.topHeaderSepBold === true ? '2px' : '1px',
    '--sp-hero-time-size': `${timeSize}px`,
    '--sp-hero-time-weight': cfg.topClockTimeBold === false ? '400' : '600',
    '--sp-hero-date-size': `${dateSize}px`,
    '--sp-hero-date-weight': cfg.topClockDateBold === true ? '600' : '400',
  }
})

const heroTitleColorStyle = computed(() => {
  const color = (panelState.panelConfig.topHeaderTitleColor || '').trim()
  return color ? { color } : undefined
})

const heroSepColorStyle = computed(() => {
  const color = (panelState.panelConfig.topHeaderSepColor || '').trim()
  return color ? { backgroundColor: color } : undefined
})

const currentThemeTitle = computed(() => {
  if (appStore.theme === 'light')
    return t('panelHome.themePrefix', { mode: t('panelHome.themeLight') })
  if (appStore.theme === 'dark')
    return t('panelHome.themePrefix', { mode: t('panelHome.themeDark') })
  return t('panelHome.themePrefix', { mode: t('panelHome.themeAuto') })
})

function renderMonitorSvg(size = 15) {
  return h(
    'svg',
    {
      'viewBox': '0 0 24 24',
      'width': size,
      'height': size,
      'fill': 'none',
      'stroke': 'currentColor',
      'stroke-width': '1.9',
      'stroke-linecap': 'round',
      'stroke-linejoin': 'round',
      'style': 'flex-shrink: 0; opacity: 0.88;',
      'aria-hidden': 'true',
    },
    [
      h('rect', { x: '2.5', y: '3.5', width: '19', height: '13', rx: '2.2' }),
      h('path', { d: 'M8.5 20.5h7M12 16.5v4' }),
    ],
  )
}

function renderCheckSvg(size = 14) {
  return h(
    'svg',
    {
      'viewBox': '0 0 24 24',
      'width': size,
      'height': size,
      'fill': 'none',
      'stroke': 'currentColor',
      'stroke-width': '2.2',
      'stroke-linecap': 'round',
      'stroke-linejoin': 'round',
      'style': 'flex-shrink: 0;',
      'aria-hidden': 'true',
    },
    [
      h('path', { d: 'M5 12.5 9.5 17 19 7.5' }),
    ],
  )
}

const themeDropdownOptions = computed(() => {
  const itemsList: Array<{ key: 'auto' | 'light' | 'dark'; text: string }> = [
    { key: 'auto', text: t('panelHome.themeAuto') },
    { key: 'light', text: t('panelHome.themeLight') },
    { key: 'dark', text: t('panelHome.themeDark') },
  ]
  return itemsList.map(opt => ({
    key: opt.key,
    label: () => {
      const active = appStore.theme === opt.key
      const iconVNode = opt.key === 'auto'
        ? renderMonitorSvg(15)
        : h(SvgIcon, {
          icon: opt.key === 'light' ? 'lucide:sun' : 'lucide:moon',
          style: 'font-size: 15px; opacity: 0.88; flex-shrink: 0;',
        })
      return h(
        'div',
        {
          class: 'sp-theme-menu-row',
          style: active ? { color: 'var(--sp-accent)', fontWeight: '600' } : undefined,
        },
        [
          iconVNode,
          h('span', { class: 'flex-1' }, opt.text),
          active ? renderCheckSvg(14) : null,
        ],
      )
    },
  }))
})

function handleSelectTheme(key: string | number) {
  if (key === 'auto' || key === 'light' || key === 'dark')
    appStore.setTheme(key)
}

const currentLanguageLabel = computed(() => {
  if (appStore.language === 'auto')
    return t('login.languageAuto')
  const matched = languageOptions.find(opt => opt.value === appStore.language)
  return matched?.label || t('login.languageAuto')
})

const currentLanguageTitle = computed(() =>
  t('login.languagePrefix', { lang: currentLanguageLabel.value }),
)

const currentLanguageShortBadge = computed(() => {
  if (appStore.language === 'zh-CN')
    return '简'
  if (appStore.language === 'zh-TW')
    return '繁'
  if (appStore.language === 'en-US')
    return 'EN'
  return ''
})

const languageDropdownOptions = computed(() => {
  const itemsList: Array<{ key: Language; text: string }> = [
    { key: 'auto', text: t('login.languageAuto') },
    ...languageOptions.map(opt => ({ key: opt.value as Language, text: opt.label })),
  ]
  return itemsList.map(opt => ({
    key: opt.key,
    label: () => {
      const active = appStore.language === opt.key
      return h(
        'div',
        {
          class: 'sp-theme-menu-row',
          style: active ? { color: 'var(--sp-accent)', fontWeight: '600' } : undefined,
        },
        [
          h('span', { class: 'sp-choice-icon-slot' }, [renderLanguageOptionIcon(opt.key, 15)]),
          h('span', { class: 'flex-1' }, opt.text),
          active ? renderCheckSvg(14) : null,
        ],
      )
    },
  }))
})

function handleSelectLanguage(key: string | number) {
  if (key === 'auto' || key === 'zh-CN' || key === 'zh-TW' || key === 'en-US')
    appStore.setLanguage(key)
}

function renderNetworkSvg(slot: ActiveLinkSlot, size = 15) {
  const networkPaths = [
    h('rect', { x: '9', y: '3', width: '6', height: '5', rx: '1.2' }),
    h('rect', { x: '3', y: '16', width: '6', height: '5', rx: '1.2' }),
    h('rect', { x: '15', y: '16', width: '6', height: '5', rx: '1.2' }),
    h('path', { d: 'M12 8v4' }),
    h('path', { d: 'M6 16v-2a2 2 0 0 1 2-2h8a2 2 0 0 1 2 2v2' }),
  ]
  const svgNode = h(
    'svg',
    {
      'viewBox': '0 0 24 24',
      'width': size,
      'height': size,
      'fill': 'none',
      'stroke': 'currentColor',
      'stroke-width': '1.85',
      'stroke-linecap': 'round',
      'stroke-linejoin': 'round',
      'style': 'flex-shrink: 0; opacity: 0.88;',
      'aria-hidden': 'true',
    },
    networkPaths,
  )
  if (slot === 0)
    return svgNode
  return h(
    'span',
    { class: 'sp-network-icon-wrap', style: 'flex-shrink: 0;' },
    [
      svgNode,
      h('span', { class: 'sp-network-badge font-mono-tabular' }, String(slot + 1)),
    ],
  )
}

const globalMaxLinkCount = computed(() =>
  Math.max(1, maxLinkCountByType.value.website, maxLinkCountByType.value.webpage),
)
const canSwitchNetwork = computed(() => globalMaxLinkCount.value > 1)

function getLinkSlotLabel(slot: number): string {
  if (slot <= 0)
    return t('panelHome.linkSlotDefault')
  if (slot === 1)
    return t('panelHome.linkSlotSecond')
  if (slot === 2)
    return t('panelHome.linkSlotThird')
  return t('panelHome.linkSlotNth', { index: slot + 1 })
}

const currentNetworkLabel = computed(() => {
  if (activeLinkSlot.value > 0 && activeLinkSlot.value < globalMaxLinkCount.value)
    return getLinkSlotLabel(activeLinkSlot.value)
  return t('panelHome.linkSlotDefault')
})

const currentNetworkTitle = computed(() => t('panelHome.networkPrefix', { mode: currentNetworkLabel.value }))

const networkDropdownOptions = computed(() => {
  const count = globalMaxLinkCount.value
  const itemsList: Array<{ key: number; text: string }> = []
  for (let slot = 0; slot < count; slot++)
    itemsList.push({ key: slot, text: getLinkSlotLabel(slot) })
  return itemsList.map(opt => ({
    key: String(opt.key),
    label: () => {
      const active = activeLinkSlot.value === opt.key
      return h(
        'div',
        {
          class: 'sp-theme-menu-row sp-network-menu-row',
          style: active ? { color: 'var(--sp-accent)', fontWeight: '600' } : undefined,
        },
        [
          renderNetworkSvg(opt.key, 15),
          h('span', { class: 'flex-1' }, opt.text),
          active ? renderCheckSvg(14) : null,
        ],
      )
    },
  }))
})

function handleSelectLinkSlot(key: string | number) {
  const num = Number(key)
  if (!Number.isInteger(num) || num < 0 || num >= globalMaxLinkCount.value)
    return
  activeLinkSlot.value = num
  saveActiveLinkSlot(num)
}

function getItemExtraUrls(item?: Panel.ItemInfo | null): string[] {
  if (!item)
    return []
  const extraUrls: string[] = []
  if (Array.isArray(item.extraLinks)) {
    for (const lk of item.extraLinks) {
      const u = (lk?.url || '').trim()
      if (u)
        extraUrls.push(u)
    }
  }
  else if (item.lanUrl && item.lanUrl.trim()) {
    extraUrls.push(item.lanUrl.trim())
  }
  return extraUrls
}

function computeGroupsMaxLinkCount(groupList: ItemGroup[]): number {
  let maxCount = 1
  for (const g of groupList) {
    for (const item of g.items || []) {
      const baseCount = (item.url || '').trim() ? 1 : 0
      const total = baseCount + getItemExtraUrls(item).length
      if (total > maxCount)
        maxCount = total
    }
  }
  return maxCount
}

function reconcileActiveLinkSlot() {
  if (
    activeLinkSlot.value > 0
    && linkCountProbedByType.value.website
    && linkCountProbedByType.value.webpage
    && activeLinkSlot.value >= globalMaxLinkCount.value
  ) {
    activeLinkSlot.value = 0
    saveActiveLinkSlot(0)
  }
}

async function probeOtherGroupTypeLinkCount(currentType: 'website' | 'webpage') {
  const otherType: 'website' | 'webpage' = currentType === 'website' ? 'webpage' : 'website'
  const seq = ++otherTypeLinkProbeSeq
  try {
    const res = await getListWithGroups<Common.ListResponse<ItemGroup[]>>(otherType)
    if (seq !== otherTypeLinkProbeSeq)
      return
    if (res.code === 0 && Array.isArray(res.data?.list)) {
      maxLinkCountByType.value[otherType] = computeGroupsMaxLinkCount(res.data.list)
      linkCountProbedByType.value[otherType] = true
      reconcileActiveLinkSlot()
    }
  }
  catch {
    // 忽略后台探测失败，保留当前页签统计
  }
}

function updateIsMobile() {
  const nextMobile = window.innerWidth <= 640
  if (isMobile.value && !nextMobile) {
    closeMobileSearch()
    closeMobileTools()
  }
  isMobile.value = nextMobile
}

function openMobileSearch() {
  suppressMobileSearchOutsideClickUntil = 0
  resetMobileSearchOutsideTouch()
  mobileToolsExpanded.value = false
  mobileSearchExpanded.value = true
  nextTick(() => {
    mobileSearchBoxRef.value?.focus?.()
  })
}

function closeMobileSearch() {
  resetMobileSearchOutsideTouch()
  if (!mobileSearchExpanded.value)
    return
  if (document.activeElement instanceof HTMLElement && mobileSearchOverlayRef.value?.contains(document.activeElement))
    document.activeElement.blur()
  mobileSearchExpanded.value = false
  if (currentSearchKeyword.value)
    itemFrontEndSearch('')
}

function openMobileTools() {
  suppressMobileSearchOutsideClickUntil = 0
  resetMobileSearchOutsideTouch()
  if (mobileSearchExpanded.value)
    closeMobileSearch()
  mobileThemeDropdownShow.value = false
  mobileLanguageDropdownShow.value = false
  mobileNetworkDropdownShow.value = false
  mobileToolsExpanded.value = true
}

function closeMobileTools() {
  resetMobileSearchOutsideTouch()
  mobileThemeDropdownShow.value = false
  mobileLanguageDropdownShow.value = false
  mobileNetworkDropdownShow.value = false
  mobileToolsExpanded.value = false
}

function handleMobileThemeDropdownUpdate(show: boolean) {
  mobileThemeDropdownShow.value = show
  if (show) {
    mobileLanguageDropdownShow.value = false
    mobileNetworkDropdownShow.value = false
  }
}

function handleMobileLanguageDropdownUpdate(show: boolean) {
  mobileLanguageDropdownShow.value = show
  if (show) {
    mobileThemeDropdownShow.value = false
    mobileNetworkDropdownShow.value = false
  }
}

function handleMobileNetworkDropdownUpdate(show: boolean) {
  if (show && !canSwitchNetwork.value)
    return
  mobileNetworkDropdownShow.value = show
  if (show) {
    mobileThemeDropdownShow.value = false
    mobileLanguageDropdownShow.value = false
  }
}

function handleOpenSettingsFromToolbar() {
  if (mobileToolsExpanded.value)
    closeMobileTools()
  settingModalShow.value = !settingModalShow.value
}

function handleGoToLoginFromToolbar() {
  if (mobileToolsExpanded.value)
    closeMobileTools()
  router.push('/login')
}

function handleWindowResize() {
  if (resizeRafId !== null)
    return
  resizeRafId = window.requestAnimationFrame(() => {
    resizeRafId = null
    updateIsMobile()
    recalcCatalogDots()
  })
}

function isSameOriginUrl(raw: string): boolean {
  if (raw.startsWith('/'))
    return true
  try {
    return new URL(raw, window.location.origin).origin === window.location.origin
  }
  catch {
    return true
  }
}

function openPage(openMethod: number, url: string, title?: string) {
  const target = (url || '').trim()
  if (!target)
    return
  if (!isSafeNavigationUrl(target)) {
    ms.error(t('common.unsafeUrlBlocked'))
    return
  }
  // 跳转或新开窗口前主动结束 SortableJS 的长按计时/预拖拽态，避免焦点切走丢失 mouseup 导致图标卡在拖拽排序状态
  cancelPendingSortableDrag()
  switch (openMethod) {
    case 1:
      window.location.href = target
      break
    case 2:
      window.open(target, '_blank', 'noopener,noreferrer')
      break
    case 3:
      // 禁止将同源路径嵌入 iframe（防止递归嵌套与同源凭据暴露），自动降级新窗口打开
      if (isSameOriginUrl(target)) {
        window.open(target, '_blank', 'noopener,noreferrer')
        break
      }
      windowShow.value = true
      windowSrc.value = target
      windowTitle.value = title || target
      windowIframeIsLoad.value = true
      break
    default:
      window.open(target, '_blank', 'noopener,noreferrer')
      break
  }
}

function focusMainContent() {
  mainContentRef.value?.focus()
}

function getSafeItemHref(url?: string): string | undefined {
  const target = (url || '').trim()
  if (!target || !isSafeNavigationUrl(target))
    return undefined
  return target
}

function openItemEditModal(item: Panel.ItemInfo) {
  if (!isLoggedIn.value || !item)
    return
  dropdownShow.value = false
  handleEditItem({
    ...item,
    icon: item.icon ? { ...item.icon } : null,
    extraLinks: Array.isArray(item.extraLinks)
      ? item.extraLinks.map(lk => ({ ...lk }))
      : undefined,
  })
}

function handleItemAnchorClick(e: MouseEvent, itemGroupIndex: number, item: Panel.ItemInfo) {
  const activeUrl = resolveItemActiveUrl(item)
  // 允许 Ctrl/Cmd/Shift 组合点击走原生链接新标签页打开（仅当不是拖拽态且 URL 合法时）
  if ((e.metaKey || e.ctrlKey || e.shiftKey) && !isDragging.value && Date.now() >= suppressClickUntil && getSafeItemHref(activeUrl)) {
    clearPendingItemClick()
    return
  }
  e.preventDefault()

  if (dropdownShow.value) {
    clearPendingItemClick()
    dropdownShow.value = false
    return
  }
  if (isDragging.value || Date.now() < suppressClickUntil || !item) {
    clearPendingItemClick()
    return
  }

  // 未登录、移动端或键盘触发（detail === 0）直接立即打开，不等待双击判定
  if (!isLoggedIn.value || isMobile.value || e.detail === 0) {
    clearPendingItemClick()
    handleItemClick(itemGroupIndex, item)
    return
  }

  // 第二次点击交由 dblclick 弹出编辑弹窗，取消挂起的单击跳转
  if (e.detail >= 2) {
    clearPendingItemClick()
    return
  }

  clearPendingItemClick()
  itemClickTimer = setTimeout(() => {
    itemClickTimer = null
    handleItemClick(itemGroupIndex, item)
  }, DBLCLICK_DELAY_MS)
}

function handleItemAnchorDblClick(e: MouseEvent, item: Panel.ItemInfo) {
  if (!isLoggedIn.value || isMobile.value)
    return
  e.preventDefault()
  e.stopPropagation()
  clearPendingItemClick()
  cancelPendingSortableDrag()
  if (isDragging.value || Date.now() < suppressClickUntil || !item)
    return
  window.getSelection?.()?.removeAllRanges?.()
  openItemEditModal(item)
}

function handleItemKeydown(e: KeyboardEvent, itemGroupIndex: number, item: Panel.ItemInfo) {
  if (getSafeItemHref(resolveItemActiveUrl(item)))
    return
  if (e.key === 'Enter' || e.key === ' ') {
    e.preventDefault()
    handleItemClick(itemGroupIndex, item)
  }
}

function handleItemClick(_itemGroupIndex: number, item: Panel.ItemInfo) {
  if (dropdownShow.value) {
    dropdownShow.value = false
    return
  }
  if (isDragging.value || Date.now() < suppressClickUntil || !item)
    return

  openPage(item.openMethod, resolveItemActiveUrl(item), item.title)
}

function resolveItemActiveUrl(item?: Panel.ItemInfo | null): string {
  if (!item)
    return ''
  const defaultUrl = (item.url || '').trim()
  const extraUrls = getItemExtraUrls(item)

  const slot = activeLinkSlot.value
  if (slot > 0)
    return extraUrls[slot - 1] || defaultUrl
  return defaultUrl || extraUrls[0] || ''
}

interface ResolvedItemLink {
  key: string
  label: string
  url: string
}

function getItemLinks(item?: Panel.ItemInfo | null): ResolvedItemLink[] {
  if (!item)
    return []

  const extras: Panel.ItemExtraLink[] = []
  if (Array.isArray(item.extraLinks)) {
    for (const lk of item.extraLinks) {
      const u = (lk?.url || '').trim()
      if (u)
        extras.push({ title: (lk?.title || '').trim(), url: u })
    }
  }
  else if (item.lanUrl && item.lanUrl.trim()) {
    extras.push({ title: t('panelHome.lanLink'), url: item.lanUrl.trim() })
  }

  const list: ResolvedItemLink[] = []
  const mainUrl = (item.url || '').trim()
  const mainUrlTitle = (item.urlTitle || '').trim()
  if (mainUrl) {
    list.push({
      key: 'link:0',
      label: mainUrlTitle || t('panelHome.defaultLink'),
      url: mainUrl,
    })
  }

  extras.forEach((lk, idx) => {
    list.push({
      key: `link:${list.length}`,
      label: lk.title || t('panelHome.linkIndex', { index: idx + 2 }),
      url: lk.url,
    })
  })

  return list
}

function handleWindowIframeLoad() {
  windowIframeIsLoad.value = false
}

async function getList(): Promise<boolean> {
  const seq = ++loadSeq
  const reqType = currentGroupType.value
  isLoading.value = true
  try {
    const res = await getListWithGroups<Common.ListResponse<ItemGroup[]>>(reqType)
    if (seq !== loadSeq || reqType !== currentGroupType.value)
      return false
    if (res.code === 0 && res.data?.list) {
      items.value = res.data.list.map(g => ({
        ...g,
        items: Array.isArray(g.items) ? g.items : [],
      }))
      maxLinkCountByType.value[reqType] = computeGroupsMaxLinkCount(items.value)
      linkCountProbedByType.value[reqType] = true
      reconcileActiveLinkSlot()
      if (!linkCountProbedByType.value[reqType === 'website' ? 'webpage' : 'website'])
        probeOtherGroupTypeLinkCount(reqType)
      if (editingGroupId.value !== null && !items.value.some(g => Number(g.id) === editingGroupId.value)) {
        editingGroupId.value = null
        editingGroupTitle.value = ''
      }
      saveSkeletonLayoutHint(reqType, items.value)
      groupRefs.value = {}
      refreshFilteredView()
      nextTick(() => recalcCatalogDots())
      return true
    }
    if (res.msg)
      ms.error(res.msg)
    return false
  }
  catch {
    if (seq === loadSeq)
      ms.error(t('common.networkError'))
    return false
  }
  finally {
    if (seq === loadSeq)
      isLoading.value = false
  }
}

let isMovingItem = false

async function handleMoveItemToGroup(item: Panel.ItemInfo, targetGroupId: number) {
  const itemId = item.id as number
  const sourceGroupId = item.itemIconGroupId as number
  if (!itemId || !targetGroupId || sourceGroupId === targetGroupId || isMovingItem || isSavingSort.value)
    return

  const sourceGroup = items.value.find(g => (g.id as number) === sourceGroupId)
  const targetGroup = items.value.find(g => (g.id as number) === targetGroupId)
  if (!sourceGroup?.items || !targetGroup)
    return

  const srcIdx = sourceGroup.items.findIndex(it => (it.id as number) === itemId)
  if (srcIdx < 0)
    return

  isMovingItem = true
  isSavingSort.value = true
  const prevSourceItems = sourceGroup.items.map(it => ({ ...it }))
  const prevTargetItems = (targetGroup.items || []).map(it => ({ ...it }))
  const movedItem = sourceGroup.items[srcIdx]

  try {
    sourceGroup.items.splice(srcIdx, 1)
    if (!targetGroup.items)
      targetGroup.items = []
    movedItem.itemIconGroupId = targetGroupId
    if (currentGroupType.value === 'webpage') {
      targetGroup.items.unshift(movedItem)
      sortWebpageItemsInGroup(targetGroup)
    }
    else {
      targetGroup.items.push(movedItem)
    }

    const ok = await persistGroupsSortBatch([targetGroup, sourceGroup])
    if (!ok) {
      sourceGroup.items = prevSourceItems
      targetGroup.items = prevTargetItems
      refreshFilteredView()
      return
    }

    refreshFilteredView()
    if (isGroupCollapsed(targetGroupId))
      setGroupCollapsed(targetGroupId, false)
    nextTick(() => recalcCatalogDots())
    ms.success(t('panelHome.movedToGroup', { name: targetGroup.title || '' }))
  }
  catch {
    sourceGroup.items = prevSourceItems
    targetGroup.items = prevTargetItems
    refreshFilteredView()
    ms.error(t('common.saveFail'))
  }
  finally {
    isMovingItem = false
    isSavingSort.value = false
  }
}

function handleRightMenuSelect(key: string | number) {
  dropdownShow.value = false
  const selected = currentRightSelectItem.value
  if (!selected)
    return

  const keyStr = String(key)
  if (keyStr.startsWith('link:')) {
    const matched = getItemLinks(selected).find(lk => lk.key === keyStr)
    if (matched?.url) {
      if (isSafeNavigationUrl(matched.url))
        window.open(matched.url, '_blank', 'noopener,noreferrer')
      else
        ms.error(t('common.unsafeUrlBlocked'))
    }
    return
  }

  if (keyStr.startsWith('move:')) {
    const targetGroupId = Number(keyStr.slice(5))
    if (targetGroupId > 0)
      handleMoveItemToGroup(selected, targetGroupId)
    return
  }

  switch (keyStr) {
    case 'edit':
      openItemEditModal(selected)
      break
    case 'delete':
      dialog.warning({
        title: t('common.warning'),
        content: t('common.deleteConfirmByName', { name: selected.title }),
        positiveText: t('common.confirm'),
        negativeText: t('common.cancel'),
        transformOrigin: 'center',
        onPositiveClick: () => {
          const itemId = selected.id as number
          const groupId = selected.itemIconGroupId as number
          deletes([itemId]).then(({ code, msg }) => {
            if (code === 0) {
              ms.success(t('common.deleteSuccess'))
              removeItemLocal(itemId, groupId)
              refreshFilteredView()
              nextTick(() => recalcCatalogDots())
            }
            else {
              ms.error(`${t('common.deleteFail')}: ${msg}`)
            }
          })
        },
      })
      break
    default:
      break
  }
}

function sortWebpageItemsInGroup(group: ItemGroup) {
  if (!group.items)
    return

  group.items.sort((a: Panel.ItemInfo, b: Panel.ItemInfo) => {
    const ap = a?.pinned ? 1 : 0
    const bp = b?.pinned ? 1 : 0
    if (bp !== ap)
      return bp - ap

    const at = a?.createTime ? new Date(a.createTime).getTime() : 0
    const bt = b?.createTime ? new Date(b.createTime).getTime() : 0
    if (bt !== at)
      return bt - at

    return (b?.id ?? 0) - (a?.id ?? 0)
  })
}

function updatePinnedLocal(itemId: number, groupId: number, pinned: boolean) {
  const group = items.value.find(g => (g.id as number) === groupId)
  if (!group?.items)
    return
  const target = group.items.find(it => (it.id as number) === itemId)
  if (!target)
    return
  target.pinned = pinned
  sortWebpageItemsInGroup(group)
}

function quickTogglePinWebpage(item: Panel.ItemInfo) {
  if (!isLoggedIn.value)
    return
  const itemId = item.id as number
  const groupId = item.itemIconGroupId as number
  const nextPinned = !item.pinned

  updatePinnedLocal(itemId, groupId, nextPinned)
  refreshFilteredView()

  edit({ ...item, pinned: nextPinned }).then(({ code, msg }) => {
    if (code === 0) {
      ms.success(nextPinned ? t('common.pinnedSuccess') : t('common.unpinnedSuccess'))
      return
    }
    updatePinnedLocal(itemId, groupId, !nextPinned)
    refreshFilteredView()
    ms.error(`${t('common.failed')}: ${msg}`)
  }).catch((e) => {
    updatePinnedLocal(itemId, groupId, !nextPinned)
    refreshFilteredView()
    ms.error(`${t('common.failed')}: ${e?.message ?? e}`)
  })
}

function quickEditWebpage(item: Panel.ItemInfo) {
  openItemEditModal(item)
}

function quickDeleteWebpage(item: Panel.ItemInfo) {
  if (!isLoggedIn.value)
    return
  const itemId = item.id as number
  const groupId = item.itemIconGroupId as number

  dialog.warning({
    title: t('common.warning'),
    content: t('common.deleteConfirmByName', { name: item.title }),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    transformOrigin: 'center',
    onPositiveClick: () => {
      deletes([itemId]).then(({ code, msg }) => {
        if (code === 0) {
          ms.success(t('common.deleteSuccess'))
          removeItemLocal(itemId, groupId)
          refreshFilteredView()
          nextTick(() => recalcCatalogDots())
        }
        else {
          ms.error(`${t('common.deleteFail')}: ${msg}`)
        }
      })
    },
  })
}

async function copyUrlToClipboard(url: string) {
  const ok = await copyToClipboard(url)
  if (ok)
    ms.success(t('common.copySuccess'))
  else
    ms.error(t('common.copyFailManual'))
}

function handleContextMenu(e: MouseEvent, _itemGroupIndex: number, item: Panel.ItemInfo) {
  clearPendingItemClick()
  if (isDragging.value)
    return
  e.preventDefault()
  // 移动端统一由 420ms 触摸长按接管二级菜单，拦截 Android 500ms 系统 contextmenu 防止重开/闪烁
  if (isMobile.value || touchLongPressTriggered || Date.now() < suppressOutsideCloseUntil)
    return
  currentRightSelectItem.value = item
  dropdownShow.value = false
  nextTick().then(() => {
    dropdownShow.value = true
    dropdownMenuX.value = e.clientX
    dropdownMenuY.value = e.clientY
  })
}

function onClickoutside() {
  if (touchLongPressTriggered || Date.now() < suppressOutsideCloseUntil)
    return
  if (dropdownShow.value) {
    dropdownShow.value = false
    // 点击菜单外部（空白或其它图标）仅关闭弹窗菜单，阻止该次点击透传触发底层链接或按钮
    const until = Date.now() + 500
    suppressClickUntil = until
    suppressOutsideClickUntil = until
  }
}

function upsertItemLocal(saved: Panel.ItemInfo) {
  const targetGroupId = saved?.itemIconGroupId as number
  if (!targetGroupId)
    return

  // 若跨分组修改，先从其他分组中清除旧记录
  if (saved.id) {
    for (const g of items.value) {
      if (g.id !== targetGroupId && g.items) {
        const oldIdx = g.items.findIndex(it => it.id === saved.id)
        if (oldIdx >= 0)
          g.items.splice(oldIdx, 1)
      }
    }
  }

  const group = items.value.find(g => (g.id as number) === targetGroupId)
  if (!group) {
    // 若移到了另一个不在当前视图里的分组，整表同步一次
    getList()
    return
  }

  if (!group.items)
    group.items = []

  const idx = group.items.findIndex(it => (it.id as number) === (saved.id as number))
  if (idx >= 0) {
    group.items.splice(idx, 1, { ...group.items[idx], ...saved })
  }
  else {
    if (currentGroupType.value === 'webpage')
      group.items.unshift(saved)
    else
      group.items.push(saved)
  }

  if (currentGroupType.value === 'webpage')
    sortWebpageItemsInGroup(group)
}

function removeItemLocal(itemId: number, groupId: number) {
  const group = items.value.find(g => (g.id as number) === groupId)
  if (!group?.items)
    return
  const idx = group.items.findIndex(it => (it.id as number) === itemId)
  if (idx >= 0)
    group.items.splice(idx, 1)
}

function refreshFilteredView() {
  const keyword = currentSearchKeyword.value.trim().toLowerCase()
  if (keyword !== '' && panelState.panelConfig.searchBoxSearchIcon) {
    const filtered: ItemGroup[] = []
    for (const group of items.value) {
      const matched = group.items?.filter(item =>
        (item.title || '').toLowerCase().includes(keyword)
        || (item.url || '').toLowerCase().includes(keyword)
        || (item.description || '').toLowerCase().includes(keyword)
        || (item.note || '').toLowerCase().includes(keyword),
      )
      if (matched && matched.length > 0)
        filtered.push({ ...group, items: matched })
    }
    filterItems.value = filtered
  }
  else {
    filterItems.value = items.value
  }
}

function handleEditSuccess(item: Panel.ItemInfo) {
  upsertItemLocal(item)
  if (item.itemIconGroupId && isGroupCollapsed(item.itemIconGroupId))
    setGroupCollapsed(item.itemIconGroupId, false)
  refreshFilteredView()
  nextTick(() => recalcCatalogDots())
}

function setSortingCursor(active: boolean) {
  if (typeof document === 'undefined')
    return
  document.body.classList.toggle('sp-is-sorting', active)
}

function handleDragChoose() {
  clearPendingItemClick()
  // 若鼠标已松开或页面已失焦/隐藏（例如新开窗口抢占焦点导致丢 mouseup），立即中止幽灵拖拽态
  if (!isPrimaryPointerDown || (typeof document !== 'undefined' && (document.hidden || !document.hasFocus()))) {
    dragChosenActive = false
    dragStartedDuringChoose = false
    cancelPendingSortableDrag()
    return
  }
  dragChosenActive = true
  dragStartedDuringChoose = false
  setSortingCursor(true)
}

function handleDragUnchoose() {
  setSortingCursor(false)
  // 仅当确实长按满 350ms 触发过 choose 且未进入 start 拖拽时，短时拦截紧随其后的合成 click；
  // 普通短按点击松手时 SortableJS 也会派发 unchoose，此时 dragChosenActive 为 false，绝不拦截正常点击。
  if (dragChosenActive && !dragStartedDuringChoose)
    suppressClickUntil = Math.max(suppressClickUntil, Date.now() + 260)
  dragChosenActive = false
  dragStartedDuringChoose = false
}

function handleDragStart() {
  clearPendingItemClick()
  dragStartedDuringChoose = true
  dragSnapshot = items.value.map(g => ({
    id: g.id,
    items: (g.items || []).map(it => ({ ...it })),
  }))
  if (dragResetTimer) {
    clearTimeout(dragResetTimer)
    dragResetTimer = null
  }
  dropdownShow.value = false
  isDragging.value = true
  setSortingCursor(true)
}

function restoreDragSnapshot() {
  if (!dragSnapshot)
    return
  const map = new Map<number, Panel.ItemInfo[]>()
  for (const snap of dragSnapshot) {
    if (snap.id)
      map.set(Number(snap.id), snap.items.map(it => ({ ...it })))
  }
  for (const g of items.value) {
    const oldList = g.id ? map.get(Number(g.id)) : undefined
    if (oldList)
      g.items = oldList
  }
  refreshFilteredView()
}

async function persistGroupsSortBatch(groups: ItemGroup[]): Promise<boolean> {
  const payload: Panel.ItemIconSortRequest[] = []
  const effectiveGroups: ItemGroup[] = []
  for (const group of groups) {
    if (!group.id)
      continue
    const list = group.items || []
    const sortItems: Common.SortItemRequest[] = list
      .filter(el => Boolean(el.id))
      .map((el, i) => ({
        id: el.id as number,
        sort: i + 1,
      }))
    if (sortItems.length === 0)
      continue
    payload.push({
      itemIconGroupId: group.id as number,
      sortItems,
    })
    effectiveGroups.push(group)
  }
  if (payload.length === 0)
    return true

  const { code, msg } = await saveSortBatch(payload)
  if (code !== 0) {
    ms.error(`${t('common.saveFail')}: ${msg || ''}`)
    return false
  }
  for (const group of effectiveGroups) {
    const list = group.items || []
    list.forEach((it, i) => {
      it.itemIconGroupId = group.id as number
      it.sort = i + 1
    })
  }
  return true
}

async function handleDragEnd(evt: any) {
  setSortingCursor(false)
  if (dragResetTimer)
    clearTimeout(dragResetTimer)
  dragResetTimer = setTimeout(() => {
    isDragging.value = false
    dragResetTimer = null
  }, 140)

  if (!isLoggedIn.value || isSearching.value || isSavingSort.value) {
    dragSnapshot = null
    return
  }

  await nextTick()

  const fromGroupId = Number(evt?.from?.dataset?.groupId || 0)
  const toGroupId = Number(evt?.to?.dataset?.groupId || 0)
  if (!toGroupId) {
    dragSnapshot = null
    return
  }

  const isCrossGroup = fromGroupId > 0 && fromGroupId !== toGroupId
  if (!isCrossGroup && evt?.oldIndex === evt?.newIndex) {
    dragSnapshot = null
    return
  }

  const toGroup = items.value.find(g => Number(g.id) === toGroupId)
  const fromGroup = isCrossGroup ? items.value.find(g => Number(g.id) === fromGroupId) : undefined
  if (!toGroup) {
    dragSnapshot = null
    return
  }

  isSavingSort.value = true
  try {
    // 单事务原子提交同组重排或跨组移动，杜绝两步请求导致的半提交数据撕裂
    const targetGroups = fromGroup ? [toGroup, fromGroup] : [toGroup]
    const ok = await persistGroupsSortBatch(targetGroups)
    if (!ok) {
      restoreDragSnapshot()
      return
    }
    if (fromGroup)
      ms.success(t('panelHome.movedToGroup', { name: toGroup.title || '' }))
    else
      ms.success(t('common.saveSuccess'))
    nextTick(() => recalcCatalogDots())
  }
  catch {
    restoreDragSnapshot()
    ms.error(t('common.saveFail'))
  }
  finally {
    isSavingSort.value = false
    dragSnapshot = null
  }
}

const dropdownMenuOptions = computed<DropdownOption[]>(() => {
  const options: DropdownOption[] = []
  const selected = currentRightSelectItem.value

  const renderIconLabel = (label: string, iconName: string, danger = false) =>
    h(
      'div',
      {
        class: 'flex items-center gap-2',
        style: danger ? { color: 'var(--sp-crimson)' } : undefined,
      },
      [
        h(SvgIcon, { icon: iconName, style: 'font-size: 15px; opacity: 0.8; flex-shrink: 0;' }),
        h('span', null, label),
      ],
    )

  const renderGroupMoveOption = (title: string) =>
    h(
      'div',
      {
        class: 'sp-menu-group-row',
        title,
      },
      [
        h(SvgIcon, { icon: 'lucide:folder', style: 'font-size: 15px; opacity: 0.8; flex-shrink: 0;' }),
        h('span', { class: 'sp-menu-group-text' }, title),
      ],
    )

  const renderLinkOption = (link: ResolvedItemLink) =>
    h(
      'div',
      {
        class: 'sp-menu-link-row',
        title: link.url,
      },
      [
        h(SvgIcon, { icon: 'lucide:external-link', style: 'font-size: 15px; opacity: 0.8; flex-shrink: 0;' }),
        h('span', { class: 'sp-menu-link-text' }, link.label),
        h(
          'button',
          {
            type: 'button',
            class: 'sp-menu-copy-btn',
            title: t('panelHome.copyLinkTitle', { url: link.url }),
            onClick: (e: MouseEvent) => {
              e.stopPropagation()
              copyUrlToClipboard(link.url)
              dropdownShow.value = false
            },
          },
          [h(SvgIcon, { icon: 'lucide:copy', style: 'font-size: 14px;' })],
        ),
      ],
    )

  const links = getItemLinks(selected)
  for (const link of links) {
    options.push({
      label: () => renderLinkOption(link),
      key: link.key,
      props: { class: 'sp-menu-link-option' },
    })
  }

  if (isLoggedIn.value) {
    if (links.length > 0)
      options.push({ type: 'divider', key: 'div-actions' })

    const otherGroups = items.value.filter(g => g.id && (g.id as number) !== (selected?.itemIconGroupId as number))
    const moveChildren: DropdownOption[] = otherGroups.length > 0
      ? otherGroups.map(g => ({
        key: `move:${g.id}`,
        label: () => renderGroupMoveOption(g.title || ''),
      }))
      : [{
          key: 'move-empty',
          label: t('panelHome.noOtherGroup'),
          disabled: true,
        }]

    options.push(
      {
        label: () => renderIconLabel(t('panelHome.moveTo'), 'lucide:folder-input'),
        key: 'move-to',
        children: moveChildren,
      },
      { label: () => renderIconLabel(t('common.edit'), 'lucide:square-pen'), key: 'edit' },
      { label: () => renderIconLabel(t('common.delete'), 'lucide:trash-2', true), key: 'delete' },
    )
  }

  return options
})

function getDropdownMenuProps(option: DropdownOption | undefined) {
  if (option?.key === 'move-to')
    return { class: 'sp-move-submenu' }
  return {}
}

function itemFrontEndSearch(keyword?: string) {
  currentSearchKeyword.value = keyword ?? ''
  refreshFilteredView()
  nextTick(() => recalcCatalogDots())
}

function prefersReducedMotion(): boolean {
  return typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

function isGroupCollapsed(groupId?: number): boolean {
  if (!groupId || isSearching.value)
    return false
  return Boolean(collapsedGroupMap.value[groupId])
}

function setGroupCollapsed(groupId: number, collapsed: boolean) {
  const next = { ...collapsedGroupMap.value }
  if (collapsed)
    next[groupId] = true
  else
    delete next[groupId]
  collapsedGroupMap.value = next
  saveCollapsedGroupMap(next)
  nextTick(() => recalcCatalogDots())
}

function handleToggleAllGroupsCollapsed() {
  if (!hasToggleableGroups.value)
    return
  const nextCollapsed = !allGroupsCollapsed.value
  const nextMap = { ...collapsedGroupMap.value }
  for (const g of items.value) {
    if (!g.id)
      continue
    if (nextCollapsed)
      nextMap[g.id as number] = true
    else
      delete nextMap[g.id as number]
  }
  collapsedGroupMap.value = nextMap
  saveCollapsedGroupMap(nextMap)
  nextTick(() => recalcCatalogDots())
}

function handleGroupHeaderClick(group: ItemGroup) {
  clearPendingGroupTitleClick()
  if (!group.id)
    return
  if (isGroupDragging.value || Date.now() < suppressGroupToggleUntil)
    return
  if (editingGroupId.value === group.id)
    return
  setGroupCollapsed(group.id as number, !isGroupCollapsed(group.id))
}

function handleGroupTitleTriggerClick(e: MouseEvent, group: ItemGroup) {
  if (!group.id || editingGroupId.value === group.id)
    return
  if (isGroupDragging.value || Date.now() < suppressGroupToggleUntil) {
    clearPendingGroupTitleClick()
    return
  }
  if (!isLoggedIn.value || isMobile.value || e.detail === 0) {
    handleGroupHeaderClick(group)
    return
  }
  if (e.detail >= 2) {
    clearPendingGroupTitleClick()
    return
  }
  clearPendingGroupTitleClick()
  groupTitleClickTimer = setTimeout(() => {
    groupTitleClickTimer = null
    handleGroupHeaderClick(group)
  }, DBLCLICK_DELAY_MS)
}

function handleGroupTitleDblClick(e: MouseEvent, group: ItemGroup) {
  clearPendingGroupTitleClick()
  if (!isLoggedIn.value || isMobile.value || isGroupDragging.value || !group.id || editingGroupId.value === group.id)
    return
  e.preventDefault()
  e.stopPropagation()
  startEditGroupTitle(group)
}

function setGroupTitleInputRef(el: unknown) {
  groupTitleInputRef.value = (el as HTMLInputElement | null) ?? null
}

function startEditGroupTitle(group: ItemGroup) {
  clearPendingGroupTitleClick()
  if (!isLoggedIn.value || !group.id || isSavingGroupTitle.value)
    return
  editingGroupId.value = group.id as number
  editingGroupTitle.value = group.title || ''
  groupTitleError.value = ''
  suppressBlurCommit = false
  nextTick(() => {
    const inputEl = groupTitleInputRef.value
    if (inputEl) {
      inputEl.focus()
      const len = inputEl.value.length
      inputEl.setSelectionRange(len, len)
    }
  })
}

function cancelEditGroupTitle() {
  suppressBlurCommit = true
  suppressGroupToggleUntil = Math.max(suppressGroupToggleUntil, Date.now() + 220)
  editingGroupId.value = null
  editingGroupTitle.value = ''
  groupTitleError.value = ''
}

async function commitEditGroupTitle(group: ItemGroup, fromBlur = false) {
  const groupId = group.id as number
  if (!groupId || editingGroupId.value !== groupId || isSavingGroupTitle.value)
    return
  if (fromBlur && suppressBlurCommit) {
    suppressBlurCommit = false
    return
  }

  const trimmed = editingGroupTitle.value.trim()
  const originalTitle = (group.title || '').trim()

  if (!trimmed) {
    if (fromBlur) {
      cancelEditGroupTitle()
      return
    }
    groupTitleError.value = t('panelHome.groupNameEmpty')
    ms.warning(groupTitleError.value)
    nextTick(() => groupTitleInputRef.value?.focus())
    return
  }

  if (trimmed === originalTitle) {
    cancelEditGroupTitle()
    return
  }

  groupTitleError.value = ''
  suppressBlurCommit = true
  isSavingGroupTitle.value = true
  try {
    const res = await editGroupApi({
      id: groupId,
      title: trimmed,
      icon: group.icon,
      description: group.description,
      sort: group.sort,
      groupType: group.groupType || currentGroupType.value,
      isPrivate: Boolean(group.isPrivate),
    })
    if (res.code !== 0) {
      groupTitleError.value = res.msg || t('common.saveFail')
      ms.error(groupTitleError.value)
      suppressBlurCommit = false
      nextTick(() => groupTitleInputRef.value?.focus())
      return
    }
    const target = items.value.find(g => Number(g.id) === groupId)
    if (target)
      target.title = trimmed
    group.title = trimmed
    if (isSearching.value)
      refreshFilteredView()
    editingGroupId.value = null
    editingGroupTitle.value = ''
    groupTitleError.value = ''
    ms.success(t('common.saveSuccess'))
  }
  catch {
    ms.error(t('common.networkError'))
    suppressBlurCommit = false
    nextTick(() => groupTitleInputRef.value?.focus())
  }
  finally {
    isSavingGroupTitle.value = false
  }
}

function handleGroupTitleKeydown(e: KeyboardEvent, group: ItemGroup) {
  if (e.key === 'Enter') {
    if (isImeComposing(e))
      return
    e.preventDefault()
    e.stopPropagation()
    commitEditGroupTitle(group, false)
  }
  else if (e.key === 'Escape') {
    e.preventDefault()
    e.stopPropagation()
    cancelEditGroupTitle()
  }
}

function handleGroupTitleBlur(group: ItemGroup) {
  suppressGroupToggleUntil = Math.max(suppressGroupToggleUntil, Date.now() + 240)
  commitEditGroupTitle(group, true)
}

function setBrandTitleInputRef(el: unknown) {
  brandTitleInputRef.value = (el as HTMLInputElement | null) ?? null
}

function handleBrandTitleMouseDown(e: MouseEvent) {
  if (isLoggedIn.value && e.button === 0 && e.detail >= 2)
    e.preventDefault()
}

function startEditBrandTitle() {
  if (!isLoggedIn.value || isSavingBrandTitle.value || isEditingBrandTitle.value)
    return
  window.getSelection()?.removeAllRanges()
  isEditingBrandTitle.value = true
  editingBrandTitle.value = panelState.panelConfig.logoText || 'AnGe-Panel'
  brandTitleError.value = ''
  suppressBrandBlurCommit = false
  nextTick(() => {
    const inputEl = brandTitleInputRef.value
    if (inputEl) {
      inputEl.focus()
      const len = inputEl.value.length
      inputEl.setSelectionRange(len, len)
    }
  })
}

function cancelEditBrandTitle() {
  suppressBrandBlurCommit = true
  isEditingBrandTitle.value = false
  editingBrandTitle.value = ''
  brandTitleError.value = ''
}

async function commitEditBrandTitle(fromBlur = false) {
  if (!isEditingBrandTitle.value || isSavingBrandTitle.value)
    return
  if (fromBlur && suppressBrandBlurCommit) {
    suppressBrandBlurCommit = false
    return
  }

  const trimmed = editingBrandTitle.value.trim()
  const originalTitle = (panelState.panelConfig.logoText || 'AnGe-Panel').trim()

  if (!trimmed) {
    if (fromBlur) {
      cancelEditBrandTitle()
      return
    }
    brandTitleError.value = t('form.brandTitleRequired')
    ms.warning(brandTitleError.value)
    nextTick(() => brandTitleInputRef.value?.focus())
    return
  }

  if (trimmed === originalTitle) {
    cancelEditBrandTitle()
    return
  }

  brandTitleError.value = ''
  suppressBrandBlurCommit = true
  isSavingBrandTitle.value = true
  const prevTitle = panelState.panelConfig.logoText
  panelState.panelConfig.logoText = trimmed
  panelState.recordState()
  setTitle(trimmed)

  try {
    const { ok, msg } = await panelState.savePanelConfigToCloud()
    if (!ok) {
      panelState.panelConfig.logoText = prevTitle
      panelState.recordState()
      setTitle(prevTitle || 'AnGe-Panel')
      brandTitleError.value = msg || t('common.saveFail')
      ms.error(brandTitleError.value)
      suppressBrandBlurCommit = false
      nextTick(() => brandTitleInputRef.value?.focus())
      return
    }
    isEditingBrandTitle.value = false
    editingBrandTitle.value = ''
    brandTitleError.value = ''
    ms.success(t('common.saveSuccess'))
  }
  catch {
    panelState.panelConfig.logoText = prevTitle
    panelState.recordState()
    setTitle(prevTitle || 'AnGe-Panel')
    ms.error(t('common.networkError'))
    suppressBrandBlurCommit = false
    nextTick(() => brandTitleInputRef.value?.focus())
  }
  finally {
    isSavingBrandTitle.value = false
  }
}

function handleBrandTitleKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter') {
    if (isImeComposing(e))
      return
    e.preventDefault()
    e.stopPropagation()
    commitEditBrandTitle(false)
  }
  else if (e.key === 'Escape') {
    e.preventDefault()
    e.stopPropagation()
    cancelEditBrandTitle()
  }
}

function handleBrandTitleBlur() {
  commitEditBrandTitle(true)
}

function handleGroupDragStart() {
  clearPendingGroupTitleClick()
  dropdownShow.value = false
  groupDragSnapshot = items.value.slice()
  isGroupDragging.value = true
  setSortingCursor(true)
}

function handleGroupDragEnd() {
  setSortingCursor(false)
  isGroupDragging.value = false
  groupDragSnapshot = null
  suppressGroupToggleUntil = Math.max(suppressGroupToggleUntil, Date.now() + 260)
}

async function handleGroupDragUpdate(evt: any) {
  const reqSeq = ++groupSortSeq
  const reqType = currentGroupType.value
  const snapshot = groupDragSnapshot
  groupDragSnapshot = null

  await nextTick()
  if (reqSeq !== groupSortSeq || reqType !== currentGroupType.value)
    return
  if (!isLoggedIn.value || isSearching.value)
    return
  if (typeof evt?.oldIndex === 'number' && typeof evt?.newIndex === 'number' && evt.oldIndex === evt.newIndex)
    return

  const saveItems: Common.SortItemRequest[] = items.value
    .filter(el => typeof el.id === 'number')
    .map((el, i) => ({
      id: el.id as number,
      sort: i + 1,
    }))
  if (saveItems.length === 0)
    return

  isSavingGroupSort.value = true
  try {
    const { code, msg } = await saveGroupSortApi(saveItems)
    if (reqSeq !== groupSortSeq || reqType !== currentGroupType.value)
      return
    if (code === 0) {
      items.value.forEach((g, i) => {
        g.sort = i + 1
      })
      saveSkeletonLayoutHint(reqType, items.value)
      nextTick(() => recalcCatalogDots())
      ms.success(t('common.saveSuccess'))
    }
    else {
      if (snapshot) {
        items.value = snapshot
        refreshFilteredView()
        nextTick(() => recalcCatalogDots())
      }
      ms.error(`${t('common.saveFail')}: ${msg || ''}`)
    }
  }
  catch {
    if (reqSeq !== groupSortSeq || reqType !== currentGroupType.value)
      return
    if (snapshot) {
      items.value = snapshot
      refreshFilteredView()
      nextTick(() => recalcCatalogDots())
    }
    ms.error(t('common.networkError'))
  }
  finally {
    if (reqSeq === groupSortSeq)
      isSavingGroupSort.value = false
  }
}

function clearCollapseWatcher(el: HTMLElement) {
  const cleanup = collapseCleanupMap.get(el)
  if (cleanup) {
    cleanup()
    collapseCleanupMap.delete(el)
  }
}

function resetCollapseTransitionStyles(el: HTMLElement) {
  clearCollapseWatcher(el)
  el.style.height = ''
  el.style.opacity = ''
  el.style.transition = ''
  el.style.clipPath = ''
  el.style.willChange = ''
}

function finishCollapseTransition(el: HTMLElement, done: () => void, fallbackMs: number) {
  clearCollapseWatcher(el)
  let finished = false
  let timer: ReturnType<typeof setTimeout> | null = null

  const onEnd = (e: TransitionEvent) => {
    if (e.target === el && e.propertyName === 'height')
      complete()
  }

  function complete() {
    if (finished)
      return
    finished = true
    el.removeEventListener('transitionend', onEnd)
    if (timer !== null) {
      clearTimeout(timer)
      activeCollapseTimers.delete(timer)
      timer = null
    }
    collapseCleanupMap.delete(el)
    done()
  }

  el.addEventListener('transitionend', onEnd)
  timer = setTimeout(complete, fallbackMs)
  activeCollapseTimers.add(timer)
  collapseCleanupMap.set(el, () => {
    finished = true
    el.removeEventListener('transitionend', onEnd)
    if (timer !== null) {
      clearTimeout(timer)
      activeCollapseTimers.delete(timer)
      timer = null
    }
  })
}

function onGroupCollapseBeforeEnter(el: Element) {
  const target = el as HTMLElement
  clearCollapseWatcher(target)
  if (prefersReducedMotion())
    return
  target.style.height = '0px'
  target.style.opacity = '0'
  target.style.clipPath = 'inset(0 -32px 0 -32px)'
  target.style.willChange = 'height, opacity'
}

function onGroupCollapseEnter(el: Element, done: () => void) {
  const target = el as HTMLElement
  if (prefersReducedMotion()) {
    done()
    return
  }
  const endHeight = target.scrollHeight
  // 触发一次强制回流使初始高度 0 生效，确保展开过渡流畅
  target.getBoundingClientRect()
  target.style.transition = 'height 220ms cubic-bezier(0.16, 1, 0.3, 1), opacity 180ms cubic-bezier(0.16, 1, 0.3, 1)'
  target.style.height = `${endHeight}px`
  target.style.opacity = '1'
  finishCollapseTransition(target, done, 260)
}

function onGroupCollapseAfterEnter(el: Element) {
  resetCollapseTransitionStyles(el as HTMLElement)
  nextTick(() => recalcCatalogDots())
}

function onGroupCollapseBeforeLeave(el: Element) {
  const target = el as HTMLElement
  clearCollapseWatcher(target)
  if (prefersReducedMotion())
    return
  target.style.height = `${target.scrollHeight}px`
  target.style.opacity = '1'
  target.style.clipPath = 'inset(0 -32px 0 -32px)'
  target.style.willChange = 'height, opacity'
}

function onGroupCollapseLeave(el: Element, done: () => void) {
  const target = el as HTMLElement
  if (prefersReducedMotion()) {
    done()
    return
  }
  // 触发一次强制回流使起始高度生效，确保收缩过渡流畅
  target.getBoundingClientRect()
  target.style.transition = 'height 200ms cubic-bezier(0.16, 1, 0.3, 1), opacity 140ms cubic-bezier(0.16, 1, 0.3, 1)'
  target.style.height = '0px'
  target.style.opacity = '0'
  finishCollapseTransition(target, done, 240)
}

function onGroupCollapseAfterLeave(el: Element) {
  resetCollapseTransitionStyles(el as HTMLElement)
  nextTick(() => recalcCatalogDots())
}

function handleEditItem(item: Panel.ItemInfo) {
  editItemInfoData.value = item
  editItemInfoShow.value = true
  currentAddItemIconGroupId.value = undefined
}

function handleAddItem(itemIconGroupId?: number) {
  if (!isLoggedIn.value)
    return
  editItemInfoData.value = null
  editItemInfoShow.value = true
  currentAddItemIconGroupId.value = itemIconGroupId
}

function handleSwitchGroupType(groupType: 'website' | 'webpage') {
  if (currentGroupType.value === groupType)
    return
  clearPendingGroupTitleClick()
  clearPendingItemClick()
  if (editingGroupId.value !== null)
    cancelEditGroupTitle()
  currentGroupType.value = groupType
  items.value = []
  filterItems.value = []
  groupRefs.value = {}
  groupDotMap.value = {}
  try {
    window.localStorage.setItem(GROUP_TYPE_STORAGE_KEY, groupType)
  }
  catch {
    // ignore storage errors
  }
  getList()
}

function handleTabKeyDown(e: KeyboardEvent) {
  let targetType: 'website' | 'webpage' | null = null
  if (e.key === 'ArrowRight' || e.key === 'ArrowLeft')
    targetType = currentGroupType.value === 'website' ? 'webpage' : 'website'
  else if (e.key === 'Home')
    targetType = 'website'
  else if (e.key === 'End')
    targetType = 'webpage'

  if (!targetType)
    return
  e.preventDefault()
  handleSwitchGroupType(targetType)
  nextTick(() => {
    const targetRef = targetType === 'website' ? websiteTabRef.value : webpageTabRef.value
    targetRef?.focus()
  })
}

function setGroupRef(el: unknown, groupId?: number) {
  if (!groupId)
    return
  groupRefs.value[groupId] = (el as HTMLElement | null) ?? null
}

function scrollToGroup(groupId?: number) {
  if (!groupId || !scrollContainerRef.value)
    return
  const target = groupRefs.value[groupId]
  if (!target)
    return
  const top = Math.max(0, target.offsetTop - 24)
  scrollContainerRef.value.scrollTo({ top, behavior: 'smooth' })
}

function recalcCatalogDots() {
  if (!scrollContainerRef.value)
    return
  const container = scrollContainerRef.value
  const total = Math.max(1, container.scrollHeight)
  const nextMap: Record<number, number> = {}
  for (const key of Object.keys(groupRefs.value)) {
    const id = Number(key)
    const target = groupRefs.value[id]
    if (!target)
      continue
    const ratio = target.offsetTop / total
    nextMap[id] = Math.max(2, Math.min(96, ratio * 100))
  }
  groupDotMap.value = nextMap
}

function getGroupDotTop(groupId?: number) {
  if (!groupId)
    return '4%'
  const v = groupDotMap.value[groupId] ?? 4
  return `${v}%`
}

function getGroupSectionStyle(_group: unknown, groupIndex: number) {
  const marginTop = `${groupIndex === 0 ? (panelState.panelConfig.tabsToFirstGroupGapPx ?? 35) : (panelState.panelConfig.groupToGroupGapPx ?? 35)}px`
  return { marginTop }
}

watch(settingModalShow, (val) => {
  if (val)
    appStarterMounted.value = true
})

watch(editItemInfoShow, (val) => {
  if (val)
    editItemMounted.value = true
})

watch(
  () => panelState.groupsVersion,
  () => {
    linkCountProbedByType.value = { website: false, webpage: false }
    getList()
  },
)

watch(
  () => panelState.panelConfig.logoText,
  (val) => {
    if (val)
      setTitle(val)
  },
)

watch(
  () => [
    panelState.panelConfig.iconStyle,
    panelState.panelConfig.tabsToFirstGroupGapPx,
    panelState.panelConfig.groupToGroupGapPx,
    panelState.panelConfig.webpageListGapPx,
    panelState.panelConfig.iconRowGapPx,
    panelState.panelConfig.iconColGapPx,
    panelState.panelConfig.maxWidth,
    panelState.panelConfig.maxWidthUnit,
    panelState.panelConfig.topHeaderShow,
    panelState.panelConfig.topClockShow,
    panelState.panelConfig.topHeaderTitleSizePx,
    panelState.panelConfig.topClockTimeSizePx,
    panelState.panelConfig.topClockDateSizePx,
    panelState.panelConfig.searchBoxShow,
  ],
  () => {
    nextTick(() => recalcCatalogDots())
  },
)

onMounted(() => {
  resetMobileViewportScale()
  updateIsMobile()
  window.addEventListener('resize', handleWindowResize, { passive: true })
  window.addEventListener('blur', handleWindowBlur)
  document.addEventListener('visibilitychange', handleDocumentVisibilityChange)
  document.addEventListener('touchstart', handleDocumentTouchStartCapture, { capture: true, passive: true })
  document.addEventListener('touchmove', handleDocumentTouchMoveCapture, { capture: true, passive: true })
  document.addEventListener('touchend', handleDocumentTouchEndCapture, { capture: true, passive: false })
  document.addEventListener('touchcancel', handleDocumentTouchCancelCapture, { capture: true, passive: true })
  document.addEventListener('pointerdown', handleDocumentPointerDownCapture, { capture: true, passive: true })
  document.addEventListener('mousedown', handleDocumentMouseDownCapture, true)
  document.addEventListener('pointerup', handleDocumentPointerUpCapture, { capture: true, passive: true })
  document.addEventListener('pointercancel', handleDocumentPointerUpCapture, { capture: true, passive: true })
  document.addEventListener('click', handleDocumentClickCapture, true)
  if (typeof ResizeObserver !== 'undefined' && mainContentRef.value) {
    mainResizeObserver = new ResizeObserver(() => {
      handleWindowResize()
    })
    mainResizeObserver.observe(mainContentRef.value)
  }
  updateLocalUserInfo()
  getList()
  panelState.updatePanelConfigByCloud()
  if (panelState.panelConfig.logoText)
    setTitle(panelState.panelConfig.logoText)
})

onUnmounted(() => {
  setSortingCursor(false)
  clearTouchLongPress()
  clearResetLongPressFlagTimer()
  clearPendingGroupTitleClick()
  clearPendingItemClick()
  cancelPendingSortableDrag()
  window.removeEventListener('resize', handleWindowResize)
  window.removeEventListener('blur', handleWindowBlur)
  document.removeEventListener('visibilitychange', handleDocumentVisibilityChange)
  document.removeEventListener('touchstart', handleDocumentTouchStartCapture, { capture: true })
  document.removeEventListener('touchmove', handleDocumentTouchMoveCapture, { capture: true })
  document.removeEventListener('touchend', handleDocumentTouchEndCapture, { capture: true })
  document.removeEventListener('touchcancel', handleDocumentTouchCancelCapture, { capture: true })
  document.removeEventListener('pointerdown', handleDocumentPointerDownCapture, { capture: true })
  document.removeEventListener('mousedown', handleDocumentMouseDownCapture, true)
  document.removeEventListener('pointerup', handleDocumentPointerUpCapture, { capture: true })
  document.removeEventListener('pointercancel', handleDocumentPointerUpCapture, { capture: true })
  document.removeEventListener('click', handleDocumentClickCapture, true)
  mainResizeObserver?.disconnect()
  mainResizeObserver = null
  if (resizeRafId !== null) {
    window.cancelAnimationFrame(resizeRafId)
    resizeRafId = null
  }
  if (dragResetTimer) {
    clearTimeout(dragResetTimer)
    dragResetTimer = null
  }
  for (const timer of activeCollapseTimers)
    clearTimeout(timer)
  activeCollapseTimers.clear()
})
</script>

<template>
  <div class="sp-home" :class="isCleanMode ? 'is-clean-canvas' : 'is-wallpaper-canvas'">
    <a href="#sp-main-content" class="sp-skip-link" @click.prevent="focusMainContent">
      {{ $t('panelHome.skipToContent') }}
    </a>

    <!-- 壁纸背景层（仅非纯净画布模式启用） -->
    <template v-if="!isCleanMode">
      <div
        class="sp-wallpaper-layer"
        :style="{
          filter: `blur(${panelState.panelConfig.backgroundBlur ?? 20}px)`,
          backgroundImage: effectiveBackgroundCss,
        }"
      />
      <div class="sp-wallpaper-mask" />
    </template>

    <!-- 主滚动容器 -->
    <div
      ref="scrollContainerRef"
      class="sp-scroll-stage"
      :class="panelState.panelConfig.rightScrollBarShow === false ? 'hide-native-scrollbar' : 'show-native-scrollbar'"
    >
      <div
        class="sp-main-container"
        :style="mainContainerStyle"
      >
        <!-- 顶部：Logo + 时钟日期（可独立控制显示；隐藏标题时仍保留 sr-only 主标题维持唯一 h1 地标） -->
        <header v-if="showHeroHeader" class="sp-hero">
          <div
            class="sp-hero-brand"
            :style="heroBrandStyle"
          >
            <template v-if="showTopTitle">
              <span
                v-if="isEditingBrandTitle"
                class="sp-brand-title-editor"
                :class="{ 'is-error': Boolean(brandTitleError) }"
                :style="heroTitleColorStyle"
                @click.stop
                @dblclick.stop
                @mousedown.stop
                @pointerdown.stop
              >
                <span class="sp-brand-title-mirror" aria-hidden="true">{{ editingBrandTitle || '\u200B' }}</span>
                <input
                  :ref="setBrandTitleInputRef"
                  v-model="editingBrandTitle"
                  type="text"
                  size="1"
                  maxlength="20"
                  enterkeyhint="done"
                  class="sp-brand-title-input"
                  :disabled="isSavingBrandTitle"
                  :aria-label="$t('apps.baseSettings.brandTitleLabel')"
                  :aria-invalid="brandTitleError ? 'true' : undefined"
                  @input="brandTitleError = ''"
                  @keydown="handleBrandTitleKeydown"
                  @blur="handleBrandTitleBlur"
                >
              </span>
              <h1
                v-else
                class="sp-brand-title"
                :class="{ 'is-editable': isLoggedIn }"
                :style="heroTitleColorStyle"
                @mousedown="handleBrandTitleMouseDown"
                @dblclick.stop.prevent="startEditBrandTitle"
              >
                {{ panelState.panelConfig.logoText || 'AnGe-Panel' }}
              </h1>
            </template>
            <h1 v-else class="sr-only">
              {{ panelState.panelConfig.logoText || 'AnGe-Panel' }}
            </h1>
            <span
              v-if="showTopTitle && showTopClock"
              class="sp-brand-sep"
              :style="heroSepColorStyle"
              aria-hidden="true"
            />
            <div v-if="showTopClock" class="sp-brand-clock">
              <Clock
                :hide-second="true"
                :time-color="panelState.panelConfig.topClockTimeColor"
                :date-color="panelState.panelConfig.topClockDateColor"
              />
            </div>
          </div>
        </header>
        <h1 v-else class="sr-only">
          {{ panelState.panelConfig.logoText || 'AnGe-Panel' }}
        </h1>

        <!-- 内容区 -->
        <main id="sp-main-content" ref="mainContentRef" tabindex="-1" class="sp-content-wrap">
          <!-- 单行统一顶栏：左对齐页签 | 居中搜索（PC） | 右对齐横向主题与设置（移动端含可向左展开覆盖页签的搜索图标） -->
          <div
            class="sp-topbar"
            :class="{
              'is-mobile': isMobile,
              'is-mobile-search-open': isMobile && mobileSearchExpanded,
              'is-mobile-tools-open': isMobile && mobileToolsExpanded,
            }"
          >
            <!-- 左：网站导航 / 网页收藏 -->
            <div class="sp-topbar-left">
              <div class="sp-mode-switcher" role="tablist" :aria-label="$t('panelHome.navCategoryAria')">
                <button
                  ref="websiteTabRef"
                  type="button"
                  role="tab"
                  :tabindex="currentGroupType === 'website' ? 0 : -1"
                  :aria-selected="currentGroupType === 'website'"
                  class="sp-mode-tab"
                  :class="{ 'is-active': currentGroupType === 'website' }"
                  @click="handleSwitchGroupType('website')"
                  @keydown="handleTabKeyDown"
                >
                  {{ $t('common.websiteNav') }}
                </button>
                <button
                  ref="webpageTabRef"
                  type="button"
                  role="tab"
                  :tabindex="currentGroupType === 'webpage' ? 0 : -1"
                  :aria-selected="currentGroupType === 'webpage'"
                  class="sp-mode-tab"
                  :class="{ 'is-active': currentGroupType === 'webpage' }"
                  @click="handleSwitchGroupType('webpage')"
                  @keydown="handleTabKeyDown"
                >
                  {{ $t('common.webpageFav') }}
                </button>
              </div>
            </div>

            <!-- 中（仅桌面端）：居中搜索栏 -->
            <div v-if="!isMobile && panelState.panelConfig.searchBoxShow" class="sp-topbar-center">
              <SearchBox :clean-mode="isCleanMode" @item-search="itemFrontEndSearch" />
            </div>

            <!-- 右：移动端搜索图标 + 桌面端（主题/网络切换/设置/^）或移动端（< ^ 展开胶囊） -->
            <div class="sp-topbar-right">
              <button
                v-if="isMobile && panelState.panelConfig.searchBoxShow"
                type="button"
                class="sp-top-search-btn"
                :class="{ 'is-hidden': mobileSearchExpanded || mobileToolsExpanded }"
                :aria-label="$t('panelHome.expandSearch')"
                @click="openMobileSearch"
              >
                <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.7" class="w-[18px] h-[18px]">
                  <circle cx="9" cy="9" r="5.5" />
                  <path d="m13.5 13.5 3.5 3.5" stroke-linecap="round" />
                </svg>
              </button>

              <!-- 桌面端：主题 / 网络切换 / 设置 / 全部折叠 -->
              <div v-if="!isMobile" class="sp-top-tool-group">
                <NDropdown
                  trigger="click"
                  placement="bottom-end"
                  :options="themeDropdownOptions"
                  @select="handleSelectTheme"
                >
                  <button
                    type="button"
                    class="sp-tool-btn sp-theme-trigger"
                    :title="currentThemeTitle"
                    :aria-label="currentThemeTitle"
                  >
                    <svg
                      v-if="appStore.theme === 'auto'"
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="1.9"
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      class="w-[17px] h-[17px] shrink-0"
                      aria-hidden="true"
                    >
                      <rect x="2.5" y="3.5" width="19" height="13" rx="2.2" />
                      <path d="M8.5 20.5h7M12 16.5v4" />
                    </svg>
                    <SvgIcon v-else :icon="appStore.theme === 'light' ? 'lucide:sun' : 'lucide:moon'" class="text-[17px]" />
                    <svg
                      viewBox="0 0 16 16"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="1.6"
                      class="w-3 h-3 opacity-60 shrink-0"
                    >
                      <path d="M4.5 6.5 8 10l3.5-3.5" stroke-linecap="round" stroke-linejoin="round" />
                    </svg>
                  </button>
                </NDropdown>

                <NDropdown
                  trigger="click"
                  placement="bottom-end"
                  :options="languageDropdownOptions"
                  @select="handleSelectLanguage"
                >
                  <button
                    type="button"
                    class="sp-tool-btn sp-theme-trigger sp-language-trigger"
                    :title="currentLanguageTitle"
                    :aria-label="currentLanguageTitle"
                  >
                    <svg
                      v-if="appStore.language === 'auto'"
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="1.85"
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      class="w-[17px] h-[17px] shrink-0"
                      aria-hidden="true"
                    >
                      <circle cx="12" cy="12" r="9" />
                      <path d="M3.5 9h17M3.5 15h17" />
                      <path d="M12 3a13.5 13.5 0 0 0 0 18M12 3a13.5 13.5 0 0 1 0 18" />
                    </svg>
                    <span
                      v-else
                      class="sp-lang-trigger-badge"
                      :class="{ 'is-latin': appStore.language === 'en-US' }"
                    >
                      {{ currentLanguageShortBadge }}
                    </span>
                    <svg
                      viewBox="0 0 16 16"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="1.6"
                      class="w-3 h-3 opacity-60 shrink-0"
                    >
                      <path d="M4.5 6.5 8 10l3.5-3.5" stroke-linecap="round" stroke-linejoin="round" />
                    </svg>
                  </button>
                </NDropdown>

                <NDropdown
                  trigger="click"
                  placement="bottom-end"
                  :disabled="!canSwitchNetwork"
                  :options="networkDropdownOptions"
                  @select="handleSelectLinkSlot"
                >
                  <button
                    type="button"
                    class="sp-tool-btn sp-theme-trigger sp-network-trigger"
                    :class="{ 'is-custom-slot': canSwitchNetwork && activeLinkSlot !== 0 }"
                    :disabled="!canSwitchNetwork"
                    :title="currentNetworkTitle"
                    :aria-label="currentNetworkTitle"
                  >
                    <span class="sp-network-icon-wrap">
                      <svg
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="1.85"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        class="w-[17px] h-[17px] shrink-0"
                        aria-hidden="true"
                      >
                        <rect x="9" y="3" width="6" height="5" rx="1.2" />
                        <rect x="3" y="16" width="6" height="5" rx="1.2" />
                        <rect x="15" y="16" width="6" height="5" rx="1.2" />
                        <path d="M12 8v4" />
                        <path d="M6 16v-2a2 2 0 0 1 2-2h8a2 2 0 0 1 2 2v2" />
                      </svg>
                      <span v-if="activeLinkSlot !== 0" class="sp-network-badge font-mono-tabular">
                        {{ activeLinkSlot + 1 }}
                      </span>
                    </span>
                    <svg
                      viewBox="0 0 16 16"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="1.6"
                      class="w-3 h-3 opacity-60 shrink-0"
                    >
                      <path d="M4.5 6.5 8 10l3.5-3.5" stroke-linecap="round" stroke-linejoin="round" />
                    </svg>
                  </button>
                </NDropdown>

                <button
                  v-if="isLoggedIn"
                  type="button"
                  class="sp-tool-btn"
                  :title="$t('appLauncher.title')"
                  :aria-label="$t('appLauncher.title')"
                  @click="handleOpenSettingsFromToolbar"
                >
                  <SvgIcon icon="lucide:sliders-horizontal" class="text-[17px]" />
                </button>

                <button
                  v-else
                  type="button"
                  class="sp-tool-btn"
                  :title="$t('panelHome.goToLogin')"
                  :aria-label="$t('panelHome.goToLogin')"
                  @click="handleGoToLoginFromToolbar"
                >
                  <SvgIcon icon="lucide:circle-user" class="text-[17px]" />
                </button>

                <button
                  type="button"
                  class="sp-tool-btn sp-collapse-all-btn"
                  :class="{ 'is-collapsed': allGroupsCollapsed }"
                  :disabled="!hasToggleableGroups"
                  :aria-expanded="!allGroupsCollapsed"
                  :title="allGroupsCollapsed ? $t('panelHome.expandAllGroups') : $t('panelHome.collapseAllGroups')"
                  :aria-label="allGroupsCollapsed ? $t('panelHome.expandAllGroups') : $t('panelHome.collapseAllGroups')"
                  @click="handleToggleAllGroupsCollapsed"
                >
                  <svg
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.85"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    class="sp-collapse-all-icon"
                    aria-hidden="true"
                  >
                    <path d="m18 15-6-6-6 6" />
                  </svg>
                </button>
              </div>

              <!-- 移动端默认紧凑胶囊：< 与 ^ -->
              <div
                v-else
                class="sp-top-tool-group sp-mobile-compact-tools"
                :class="{ 'is-hidden': mobileToolsExpanded }"
              >
                <button
                  type="button"
                  class="sp-tool-btn sp-mobile-tools-toggle"
                  :title="$t('panelHome.expandToolbar')"
                  :aria-label="$t('panelHome.expandToolbar')"
                  :aria-expanded="mobileToolsExpanded"
                  @click="openMobileTools"
                >
                  <svg
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.85"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    class="w-[17px] h-[17px]"
                    aria-hidden="true"
                  >
                    <path d="m15 18-6-6 6-6" />
                  </svg>
                </button>

                <button
                  type="button"
                  class="sp-tool-btn sp-collapse-all-btn"
                  :class="{ 'is-collapsed': allGroupsCollapsed }"
                  :disabled="!hasToggleableGroups"
                  :aria-expanded="!allGroupsCollapsed"
                  :title="allGroupsCollapsed ? $t('panelHome.expandAllGroups') : $t('panelHome.collapseAllGroups')"
                  :aria-label="allGroupsCollapsed ? $t('panelHome.expandAllGroups') : $t('panelHome.collapseAllGroups')"
                  @click="handleToggleAllGroupsCollapsed"
                >
                  <svg
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.85"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    class="sp-collapse-all-icon"
                    aria-hidden="true"
                  >
                    <path d="m18 15-6-6-6 6" />
                  </svg>
                </button>
              </div>
            </div>

            <!-- 移动端搜索展开层：从搜索图标处向左展开并覆盖页签，点击框前 > 或框外空白处收缩 -->
            <Transition name="sp-mobile-search-slide">
              <div
                v-if="isMobile && panelState.panelConfig.searchBoxShow && mobileSearchExpanded"
                ref="mobileSearchOverlayRef"
                class="sp-mobile-search-overlay"
              >
                <SearchBox
                  ref="mobileSearchBoxRef"
                  :clean-mode="isCleanMode"
                  :collapsible="true"
                  @item-search="itemFrontEndSearch"
                  @collapse="closeMobileSearch"
                />
              </div>
            </Transition>

            <!-- 移动端工具栏展开层：点击 < 向左展开覆盖搜索图标与页签，显示 > 主题 网络切换 设置 ^ -->
            <Transition name="sp-mobile-search-slide">
              <div
                v-if="isMobile && mobileToolsExpanded"
                ref="mobileToolsOverlayRef"
                class="sp-mobile-tools-overlay"
              >
                <div class="sp-top-tool-group sp-mobile-tools-expanded-group">
                  <button
                    type="button"
                    class="sp-tool-btn sp-mobile-tools-close"
                    :title="$t('panelHome.collapseToolbar')"
                    :aria-label="$t('panelHome.collapseToolbar')"
                    @click="closeMobileTools"
                  >
                    <svg
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="1.85"
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      class="w-[17px] h-[17px]"
                      aria-hidden="true"
                    >
                      <path d="m9 18 6-6-6-6" />
                    </svg>
                  </button>

                  <NDropdown
                    :show="mobileThemeDropdownShow"
                    trigger="click"
                    placement="bottom-end"
                    :options="themeDropdownOptions"
                    @update:show="handleMobileThemeDropdownUpdate"
                    @select="handleSelectTheme"
                  >
                    <button
                      type="button"
                      class="sp-tool-btn sp-theme-trigger"
                      :title="currentThemeTitle"
                      :aria-label="currentThemeTitle"
                    >
                      <svg
                        v-if="appStore.theme === 'auto'"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="1.9"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        class="w-[17px] h-[17px] shrink-0"
                        aria-hidden="true"
                      >
                        <rect x="2.5" y="3.5" width="19" height="13" rx="2.2" />
                        <path d="M8.5 20.5h7M12 16.5v4" />
                      </svg>
                      <SvgIcon v-else :icon="appStore.theme === 'light' ? 'lucide:sun' : 'lucide:moon'" class="text-[17px]" />
                      <svg
                        viewBox="0 0 16 16"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="1.6"
                        class="w-3 h-3 opacity-60 shrink-0"
                      >
                        <path d="M4.5 6.5 8 10l3.5-3.5" stroke-linecap="round" stroke-linejoin="round" />
                      </svg>
                    </button>
                  </NDropdown>

                  <NDropdown
                    :show="mobileLanguageDropdownShow"
                    trigger="click"
                    placement="bottom-end"
                    :options="languageDropdownOptions"
                    @update:show="handleMobileLanguageDropdownUpdate"
                    @select="handleSelectLanguage"
                  >
                    <button
                      type="button"
                      class="sp-tool-btn sp-theme-trigger sp-language-trigger"
                      :title="currentLanguageTitle"
                      :aria-label="currentLanguageTitle"
                    >
                      <svg
                        v-if="appStore.language === 'auto'"
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="1.85"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        class="w-[17px] h-[17px] shrink-0"
                        aria-hidden="true"
                      >
                        <circle cx="12" cy="12" r="9" />
                        <path d="M3.5 9h17M3.5 15h17" />
                        <path d="M12 3a13.5 13.5 0 0 0 0 18M12 3a13.5 13.5 0 0 1 0 18" />
                      </svg>
                      <span
                        v-else
                        class="sp-lang-trigger-badge"
                        :class="{ 'is-latin': appStore.language === 'en-US' }"
                      >
                        {{ currentLanguageShortBadge }}
                      </span>
                      <svg
                        viewBox="0 0 16 16"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="1.6"
                        class="w-3 h-3 opacity-60 shrink-0"
                      >
                        <path d="M4.5 6.5 8 10l3.5-3.5" stroke-linecap="round" stroke-linejoin="round" />
                      </svg>
                    </button>
                  </NDropdown>

                  <NDropdown
                    :show="mobileNetworkDropdownShow"
                    trigger="click"
                    placement="bottom-end"
                    :disabled="!canSwitchNetwork"
                    :options="networkDropdownOptions"
                    @update:show="handleMobileNetworkDropdownUpdate"
                    @select="handleSelectLinkSlot"
                  >
                    <button
                      type="button"
                      class="sp-tool-btn sp-theme-trigger sp-network-trigger"
                      :class="{ 'is-custom-slot': canSwitchNetwork && activeLinkSlot !== 0 }"
                      :disabled="!canSwitchNetwork"
                      :title="currentNetworkTitle"
                      :aria-label="currentNetworkTitle"
                    >
                      <span class="sp-network-icon-wrap">
                        <svg
                          viewBox="0 0 24 24"
                          fill="none"
                          stroke="currentColor"
                          stroke-width="1.85"
                          stroke-linecap="round"
                          stroke-linejoin="round"
                          class="w-[17px] h-[17px] shrink-0"
                          aria-hidden="true"
                        >
                          <rect x="9" y="3" width="6" height="5" rx="1.2" />
                          <rect x="3" y="16" width="6" height="5" rx="1.2" />
                          <rect x="15" y="16" width="6" height="5" rx="1.2" />
                          <path d="M12 8v4" />
                          <path d="M6 16v-2a2 2 0 0 1 2-2h8a2 2 0 0 1 2 2v2" />
                        </svg>
                        <span v-if="activeLinkSlot !== 0" class="sp-network-badge font-mono-tabular">
                          {{ activeLinkSlot + 1 }}
                        </span>
                      </span>
                      <svg
                        viewBox="0 0 16 16"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="1.6"
                        class="w-3 h-3 opacity-60 shrink-0"
                      >
                        <path d="M4.5 6.5 8 10l3.5-3.5" stroke-linecap="round" stroke-linejoin="round" />
                      </svg>
                    </button>
                  </NDropdown>

                  <button
                    v-if="isLoggedIn"
                    type="button"
                    class="sp-tool-btn"
                    :title="$t('appLauncher.title')"
                    :aria-label="$t('appLauncher.title')"
                    @click="handleOpenSettingsFromToolbar"
                  >
                    <SvgIcon icon="lucide:sliders-horizontal" class="text-[17px]" />
                  </button>

                  <button
                    v-else
                    type="button"
                    class="sp-tool-btn"
                    :title="$t('panelHome.goToLogin')"
                    :aria-label="$t('panelHome.goToLogin')"
                    @click="handleGoToLoginFromToolbar"
                  >
                    <SvgIcon icon="lucide:circle-user" class="text-[17px]" />
                  </button>

                  <button
                    type="button"
                    class="sp-tool-btn sp-collapse-all-btn"
                    :class="{ 'is-collapsed': allGroupsCollapsed }"
                    :disabled="!hasToggleableGroups"
                    :aria-expanded="!allGroupsCollapsed"
                    :title="allGroupsCollapsed ? $t('panelHome.expandAllGroups') : $t('panelHome.collapseAllGroups')"
                    :aria-label="allGroupsCollapsed ? $t('panelHome.expandAllGroups') : $t('panelHome.collapseAllGroups')"
                    @click="handleToggleAllGroupsCollapsed"
                  >
                    <svg
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="1.85"
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      class="sp-collapse-all-icon"
                      aria-hidden="true"
                    >
                      <path d="m18 15-6-6-6 6" />
                    </svg>
                  </button>
                </div>
              </div>
            </Transition>
          </div>

          <!-- 骨架加载态（按当前页签与图标样式复用实际布局结构） -->
          <div
            v-if="isLoading && filterItems.length === 0"
            class="sp-loading-sections"
            aria-busy="true"
          >
            <section
              v-for="group in skeletonGroups"
              :key="`skeleton-group-${group.index}`"
              class="sp-group-section"
              :style="getGroupSectionStyle(null, group.index)"
            >
              <div class="sp-group-header sp-skeleton-group-header">
                <NSkeleton width="76px" height="20px" style="border-radius: var(--sp-ui-radius-xs);" />
                <NSkeleton width="28px" height="18px" style="border-radius: var(--sp-ui-radius-pill);" />
              </div>

              <!-- 网页收藏列表骨架 -->
              <div
                v-if="currentGroupType === 'webpage'"
                class="sp-webpage-list"
                :style="{ gap: `${panelState.panelConfig.iconRowGapPx ?? panelState.panelConfig.webpageListGapPx ?? 15}px` }"
              >
                <NSkeleton
                  v-for="n in group.count"
                  :key="n"
                  height="44px"
                  width="100%"
                  style="border-radius: var(--sp-ui-radius-sm);"
                />
              </div>

              <!-- 网站导航 · 详情卡片骨架 -->
              <div
                v-else-if="panelState.panelConfig.iconStyle === PanelPanelConfigStyleEnum.info"
                class="sp-icon-info-grid"
                :style="iconGridGapStyle"
              >
                <NSkeleton
                  v-for="n in group.count"
                  :key="n"
                  height="70px"
                  width="100%"
                  style="border-radius: var(--sp-ui-radius);"
                />
              </div>

              <!-- 网站导航 · 极简小图标宫格骨架 -->
              <div v-else class="sp-icon-compact-grid" :style="iconGridGapStyle">
                <div
                  v-for="n in group.count"
                  :key="n"
                  class="sp-skeleton-compact-tile"
                >
                  <NSkeleton
                    :width="isMobile ? '64px' : '60px'"
                    :height="isMobile ? '64px' : '60px'"
                    style="border-radius: var(--sp-ui-radius);"
                  />
                  <NSkeleton
                    v-if="!panelState.panelConfig.iconTextIconHideTitle"
                    class="sp-skeleton-compact-title"
                    width="52px"
                    height="13px"
                  />
                </div>
              </div>
            </section>
          </div>

          <!-- 搜索无匹配 -->
          <div v-else-if="!isLoading && filterItems.length === 0 && currentSearchKeyword.trim() !== ''" class="sp-empty-state">
            <SvgIcon icon="lucide:search-x" class="text-[28px] opacity-60" />
            <span>{{ $t('panelHome.searchNoMatch', { keyword: currentSearchKeyword }) }}</span>
          </div>

          <!-- 分组列表（支持拖拽手柄排序、悬停行显改名/+、行内改名与整行展开/收缩） -->
          <VueDraggable
            v-else
            v-model="draggableGroups"
            tag="div"
            class="sp-group-list"
            :class="{ 'is-group-dragging': isGroupDragging }"
            item-key="id"
            :group="groupDragName"
            draggable=".sp-group-section"
            handle=".sp-group-drag-handle"
            :animation="220"
            :force-fallback="true"
            :fallback-on-body="false"
            :fallback-tolerance="3"
            :invert-swap="true"
            :swap-threshold="0.5"
            :scroll="true"
            :scroll-sensitivity="72"
            :scroll-speed="14"
            fallback-class="sp-group-drag-fallback"
            ghost-class="sp-group-drag-ghost"
            chosen-class="sp-group-drag-chosen"
            drag-class="sp-group-drag-active"
            :disabled="!canDragGroups"
            @start="handleGroupDragStart"
            @end="handleGroupDragEnd"
            @update="handleGroupDragUpdate"
          >
            <section
              v-for="(itemGroup, itemGroupIndex) in draggableGroups"
              :key="itemGroup.id ?? itemGroupIndex"
              :ref="(el) => setGroupRef(el, itemGroup.id)"
              class="sp-group-section"
              :class="{
                'is-collapsed': isGroupCollapsed(itemGroup.id),
                'is-editing': editingGroupId === itemGroup.id,
              }"
              :style="getGroupSectionStyle(itemGroup, itemGroupIndex)"
            >
              <!-- 分组头部整行：左侧拖拽手柄 + 标题/行内输入框 + 数量 + 悬停动态显示改名与添加 + 最右侧折叠箭头 -->
              <div
                class="sp-group-header"
                :class="{
                  'is-collapsed': isGroupCollapsed(itemGroup.id),
                  'is-editing': editingGroupId === itemGroup.id,
                }"
                @click="handleGroupHeaderClick(itemGroup)"
              >
                <div class="sp-group-title-wrap">
                  <div
                    class="sp-group-title-trigger"
                    :class="{
                      'sp-group-drag-handle': isLoggedIn && !isSearching && editingGroupId !== itemGroup.id && canDragGroups,
                      'is-editing': editingGroupId === itemGroup.id,
                    }"
                    @click.stop="(e) => handleGroupTitleTriggerClick(e, itemGroup)"
                    @dblclick="(e) => handleGroupTitleDblClick(e, itemGroup)"
                  >
                    <span
                      v-if="isLoggedIn && !isSearching"
                      class="sp-group-drag-icon"
                      :class="{ 'is-disabled': !canDragGroups }"
                      aria-hidden="true"
                      @mousedown="editingGroupId === itemGroup.id && ($event.preventDefault(), $event.stopPropagation())"
                      @click="editingGroupId === itemGroup.id && $event.stopPropagation()"
                    >
                      <SvgIcon icon="lucide:grip-vertical" class="sp-group-drag-svg" />
                    </span>

                    <span
                      v-if="editingGroupId === itemGroup.id"
                      class="sp-group-title-editor"
                      :class="{ 'is-error': Boolean(groupTitleError) }"
                      @click.stop
                      @dblclick.stop
                      @mousedown.stop
                      @pointerdown.stop
                    >
                      <span class="sp-group-title-mirror" aria-hidden="true">{{ editingGroupTitle || '\u200B' }}</span>
                      <input
                        :ref="setGroupTitleInputRef"
                        v-model="editingGroupTitle"
                        type="text"
                        size="1"
                        maxlength="20"
                        enterkeyhint="done"
                        class="sp-group-title-input"
                        :disabled="isSavingGroupTitle"
                        :aria-label="t('apps.itemGroupManage.groupName')"
                        :aria-invalid="groupTitleError ? 'true' : undefined"
                        @input="groupTitleError = ''"
                        @keydown="(e) => handleGroupTitleKeydown(e, itemGroup)"
                        @blur="handleGroupTitleBlur(itemGroup)"
                      >
                    </span>
                    <h2 v-else class="sp-group-title">
                      {{ itemGroup.title }}
                    </h2>
                  </div>

                  <span v-if="itemGroup.items" class="sp-group-count font-mono-tabular">
                    {{ itemGroup.items.length }}
                  </span>

                  <div
                    v-if="isLoggedIn"
                    class="sp-group-hover-actions"
                    :class="{ 'is-visible': isMobile || editingGroupId === itemGroup.id }"
                  >
                    <button
                      type="button"
                      class="sp-group-action-btn"
                      :disabled="editingGroupId === itemGroup.id"
                      :aria-label="t('panelHome.editGroupName')"
                      @mousedown="editingGroupId === itemGroup.id && ($event.preventDefault(), $event.stopPropagation())"
                      @click.stop="startEditGroupTitle(itemGroup)"
                    >
                      <SvgIcon icon="lucide:square-pen" class="text-[14px]" />
                    </button>
                    <button
                      type="button"
                      class="sp-group-action-btn"
                      :disabled="editingGroupId === itemGroup.id"
                      :aria-label="t('common.add')"
                      @mousedown="editingGroupId === itemGroup.id && ($event.preventDefault(), $event.stopPropagation())"
                      @click.stop="handleAddItem(itemGroup.id)"
                    >
                      <SvgIcon icon="lucide:plus" class="text-[15px]" />
                    </button>
                  </div>
                </div>

                <button
                  type="button"
                  class="sp-group-collapse-btn"
                  :class="{ 'is-collapsed': isGroupCollapsed(itemGroup.id) }"
                  :aria-expanded="!isGroupCollapsed(itemGroup.id)"
                  :aria-label="isGroupCollapsed(itemGroup.id) ? t('panelHome.expandGroup') : t('panelHome.collapseGroup')"
                  @click.stop="handleGroupHeaderClick(itemGroup)"
                >
                  <svg
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    stroke-width="1.8"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    class="sp-group-collapse-icon"
                    aria-hidden="true"
                  >
                    <path d="m18 15-6-6-6 6" />
                  </svg>
                </button>
              </div>

              <!-- 分组内容体（支持整行点击平滑收缩/展开） -->
              <Transition
                :css="false"
                @before-enter="onGroupCollapseBeforeEnter"
                @enter="onGroupCollapseEnter"
                @after-enter="onGroupCollapseAfterEnter"
                @enter-cancelled="onGroupCollapseAfterEnter"
                @before-leave="onGroupCollapseBeforeLeave"
                @leave="onGroupCollapseLeave"
                @after-leave="onGroupCollapseAfterLeave"
                @leave-cancelled="onGroupCollapseAfterLeave"
              >
                <div v-show="!isGroupCollapsed(itemGroup.id)" class="sp-group-body">
                  <!-- 网页收藏分组：支持长按直接拖拽与跨组拖拽 -->
                  <div v-if="currentGroupType === 'webpage'">
                    <div v-if="itemGroup.items">
                      <VueDraggable
                        v-model="itemGroup.items"
                        item-key="id"
                        :group="dragGroupName"
                        :animation="220"
                        :delay="350"
                        :delay-on-touch-only="false"
                        :touch-start-threshold="6"
                        :force-fallback="true"
                        :fallback-on-body="true"
                        :fallback-tolerance="4"
                        fallback-class="sp-drag-fallback"
                        ghost-class="sp-drag-ghost"
                        chosen-class="sp-drag-chosen"
                        drag-class="sp-drag-active"
                        :data-group-id="itemGroup.id"
                        class="sp-webpage-list show-native-scrollbar"
                        :class="[
                          itemGroup.items.length > 10 ? 'is-scrollable' : '',
                          itemGroup.items.length === 0 && isDragging ? 'is-empty-dropzone' : '',
                        ]"
                        :style="{ gap: `${panelState.panelConfig.iconRowGapPx ?? panelState.panelConfig.webpageListGapPx ?? 15}px` }"
                        :disabled="!isLoggedIn || isSearching || isMobile || isSavingSort"
                        @choose="handleDragChoose"
                        @unchoose="handleDragUnchoose"
                        @start="handleDragStart"
                        @end="handleDragEnd"
                      >
                        <div
                          v-for="item in itemGroup.items"
                          :key="item.id"
                          class="sp-webpage-row group"
                          :class="{ 'is-pinned': item.pinned }"
                          @contextmenu="(e) => handleContextMenu(e, itemGroupIndex, item)"
                          @touchstart.passive="(e) => handleItemTouchStart(e, item)"
                          @touchmove.passive="handleItemTouchMove"
                          @touchend="handleItemTouchEnd"
                          @touchcancel="handleItemTouchEnd"
                        >
                          <a
                            :href="getSafeItemHref(resolveItemActiveUrl(item))"
                            :tabindex="getSafeItemHref(resolveItemActiveUrl(item)) ? undefined : 0"
                            :target="item.openMethod === 2 ? '_blank' : undefined"
                            :rel="item.openMethod === 2 ? 'noopener noreferrer' : undefined"
                            draggable="false"
                            class="sp-webpage-link"
                            @click="(e) => handleItemAnchorClick(e, itemGroupIndex, item)"
                            @dblclick="(e) => handleItemAnchorDblClick(e, item)"
                            @keydown="(e) => handleItemKeydown(e, itemGroupIndex, item)"
                          >
                            <span class="sp-webpage-indicator" aria-hidden="true" />
                            <div class="sp-webpage-main">
                              <NEllipsis
                                class="sp-webpage-title"
                                :tooltip="false"
                                :line-clamp="1"
                              >
                                {{ item.title }}
                              </NEllipsis>
                              <span v-if="item.pinned" class="sp-pin-badge">{{ $t('common.pin') }}</span>
                            </div>
                          </a>

                          <div
                            v-if="isLoggedIn && !isDragging && !isMobile"
                            class="sp-webpage-row-actions"
                          >
                            <button
                              type="button"
                              class="sp-row-action-btn"
                              :title="item.pinned ? $t('common.unpin') : $t('common.pin')"
                              :aria-label="item.pinned ? $t('common.unpin') : $t('common.pin')"
                              @click.stop="quickTogglePinWebpage(item)"
                            >
                              <SvgIcon class="text-[14px]" :icon="item.pinned ? 'lucide:pin-off' : 'lucide:pin'" />
                            </button>
                            <button
                              type="button"
                              class="sp-row-action-btn"
                              :title="t('common.edit')"
                              :aria-label="t('common.edit')"
                              @click.stop="quickEditWebpage(item)"
                            >
                              <SvgIcon class="text-[14px]" icon="lucide:square-pen" />
                            </button>
                            <button
                              type="button"
                              class="sp-row-action-btn is-danger"
                              :title="t('common.delete')"
                              :aria-label="t('common.delete')"
                              @click.stop="quickDeleteWebpage(item)"
                            >
                              <SvgIcon class="text-[14px]" icon="lucide:trash-2" />
                            </button>
                          </div>
                        </div>
                      </VueDraggable>

                      <button
                        v-if="itemGroup.items.length === 0 && isLoggedIn && !isDragging"
                        type="button"
                        class="sp-empty-add-row mt-2"
                        :title="$t('common.add')"
                        :aria-label="$t('common.add')"
                        @click="handleAddItem(itemGroup.id)"
                      >
                        <SvgIcon icon="lucide:plus" class="text-[16px]" />
                      </button>
                    </div>
                  </div>

                  <!-- 网站导航分组：详情卡片 / 小图标宫格（长按 350ms 即可组内或跨组拖拽排序） -->
                  <div v-else>
                    <!-- 详情卡片 -->
                    <div v-if="panelState.panelConfig.iconStyle === PanelPanelConfigStyleEnum.info">
                      <div v-if="itemGroup.items">
                        <VueDraggable
                          v-model="itemGroup.items"
                          item-key="id"
                          :group="dragGroupName"
                          :animation="220"
                          :delay="350"
                          :delay-on-touch-only="false"
                          :touch-start-threshold="6"
                          :force-fallback="true"
                          :fallback-on-body="true"
                          :fallback-tolerance="4"
                          fallback-class="sp-drag-fallback"
                          ghost-class="sp-drag-ghost"
                          chosen-class="sp-drag-chosen"
                          drag-class="sp-drag-active"
                          :data-group-id="itemGroup.id"
                          class="sp-icon-info-grid"
                          :class="itemGroup.items.length === 0 && isDragging ? 'is-empty-dropzone' : ''"
                          :style="iconGridGapStyle"
                          :disabled="!isLoggedIn || isSearching || isMobile || isSavingSort"
                          @choose="handleDragChoose"
                          @unchoose="handleDragUnchoose"
                          @start="handleDragStart"
                          @end="handleDragEnd"
                        >
                          <a
                            v-for="item in itemGroup.items"
                            :key="item.id"
                            :href="getSafeItemHref(resolveItemActiveUrl(item))"
                            :tabindex="getSafeItemHref(resolveItemActiveUrl(item)) ? undefined : 0"
                            :target="item.openMethod === 2 ? '_blank' : undefined"
                            :rel="item.openMethod === 2 ? 'noopener noreferrer' : undefined"
                            draggable="false"
                            :aria-label="item.title"
                            class="sp-item-focus-target sp-item-anchor"
                            @click="(e) => handleItemAnchorClick(e, itemGroupIndex, item)"
                            @dblclick="(e) => handleItemAnchorDblClick(e, item)"
                            @keydown="(e) => handleItemKeydown(e, itemGroupIndex, item)"
                            @contextmenu="(e) => handleContextMenu(e, itemGroupIndex, item)"
                            @touchstart.passive="(e) => handleItemTouchStart(e, item)"
                            @touchmove.passive="handleItemTouchMove"
                            @touchend="handleItemTouchEnd"
                            @touchcancel="handleItemTouchEnd"
                          >
                            <AppIcon
                              class="cursor-pointer"
                              :item-info="item"
                              :icon-text-color="panelState.panelConfig.iconTextColor"
                              :icon-text-info-hide-description="panelState.panelConfig.iconTextInfoHideDescription || false"
                              :icon-text-icon-hide-title="panelState.panelConfig.iconTextIconHideTitle || false"
                              :clean-mode="isCleanMode"
                              :eager="itemGroupIndex === 0"
                              :card-style="PanelPanelConfigStyleEnum.info"
                            />
                          </a>
                        </VueDraggable>

                        <button
                          v-if="itemGroup.items.length === 0 && isLoggedIn && !isDragging"
                          type="button"
                          class="sp-empty-add-card"
                          @click="handleAddItem(itemGroup.id)"
                        >
                          <SvgIcon icon="lucide:plus" class="text-[18px]" />
                          <span>{{ t('common.add') }}</span>
                        </button>
                      </div>
                    </div>

                    <!-- 极简小图标宫格 -->
                    <div v-else>
                      <div v-if="itemGroup.items">
                        <VueDraggable
                          v-model="itemGroup.items"
                          item-key="id"
                          :group="dragGroupName"
                          :animation="220"
                          :delay="350"
                          :delay-on-touch-only="false"
                          :touch-start-threshold="6"
                          :force-fallback="true"
                          :fallback-on-body="true"
                          :fallback-tolerance="4"
                          fallback-class="sp-drag-fallback"
                          ghost-class="sp-drag-ghost"
                          chosen-class="sp-drag-chosen"
                          drag-class="sp-drag-active"
                          :data-group-id="itemGroup.id"
                          class="sp-icon-compact-grid"
                          :class="itemGroup.items.length === 0 && isDragging ? 'is-empty-dropzone' : ''"
                          :style="iconGridGapStyle"
                          :disabled="!isLoggedIn || isSearching || isMobile || isSavingSort"
                          @choose="handleDragChoose"
                          @unchoose="handleDragUnchoose"
                          @start="handleDragStart"
                          @end="handleDragEnd"
                        >
                          <a
                            v-for="item in itemGroup.items"
                            :key="item.id"
                            :href="getSafeItemHref(resolveItemActiveUrl(item))"
                            :tabindex="getSafeItemHref(resolveItemActiveUrl(item)) ? undefined : 0"
                            :target="item.openMethod === 2 ? '_blank' : undefined"
                            :rel="item.openMethod === 2 ? 'noopener noreferrer' : undefined"
                            draggable="false"
                            :aria-label="item.title"
                            class="sp-item-focus-target sp-item-anchor"
                            @click="(e) => handleItemAnchorClick(e, itemGroupIndex, item)"
                            @dblclick="(e) => handleItemAnchorDblClick(e, item)"
                            @keydown="(e) => handleItemKeydown(e, itemGroupIndex, item)"
                            @contextmenu="(e) => handleContextMenu(e, itemGroupIndex, item)"
                            @touchstart.passive="(e) => handleItemTouchStart(e, item)"
                            @touchmove.passive="handleItemTouchMove"
                            @touchend="handleItemTouchEnd"
                            @touchcancel="handleItemTouchEnd"
                          >
                            <AppIcon
                              class="cursor-pointer"
                              :item-info="item"
                              :size="isMobile ? 64 : 60"
                              :icon-text-color="panelState.panelConfig.iconTextColor"
                              :icon-text-info-hide-description="panelState.panelConfig.iconTextInfoHideDescription || false"
                              :icon-text-icon-hide-title="panelState.panelConfig.iconTextIconHideTitle || false"
                              :clean-mode="isCleanMode"
                              :eager="itemGroupIndex === 0"
                              :card-style="PanelPanelConfigStyleEnum.icon"
                            />
                          </a>
                        </VueDraggable>

                        <button
                          v-if="itemGroup.items.length === 0 && isLoggedIn && !isDragging"
                          type="button"
                          class="sp-empty-add-tile"
                          :title="t('common.add')"
                          :aria-label="t('common.add')"
                          @click="handleAddItem(itemGroup.id)"
                        >
                          <SvgIcon icon="lucide:plus" class="text-[20px]" />
                        </button>
                      </div>
                    </div>
                  </div>
                </div>
              </Transition>
            </section>
          </VueDraggable>
        </main>

        <!-- 自定义页脚（经 XSS 净化） -->
        <footer v-if="safeFooterHtml" class="sp-footer" v-html="safeFooterHtml" />
      </div>
    </div>

    <!-- 左侧分组目录轨 -->
    <nav
      v-if="panelState.panelConfig.leftCatalogShow !== false && !isMobile && filterItems.length > 1"
      class="sp-left-catalog"
      :aria-label="$t('panelHome.groupCatalogAria')"
    >
      <div class="sp-catalog-track">
        <button
          v-for="group in filterItems"
          :key="`catalog-${group.id}`"
          type="button"
          class="sp-catalog-dot"
          :style="{ top: getGroupDotTop(group.id) }"
          :aria-label="group.title"
          @click="scrollToGroup(group.id)"
        >
          <span class="sp-catalog-label">{{ group.title }}</span>
        </button>
      </div>
    </nav>

    <!-- 右键菜单 -->
    <NDropdown
      placement="bottom-start"
      trigger="manual"
      :x="dropdownMenuX"
      :y="dropdownMenuY"
      :options="dropdownMenuOptions"
      :menu-props="getDropdownMenuProps"
      :show="dropdownShow"
      :on-clickoutside="onClickoutside"
      @select="handleRightMenuSelect"
    />

    <!-- 系统应用设置中心（桌面端 & 移动端通用，按需异步加载） -->
    <AppStarter v-if="appStarterMounted" v-model:visible="settingModalShow" />

    <!-- 回到顶部 -->
    <NBackTop
      :listen-to="() => scrollContainerRef"
      :right="panelState.panelConfig.rightScrollBarShow === false ? 12 : 24"
      :bottom="Math.max(16, Number(panelState.panelConfig.marginBottom ?? 35))"
      style="background-color: transparent; border: none; box-shadow: none;"
    >
      <button
        type="button"
        class="sp-backtop-btn"
        :title="$t('common.backToTop')"
        :aria-label="$t('common.backToTop')"
      >
        <SvgIcon icon="lucide:arrow-up-to-line" class="text-[17px]" />
      </button>
    </NBackTop>

    <!-- 编辑/新增站点项目弹窗（按需异步加载） -->
    <EditItem
      v-if="editItemMounted"
      v-model:visible="editItemInfoShow"
      :item-info="editItemInfoData"
      :item-group-id="currentAddItemIconGroupId"
      :group-type="currentGroupType"
      @done="handleEditSuccess"
    />

    <!-- 内嵌窗口打开弹窗 -->
    <NModal
      v-model:show="windowShow"
      :mask-closable="false"
      preset="card"
      transform-origin="center"
      class="sp-modal-card"
      style="max-width: 1020px; width: 92vw; height: 78vh; height: 78dvh;"
      :bordered="true"
      size="small"
      role="dialog"
      aria-modal="true"
    >
      <template #header>
        <div class="flex items-center gap-3 min-w-0">
          <span class="truncate font-semibold text-sm">{{ windowTitle }}</span>
          <NSpin v-if="windowIframeIsLoad" size="small" />
        </div>
      </template>
      <div class="sp-iframe-frame">
        <div v-if="windowIframeIsLoad" class="flex flex-col gap-4 p-5">
          <NSkeleton height="44px" width="100%" style="border-radius: var(--sp-ui-radius-sm);" />
          <NSkeleton height="180px" width="100%" style="border-radius: var(--sp-ui-radius-sm);" />
          <NSkeleton height="180px" width="100%" style="border-radius: var(--sp-ui-radius-sm);" />
        </div>
        <iframe
          v-show="!windowIframeIsLoad"
          id="windowIframeId"
          ref="windowIframeRef"
          :title="windowTitle || windowSrc || 'Embedded page'"
          :src="windowSrc"
          sandbox="allow-scripts allow-forms allow-popups"
          class="w-full h-full border-0"
          @load="handleWindowIframeLoad"
        />
      </div>
    </NModal>
  </div>
</template>

<style scoped>
.sp-home {
  position: relative;
  width: 100%;
  height: 100%;
  overflow: hidden;
  -webkit-touch-callout: none;
  background-color: var(--sp-canvas);
  color: var(--sp-ink);
}

.sp-skip-link {
  position: fixed;
  top: 10px;
  left: 10px;
  z-index: 10000;
  padding: 8px 14px;
  border-radius: var(--sp-ui-radius-sm);
  background-color: var(--sp-surface);
  color: var(--sp-ink);
  border: 1px solid var(--sp-accent);
  box-shadow: var(--sp-shadow-md);
  font-size: 13px;
  font-weight: 600;
  text-decoration: none;
  transform: translateY(-200%);
  opacity: 0;
  pointer-events: none;
  transition: transform var(--sp-dur-fast) var(--sp-ease), opacity var(--sp-dur-fast) var(--sp-ease);
}

.sp-skip-link:focus-visible {
  transform: translateY(0);
  opacity: 1;
  pointer-events: auto;
}

.sp-content-wrap:focus {
  outline: none;
}

.sp-home.is-wallpaper-canvas {
  background-color: #111318;
  color: var(--sp-bg-text);
}

.sp-wallpaper-layer {
  position: absolute;
  inset: -160px;
  background-repeat: no-repeat;
  background-size: cover;
  background-position: center;
  transform: translateZ(0);
  will-change: transform;
  pointer-events: none;
}

.sp-wallpaper-mask {
  position: absolute;
  inset: 0;
  background-color: var(--sp-wallpaper-mask-bg, rgba(0, 0, 0, 0));
  transform: translateZ(0);
  contain: strict;
  pointer-events: none;
  transition: background-color 220ms var(--sp-ease);
}

.sp-scroll-stage {
  position: absolute;
  inset: 0;
  overflow-y: auto;
  overflow-x: hidden;
}

.sp-scroll-stage.show-native-scrollbar {
  overflow-y: scroll;
  scrollbar-gutter: stable;
}

.sp-main-container {
  margin-left: auto;
  margin-right: auto;
  box-sizing: border-box;
}

/* 顶部 Hero */
.sp-hero {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.sp-hero-brand {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 16px;
}

.sp-brand-title {
  margin: 0;
  font-size: var(--sp-hero-title-size, 28px);
  font-weight: var(--sp-hero-title-weight, 600);
  letter-spacing: -0.025em;
  line-height: 1.1;
  user-select: text;
}

.sp-brand-title.is-editable {
  cursor: text;
}

.sp-brand-title-editor {
  position: relative;
  display: inline-grid;
  align-items: center;
  max-width: min(420px, 72vw);
  font-size: var(--sp-hero-title-size, 28px);
  font-weight: var(--sp-hero-title-weight, 600);
  letter-spacing: -0.025em;
  line-height: 1.1;
}

.sp-brand-title-editor.is-error,
.sp-group-title-editor.is-error {
  border-radius: var(--sp-ui-radius-xs);
  outline: 1.5px solid var(--sp-field-warn);
  outline-offset: 2px;
  background-color: var(--sp-field-warn-bg);
  box-shadow: 0 0 0 4px var(--sp-field-warn-ring);
}

.sp-brand-title-mirror,
.sp-brand-title-input {
  grid-area: 1 / 1;
  font-family: inherit;
  font-size: inherit;
  font-weight: inherit;
  letter-spacing: inherit;
  line-height: inherit;
}

.sp-brand-title-mirror {
  visibility: hidden;
  white-space: pre;
  padding-right: 2px;
  pointer-events: none;
}

.sp-brand-title-input {
  width: 0;
  min-width: 100%;
  margin: 0;
  padding: 0;
  border: none;
  border-radius: 0;
  background: transparent;
  box-shadow: none;
  color: inherit;
  caret-color: currentColor;
  outline: none;
  user-select: text;
}

.sp-brand-title-input:focus,
.sp-brand-title-input:focus-visible {
  border: none;
  background: transparent;
  box-shadow: none;
  outline: none;
}

.sp-brand-title-input:disabled {
  opacity: 0.7;
  cursor: wait;
}

.sp-home.is-clean-canvas .sp-brand-title,
.sp-home.is-clean-canvas .sp-brand-title-editor {
  color: var(--sp-ink);
}

.sp-home.is-wallpaper-canvas .sp-brand-title,
.sp-home.is-wallpaper-canvas .sp-brand-title-editor,
.sp-home.is-wallpaper-canvas .sp-brand-clock {
  color: var(--sp-bg-text);
  text-shadow: none;
}

.sp-brand-sep {
  width: var(--sp-hero-sep-width, 1px);
  height: calc(max(var(--sp-hero-title-size, 28px), var(--sp-hero-time-size, 28px)) * 0.7857);
  border-radius: 999px;
  background-color: var(--sp-border-strong);
  flex-shrink: 0;
}

.sp-home.is-wallpaper-canvas .sp-brand-sep {
  background-color: var(--sp-bg-sep);
}

/* 顶部单行一体化导航栏（PC：左页签 / 中搜索 / 右横向主题与设置；移动：左页签 / 右搜索图标与横向主题设置） */
.sp-topbar {
  --sp-topbar-h: 42px;
  --sp-topbar-inset: 5px;
  position: relative;
  width: 100%;
  min-height: var(--sp-topbar-h);
  display: grid;
  grid-template-columns: 1fr minmax(0, 560px) 1fr;
  align-items: center;
  gap: 16px;
  z-index: 30;
}

@media (max-width: 960px) {
  .sp-topbar:not(.is-mobile) {
    grid-template-columns: auto minmax(0, 1fr) auto;
    gap: 12px;
  }
}

.sp-topbar.is-mobile {
  --sp-topbar-h: 40px;
  --sp-topbar-inset: 5px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.sp-topbar-left {
  grid-column: 1;
  justify-self: start;
  display: flex;
  align-items: center;
  flex-shrink: 0;
  transition: opacity 150ms var(--sp-ease);
}

.sp-topbar.is-mobile-search-open .sp-topbar-left,
.sp-topbar.is-mobile-tools-open .sp-topbar-left {
  opacity: 0;
  pointer-events: none;
}

.sp-topbar-center {
  grid-column: 2;
  width: 100%;
  min-width: 0;
}

.sp-topbar-right {
  grid-column: 3;
  justify-self: end;
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.sp-top-search-btn {
  width: var(--sp-topbar-h);
  height: var(--sp-topbar-h);
  border-radius: var(--sp-ui-radius);
  border: none;
  background-color: var(--sp-search-surface-bg);
  color: var(--sp-search-surface-ink);
  backdrop-filter: var(--sp-search-surface-blur);
  box-shadow: var(--sp-control-rest-shadow, none);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  flex-shrink: 0;
  transition: box-shadow var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease),
              opacity 140ms var(--sp-ease);
}

.sp-top-search-btn:hover {
  background-color: var(--sp-search-surface-bg-hover);
  box-shadow: var(--sp-control-hover-glow);
  color: var(--sp-hover-text-on-surface);
}

.sp-top-search-btn.is-hidden {
  opacity: 0;
  pointer-events: none;
}

.sp-top-tool-group {
  height: var(--sp-topbar-h);
  display: inline-flex;
  flex-direction: row;
  align-items: center;
  padding: var(--sp-topbar-inset, 5px);
  gap: 2px;
  border-radius: var(--sp-ui-radius);
  border: none;
  background-color: var(--sp-search-surface-bg);
  backdrop-filter: var(--sp-search-surface-blur);
  box-shadow: var(--sp-control-rest-shadow, none);
  box-sizing: border-box;
  transition: box-shadow var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-top-tool-group:hover {
  background-color: var(--sp-search-surface-bg-hover);
  box-shadow: var(--sp-control-hover-glow);
}

.sp-top-tool-group.is-hidden {
  opacity: 0;
  pointer-events: none;
}

.sp-mobile-search-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 80px;
  height: var(--sp-topbar-h);
  z-index: 35;
}

.sp-mobile-tools-overlay {
  position: absolute;
  top: 0;
  right: 0;
  height: var(--sp-topbar-h);
  z-index: 36;
  display: flex;
  align-items: center;
  justify-content: flex-end;
}

.sp-mobile-tools-expanded-group {
  gap: 3px;
}

.sp-mobile-search-slide-enter-active,
.sp-mobile-search-slide-leave-active {
  transition: clip-path 220ms var(--sp-ease), opacity 160ms var(--sp-ease);
}

.sp-mobile-search-slide-enter-from,
.sp-mobile-search-slide-leave-to {
  clip-path: inset(0 0 0 100% round var(--sp-ui-radius));
  opacity: 0;
}

.sp-mobile-search-slide-enter-to,
.sp-mobile-search-slide-leave-from {
  clip-path: inset(0 0 0 0 round var(--sp-ui-radius));
  opacity: 1;
}

/* 分类分段切换器 */
.sp-mode-switcher {
  height: var(--sp-topbar-h);
  display: inline-flex;
  align-items: center;
  padding: var(--sp-topbar-inset, 5px);
  gap: 2px;
  border-radius: var(--sp-ui-radius);
  border: none;
  background-color: var(--sp-tabs-surface-bg);
  backdrop-filter: var(--sp-tabs-surface-blur);
  box-shadow: var(--sp-control-rest-shadow, none);
  box-sizing: border-box;
  transition: box-shadow var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-mode-switcher:hover {
  background-color: var(--sp-tabs-surface-bg-hover);
  box-shadow: var(--sp-control-hover-glow);
}

.sp-mode-tab {
  height: 100%;
  border: none;
  background: transparent;
  padding: 0 16px;
  border-radius: max(0px, calc(var(--sp-ui-radius) - var(--sp-topbar-inset, 5px)));
  font-size: 13px;
  font-weight: 500;
  color: var(--sp-tabs-surface-ink);
  cursor: pointer;
  white-space: nowrap;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: background-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease);
}

.sp-mode-tab:hover {
  color: var(--sp-tabs-surface-ink-hover);
}

.sp-mode-tab.is-active {
  background-color: var(--sp-tabs-active-bg);
  color: var(--sp-tabs-active-ink);
  font-weight: 600;
  box-shadow: none;
}

.sp-mode-tab.is-active:hover {
  color: var(--sp-hover-text-on-surface);
}

/* 骨架与空态 */
.sp-loading-sections :deep(.n-skeleton) {
  --n-color-start: var(--sp-icon-skeleton-bg) !important;
  --n-color-end: var(--sp-icon-skeleton-bg-end) !important;
}

.sp-skeleton-group-header {
  gap: 8px;
  min-height: 24px;
  padding: 0;
  margin: 0 0 14px 0;
  cursor: default;
}

.sp-skeleton-compact-tile {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  width: 100%;
}

.sp-skeleton-compact-title {
  margin: 2px 0;
  border-radius: 4px;
}

.sp-empty-state {
  margin-top: 48px;
  padding: 40px 20px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  font-size: 13px;
  color: var(--sp-ink-muted);
}

.sp-home.is-wallpaper-canvas .sp-empty-state {
  color: var(--sp-bg-text-muted);
  text-shadow: none;
}

/* 分组区块 */
.sp-group-list {
  display: block;
}

.sp-group-section {
  position: relative;
}

.sp-group-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  min-height: 24px;
  margin-bottom: 14px;
  cursor: pointer;
  user-select: none;
  transition: margin-bottom 200ms var(--sp-ease);
}

.sp-group-header.is-collapsed {
  margin-bottom: 0;
}

.sp-group-header.is-editing {
  cursor: default;
}

.sp-group-title-wrap {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  flex-shrink: 1;
}

.sp-group-title-trigger {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  min-width: 0;
}

.sp-group-title-trigger.sp-group-drag-handle {
  cursor: move;
  touch-action: none;
  user-select: none;
}

.sp-group-drag-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 15px;
  height: 15px;
  margin-left: -2px;
  border: none;
  background: transparent;
  box-shadow: none;
  color: var(--sp-ink-secondary);
  opacity: 0.45;
  flex-shrink: 0;
  transition: opacity var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease);
}

.sp-group-drag-svg {
  display: block;
  width: 15px;
  height: 15px;
  font-size: 15px;
}

.sp-group-drag-icon.is-disabled {
  opacity: 0.28;
  cursor: not-allowed;
}

.sp-group-section:hover .sp-group-drag-icon:not(.is-disabled),
.sp-group-header:focus-within .sp-group-drag-icon:not(.is-disabled) {
  opacity: 0.78;
}

.sp-group-title-trigger.sp-group-drag-handle:hover .sp-group-drag-icon:not(.is-disabled) {
  opacity: 1;
  color: var(--sp-ink);
}

.sp-home.is-wallpaper-canvas .sp-group-drag-icon {
  color: var(--sp-bg-text-muted);
}

.sp-home.is-wallpaper-canvas .sp-group-title-trigger.sp-group-drag-handle:hover .sp-group-drag-icon:not(.is-disabled) {
  color: var(--sp-bg-text);
}

.sp-group-title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  letter-spacing: -0.01em;
  line-height: 1.25;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sp-home.is-clean-canvas .sp-group-title,
.sp-home.is-clean-canvas .sp-group-title-editor {
  color: var(--sp-ink);
}

.sp-home.is-wallpaper-canvas .sp-group-title,
.sp-home.is-wallpaper-canvas .sp-group-title-editor {
  color: var(--sp-bg-text);
  text-shadow: none;
}

.sp-group-title-editor {
  position: relative;
  display: inline-grid;
  align-items: center;
  max-width: min(280px, 56vw);
  font-size: 16px;
  font-weight: 600;
  letter-spacing: -0.01em;
  line-height: 1.25;
}

.sp-group-title-mirror,
.sp-group-title-input {
  grid-area: 1 / 1;
  font-family: inherit;
  font-size: inherit;
  font-weight: inherit;
  letter-spacing: inherit;
  line-height: inherit;
}

.sp-group-title-mirror {
  visibility: hidden;
  white-space: pre;
  padding-right: 2px;
  pointer-events: none;
}

.sp-group-title-input {
  width: 0;
  min-width: 100%;
  margin: 0;
  padding: 0;
  border: none;
  border-radius: 0;
  background: transparent;
  box-shadow: none;
  color: inherit;
  caret-color: currentColor;
  outline: none;
  user-select: text;
}

.sp-group-title-input:focus,
.sp-group-title-input:focus-visible {
  border: none;
  background: transparent;
  box-shadow: none;
  outline: none;
}

.sp-group-title-input:disabled {
  opacity: 0.7;
  cursor: wait;
}

.sp-group-count {
  font-size: 12px;
  line-height: 1;
  padding: 3px 8px;
  border-radius: var(--sp-ui-radius-pill);
  background-color: var(--sp-control-bg);
  border: none;
  box-shadow: var(--sp-control-rest-shadow, none);
  color: var(--sp-control-ink-secondary);
  flex-shrink: 0;
}

.sp-group-hover-actions {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  flex-shrink: 0;
  opacity: 0;
  pointer-events: none;
  transform: translateX(-3px);
  transition: opacity var(--sp-dur-fast) var(--sp-ease),
              transform var(--sp-dur-fast) var(--sp-ease);
}

.sp-group-section:hover .sp-group-hover-actions,
.sp-group-header:focus-within .sp-group-hover-actions,
.sp-group-hover-actions.is-visible {
  opacity: 1;
  pointer-events: auto;
  transform: translateX(0);
}

.sp-group-action-btn,
.sp-group-collapse-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  padding: 0;
  border-radius: var(--sp-ui-radius-xs);
  border: none;
  background: transparent;
  color: var(--sp-ink-secondary);
  cursor: pointer;
  flex-shrink: 0;
  transition: opacity var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease);
}

.sp-group-action-btn:not(:disabled):hover,
.sp-group-collapse-btn:hover {
  background-color: var(--sp-control-bg);
  color: var(--sp-hover-text-on-surface);
  border: none;
  box-shadow: none;
}

.sp-group-action-btn:disabled {
  opacity: 0.32;
  cursor: not-allowed;
  background: transparent;
  box-shadow: none;
}

.sp-group-collapse-btn {
  opacity: 0.56;
}

.sp-group-collapse-btn.is-collapsed {
  opacity: 0.84;
}

.sp-group-section:hover .sp-group-collapse-btn,
.sp-group-header:focus-within .sp-group-collapse-btn,
.sp-group-collapse-btn:focus-visible {
  opacity: 1;
}

.sp-group-collapse-icon {
  width: 16px;
  height: 16px;
  transition: transform 200ms var(--sp-ease);
}

.sp-group-collapse-btn.is-collapsed .sp-group-collapse-icon {
  transform: rotate(180deg);
}

.sp-home.is-wallpaper-canvas .sp-group-action-btn,
.sp-home.is-wallpaper-canvas .sp-group-collapse-btn {
  color: var(--sp-bg-text-muted);
}

.sp-home.is-wallpaper-canvas .sp-group-action-btn:not(:disabled):hover,
.sp-home.is-wallpaper-canvas .sp-group-collapse-btn:hover {
  background-color: var(--sp-control-bg);
  color: var(--sp-hover-text-on-surface);
  border: none;
  box-shadow: none;
}

.sp-group-body {
  position: relative;
}

:deep(.sp-group-drag-fallback) {
  opacity: 0.78 !important;
  pointer-events: none !important;
  z-index: 9999 !important;
}

:deep(.sp-group-drag-ghost) {
  opacity: 0.36;
  border-radius: var(--sp-ui-radius);
  outline: 1.5px dashed var(--sp-accent);
  outline-offset: 6px;
  background-color: var(--sp-accent-tint);
}

:deep(.sp-group-drag-chosen) {
  opacity: 0.96;
}

:deep(.sp-group-drag-active) {
  opacity: 0.92;
}

/* 长按跨组拖拽反馈 */
.sp-icon-info-grid.is-empty-dropzone,
.sp-icon-compact-grid.is-empty-dropzone,
.sp-webpage-list.is-empty-dropzone {
  min-height: 76px;
  border-radius: var(--sp-ui-radius);
  border: 1px dashed var(--sp-accent);
  background-color: var(--sp-accent-tint);
}

:deep(.sp-drag-ghost) {
  opacity: 0.32;
}

:deep(.sp-drag-chosen) {
  transform: scale(1.03);
  cursor: move !important;
}

:deep(.sp-drag-active) {
  opacity: 0.94;
}

/* 网站导航网格 */
.sp-icon-info-grid {
  width: 100%;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(218px, 1fr));
  row-gap: var(--sp-icon-row-gap, 15px);
  column-gap: var(--sp-icon-col-gap, 15px);
}

.sp-icon-compact-grid {
  --sp-compact-tile-w: 84px;
  --sp-compact-box-w: 60px;
  width: calc(100% + var(--sp-compact-tile-w) - var(--sp-compact-box-w));
  margin-left: calc((var(--sp-compact-box-w) - var(--sp-compact-tile-w)) / 2);
  display: grid;
  grid-template-columns: repeat(auto-fill, var(--sp-compact-tile-w));
  justify-content: space-between;
  row-gap: var(--sp-icon-row-gap, 15px);
  column-gap: var(--sp-icon-col-gap, 15px);
}

.sp-empty-add-card {
  min-height: 70px;
  width: 100%;
  border-radius: var(--sp-ui-radius);
  border: none;
  background-color: var(--sp-icon-surface-bg);
  backdrop-filter: var(--sp-icon-surface-blur);
  box-shadow: var(--sp-control-rest-shadow, none);
  color: var(--sp-icon-surface-ink-secondary);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  font-size: 13px;
  cursor: pointer;
  transition: box-shadow var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease);
}

.sp-empty-add-card:hover {
  background-color: var(--sp-icon-surface-bg-hover);
  box-shadow: var(--sp-control-hover-glow);
  color: var(--sp-hover-text-on-surface);
}

.sp-empty-add-tile {
  width: 60px;
  height: 60px;
  margin: 0 auto;
  border-radius: var(--sp-ui-radius);
  border: none;
  background-color: var(--sp-icon-surface-bg);
  backdrop-filter: var(--sp-icon-surface-blur);
  box-shadow: var(--sp-control-rest-shadow, none);
  color: var(--sp-icon-surface-ink-secondary);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: box-shadow var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease);
}

.sp-empty-add-tile:hover {
  background-color: var(--sp-icon-surface-bg-hover);
  box-shadow: var(--sp-control-hover-glow);
  color: var(--sp-hover-text-on-surface);
}

/* 网页收藏列表 */
.sp-webpage-list {
  width: 100%;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  overflow: visible;
}

.sp-webpage-list.is-scrollable {
  width: calc(100% + 20px);
  margin: -10px;
  padding: 10px;
  max-height: 540px;
  overflow-y: auto;
  overflow-x: hidden;
}

.sp-webpage-row {
  position: relative;
  z-index: 0;
  display: flex;
  align-items: center;
  gap: 8px;
  min-height: 44px;
  padding: 0 14px;
  border-radius: var(--sp-ui-radius-sm);
  border: none;
  background-color: var(--sp-icon-surface-bg);
  color: var(--sp-icon-surface-ink);
  backdrop-filter: var(--sp-icon-surface-blur);
  box-shadow: var(--sp-control-rest-shadow, none);
  flex-shrink: 0;
  transition: box-shadow var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease);
}

.sp-webpage-link {
  flex: 1;
  min-width: 0;
  min-height: 44px;
  display: flex;
  align-items: center;
  gap: 10px;
  color: inherit;
  text-decoration: none;
  cursor: pointer;
}

.sp-webpage-link:focus-visible {
  border-radius: var(--sp-ui-radius-xs);
}

.sp-webpage-row:hover {
  z-index: 2;
  background-color: var(--sp-icon-surface-bg-hover);
  box-shadow: var(--sp-control-hover-glow);
  color: var(--sp-hover-text-on-surface);
}

.sp-webpage-indicator {
  width: 6px;
  height: 6px;
  border-radius: var(--sp-ui-radius-pill);
  background-color: var(--sp-border-strong);
  flex-shrink: 0;
}

.sp-webpage-row.is-pinned .sp-webpage-indicator {
  background-color: var(--sp-accent);
}

.sp-webpage-main {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 8px;
}

.sp-webpage-title {
  flex: 0 1 auto;
  min-width: 0;
  font-size: 14.5px;
  line-height: 1.45;
  text-align: left;
}

.sp-pin-badge {
  font-size: 11px;
  padding: 2px 7px;
  border-radius: var(--sp-ui-radius-pill);
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
  font-weight: 500;
  flex-shrink: 0;
}

.sp-webpage-row-actions {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  opacity: 0;
  transition: opacity var(--sp-dur-fast) var(--sp-ease);
}

.sp-item-focus-target {
  border-radius: var(--sp-ui-radius);
}

.sp-item-anchor {
  display: block;
  color: inherit;
  text-decoration: none;
}

.sp-webpage-row:hover .sp-webpage-row-actions,
.sp-webpage-row:focus-within .sp-webpage-row-actions {
  opacity: 1;
}

.sp-row-action-btn {
  width: 26px;
  height: 26px;
  border: none;
  border-radius: var(--sp-ui-radius-xs);
  background-color: var(--sp-control-subtle);
  color: var(--sp-icon-surface-ink-secondary);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: background-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease);
}

.sp-row-action-btn:hover {
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
  border: none;
  box-shadow: none;
}

.sp-row-action-btn.is-danger:hover {
  color: var(--sp-crimson);
  background-color: rgba(185, 28, 28, 0.1);
  border: none;
  box-shadow: none;
}

.sp-empty-add-row {
  width: 44px;
  height: 44px;
  padding: 0;
  border-radius: var(--sp-ui-radius-sm);
  border: none;
  background-color: var(--sp-icon-surface-bg);
  backdrop-filter: var(--sp-icon-surface-blur);
  box-shadow: var(--sp-control-rest-shadow, none);
  color: var(--sp-icon-surface-ink-secondary);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: box-shadow var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease);
}

.sp-empty-add-row:hover {
  background-color: var(--sp-icon-surface-bg-hover);
  box-shadow: var(--sp-control-hover-glow);
  color: var(--sp-hover-text-on-surface);
}

/* 排序保存条 */
.sp-sort-bar {
  margin-top: 12px;
  padding-top: 10px;
  border-top: 1px solid var(--sp-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.sp-sort-hint {
  font-size: 12px;
  color: var(--sp-ink-secondary);
}

.sp-home.is-wallpaper-canvas .sp-sort-hint {
  color: var(--sp-bg-text-muted);
}

/* 左侧分组目录 */
.sp-left-catalog {
  position: fixed;
  left: 10px;
  top: 20px;
  bottom: 20px;
  z-index: 20;
  display: flex;
  align-items: stretch;
}

.sp-catalog-track {
  height: 100%;
  width: 14px;
  position: relative;
  border: none;
  border-radius: var(--sp-ui-radius-pill);
  background-color: var(--sp-control-subtle);
}

.sp-catalog-dot {
  position: absolute;
  left: 50%;
  transform: translate(-50%, -50%);
  width: 8px;
  height: 8px;
  padding: 0;
  border: none;
  border-radius: var(--sp-ui-radius-pill);
  background-color: var(--sp-ink-muted);
  cursor: pointer;
  user-select: none;
  transition: background-color var(--sp-dur-fast) var(--sp-ease), box-shadow var(--sp-dur-fast) var(--sp-ease);
}

/* 保持 8px 视觉圆点的同时，通过透明伪元素将点击热区扩展至 24x24px（WCAG 2.5.8） */
.sp-catalog-dot::before {
  content: '';
  position: absolute;
  inset: -8px;
  border-radius: 50%;
}

.sp-home.is-wallpaper-canvas .sp-catalog-dot {
  background-color: var(--sp-bg-text-muted);
}

.sp-catalog-dot:hover {
  background-color: var(--sp-accent);
  box-shadow: var(--sp-control-hover-glow);
}

.sp-catalog-label {
  position: absolute;
  left: 16px;
  top: 50%;
  transform: translateY(-50%);
  background-color: var(--sp-control-bg);
  color: var(--sp-control-ink);
  border: none;
  backdrop-filter: var(--sp-control-blur);
  box-shadow: var(--sp-control-rest-shadow, none);
  border-radius: var(--sp-ui-radius-sm);
  padding: 4px 10px;
  font-size: 12px;
  white-space: nowrap;
  opacity: 0;
  pointer-events: none;
  transition: opacity var(--sp-dur-fast) var(--sp-ease);
}

.sp-catalog-dot:hover .sp-catalog-label,
.sp-catalog-dot:focus-visible .sp-catalog-label {
  opacity: 1;
}

/* 顶栏右侧操作按钮 & 回到顶部 */
.sp-tool-btn,
.sp-backtop-btn {
  width: calc(var(--sp-topbar-h, 42px) - var(--sp-topbar-inset, 5px) * 2);
  height: calc(var(--sp-topbar-h, 42px) - var(--sp-topbar-inset, 5px) * 2);
  border: none;
  border-radius: max(0px, calc(var(--sp-ui-radius) - var(--sp-topbar-inset, 5px)));
  background: transparent;
  color: var(--sp-search-surface-ink);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: background-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease),
              box-shadow var(--sp-dur-fast) var(--sp-ease);
}

.sp-tool-btn.sp-theme-trigger {
  width: 46px;
  padding: 0 5px;
  gap: 2px;
}

.sp-topbar.is-mobile .sp-topbar-right {
  gap: 6px;
}

.sp-topbar.is-mobile .sp-tool-btn.sp-theme-trigger {
  width: 44px;
}

.sp-lang-trigger-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 17px;
  height: 17px;
  font-size: 13.5px;
  font-weight: 600;
  line-height: 1;
  flex-shrink: 0;
}

.sp-lang-trigger-badge.is-latin {
  font-size: 11.5px;
  font-weight: 700;
  letter-spacing: -0.02em;
}

.sp-network-trigger.is-custom-slot {
  color: var(--sp-accent);
  gap: 4px;
}

:global(.sp-network-icon-wrap) {
  position: relative;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

:global(.sp-network-badge) {
  position: absolute;
  right: -5px;
  bottom: -4px;
  min-width: 14px;
  height: 14px;
  padding: 0 3px;
  border-radius: 999px;
  background-color: var(--sp-accent);
  color: #ffffff;
  font-size: 10px;
  font-weight: 700;
  line-height: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  text-align: center;
  box-sizing: border-box;
}

:global(.dark .sp-network-badge) {
  color: #0a0d12;
}

.sp-tool-btn:hover {
  background-color: var(--sp-search-surface-subtle);
  color: var(--sp-hover-text-on-surface);
}

.sp-tool-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.sp-tool-btn:disabled:hover {
  background-color: transparent;
  color: var(--sp-search-surface-ink);
}

.sp-collapse-all-icon {
  width: 17px;
  height: 17px;
  display: block;
  transition: transform 200ms var(--sp-ease);
}

.sp-collapse-all-btn.is-collapsed .sp-collapse-all-icon {
  transform: rotate(180deg);
}

.sp-tool-btn.is-accent {
  color: var(--sp-accent);
  background-color: var(--sp-accent-tint);
}

.sp-backtop-btn {
  width: 38px;
  height: 38px;
  border: none;
  background-color: var(--sp-search-surface-bg);
  backdrop-filter: var(--sp-search-surface-blur);
  box-shadow: var(--sp-control-rest-shadow, none);
  border-radius: var(--sp-ui-radius);
}

.sp-backtop-btn:hover {
  background-color: var(--sp-search-surface-bg-hover);
  box-shadow: var(--sp-control-hover-glow);
  color: var(--sp-hover-text-on-surface);
}

@media (hover: none) {
  .sp-top-search-btn:hover,
  .sp-top-tool-group:hover,
  .sp-backtop-btn:hover {
    background-color: var(--sp-search-surface-bg);
    box-shadow: var(--sp-control-rest-shadow, none);
  }

  .sp-mode-switcher:hover {
    background-color: var(--sp-tabs-surface-bg);
    box-shadow: var(--sp-control-rest-shadow, none);
  }

  .sp-empty-add-card:hover,
  .sp-empty-add-tile:hover,
  .sp-empty-add-row:hover,
  .sp-webpage-row:hover {
    background-color: var(--sp-icon-surface-bg);
    box-shadow: var(--sp-control-rest-shadow, none);
  }

  .sp-group-action-btn:hover,
  .sp-group-collapse-btn:hover,
  .sp-row-action-btn:hover {
    background-color: transparent;
    box-shadow: none;
  }
}

.sp-footer {
  margin-top: 32px;
  text-align: center;
  font-size: 12px;
  color: var(--sp-ink-muted);
}

.sp-home.is-wallpaper-canvas .sp-footer {
  color: var(--sp-bg-text-muted);
}

.sp-iframe-frame {
  width: 100%;
  height: 100%;
  border-radius: var(--sp-ui-radius);
  overflow: hidden;
  border: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
}

/* 移动端适配 */
@media (max-width: 640px) {
  /* 4 个 64px 图标共占 256px，将剩余宽度均分为 5 份：左边距 = 3 个图标间距 = 右边距 */
  .sp-main-container {
    --sp-mobile-edge: max(10px, calc((100vw - 256px) / 5));
    padding-left: var(--sp-mobile-edge);
    padding-right: var(--sp-mobile-edge);
  }

  .sp-mode-tab {
    padding: 0 11px;
    font-size: 12.5px;
  }

  .sp-hero-brand {
    gap: 10px;
  }

  .sp-brand-title,
  .sp-brand-title-editor {
    font-size: clamp(14px, calc(var(--sp-hero-title-size, 28px) * 0.7857), 44px);
  }

  .sp-brand-sep {
    height: clamp(12px, calc(max(var(--sp-hero-title-size, 28px), var(--sp-hero-time-size, 28px)) * 0.62), 36px);
  }

  .sp-icon-info-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    row-gap: var(--sp-icon-row-gap, 8px);
    column-gap: min(var(--sp-icon-col-gap, 8px), 24px);
  }

  .sp-icon-compact-grid {
    --sp-compact-tile-w: 80px;
    --sp-compact-box-w: 64px;
    width: calc(100% + var(--sp-compact-tile-w) - var(--sp-compact-box-w));
    margin-left: calc((var(--sp-compact-box-w) - var(--sp-compact-tile-w)) / 2);
    grid-template-columns: repeat(4, var(--sp-compact-tile-w));
    justify-content: space-between;
    row-gap: var(--sp-icon-row-gap, 12px);
    column-gap: 0;
  }

  .sp-empty-add-tile {
    width: 64px;
    height: 64px;
  }

  .sp-skeleton-compact-tile {
    gap: 7px;
  }

  .sp-webpage-list.is-scrollable {
    width: 100%;
    margin: 0;
    padding: 0;
    max-height: 520px;
  }
}

@media (max-width: 360px) {
  .sp-icon-compact-grid {
    --sp-compact-tile-w: 72px;
  }
}

/* 右键多链接菜单行 & 主题下拉菜单行（渲染于 body teleport 内） */
:global(.sp-theme-menu-row) {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 108px;
}

:global(.sp-network-menu-row) {
  gap: 10px;
}

:global(.n-dropdown-menu .n-dropdown-option .n-dropdown-option-body.sp-menu-link-option .n-dropdown-option-body__label) {
  display: flex !important;
  align-items: center !important;
  flex: 1 1 auto !important;
  min-width: 0 !important;
}

:global(.n-dropdown-menu .n-dropdown-option .n-dropdown-option-body.sp-menu-link-option .n-dropdown-option-body__suffix) {
  display: none !important;
  width: 0 !important;
  min-width: 0 !important;
  padding: 0 !important;
}

:global(.sp-menu-link-row) {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  min-width: 148px;
  padding-right: 4px;
  box-sizing: border-box;
}

:global(.sp-menu-link-text) {
  flex: 1;
  min-width: 0;
  max-width: 200px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

:global(.sp-menu-copy-btn) {
  width: 24px;
  height: 24px;
  margin-left: auto;
  margin-right: 0;
  border: none;
  border-radius: var(--sp-ui-radius-xs);
  background: transparent;
  color: var(--sp-ink-muted);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  cursor: pointer;
  transition: background-color var(--sp-dur-fast) var(--sp-ease), color var(--sp-dur-fast) var(--sp-ease);
}

:global(.sp-menu-copy-btn:hover) {
  background-color: var(--sp-subtle);
  color: var(--sp-ink);
}

:global(.sp-menu-group-row) {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 132px;
  max-width: 210px;
}

:global(.sp-menu-group-text) {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

:global(.sp-move-submenu) {
  max-height: min(62vh, 360px);
  max-height: min(62dvh, 360px);
  overflow-y: auto;
}

/* 滚动条统一视觉（标准 scrollbar-color 优先，保持 auto 宽度确保滑块可操作，旧版 WebKit 回退隔离至 @supports 避免冲突） */
:global(.show-native-scrollbar) {
  scrollbar-width: auto;
  scrollbar-color: var(--sp-scrollbar-thumb) transparent;
}

@supports not (scrollbar-color: auto) {
  :global(.show-native-scrollbar::-webkit-scrollbar) {
    width: 10px;
  }

  :global(.show-native-scrollbar::-webkit-scrollbar-track) {
    background: transparent;
  }

  :global(.show-native-scrollbar::-webkit-scrollbar-thumb) {
    background: var(--sp-scrollbar-thumb);
    border-radius: var(--sp-ui-radius-pill);
    border: 2px solid transparent;
    background-clip: content-box;
  }

  :global(.show-native-scrollbar::-webkit-scrollbar-thumb:hover) {
    background: var(--sp-scrollbar-thumb-hover);
    background-clip: content-box;
  }
}

:global(.hide-native-scrollbar) {
  scrollbar-width: none;
}

@supports not (scrollbar-width: none) {
  :global(.hide-native-scrollbar::-webkit-scrollbar) {
    width: 0;
    height: 0;
  }
}
</style>
