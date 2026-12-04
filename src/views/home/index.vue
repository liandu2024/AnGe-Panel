<script setup lang="ts">
import { VueDraggable } from 'vue-draggable-plus'
import type { DropdownOption } from 'naive-ui'
import { NBackTop, NDropdown, NEllipsis, NModal, NSkeleton, NSpin, useDialog, useMessage } from 'naive-ui'
import { computed, defineAsyncComponent, h, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import AppIcon from './components/AppIcon/index.vue'
import { Clock, SearchBox } from '@/components/deskModule'
import { SvgIcon, SvgIconOnline } from '@/components/common'
import { deletes, edit, getListWithGroups, saveSort } from '@/api/panel/itemIcon'
import { isSafeNavigationUrl, resetMobileViewportScale, sanitizeFooterHtml, setTitle, updateLocalUserInfo } from '@/utils/cmn'
import { useAppStore, useAuthStore, usePanelState } from '@/store'
import { resolveBackgroundImageSrc } from '@/store/modules/panel/helper'
import { PanelPanelConfigStyleEnum } from '@/enums'
import { VisitMode } from '@/enums/auth'
import { router } from '@/router'
import { t } from '@/locales'

interface ItemGroup extends Panel.ItemIconGroup {
  hoverStatus: boolean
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
const groupRefs = ref<Record<number, HTMLElement | null>>({})
const groupDotMap = ref<Record<number, number>>({})
const isMobile = ref(false)
const isLoading = ref(false)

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

const settingModalShow = ref(false)
const appStarterMounted = ref(false)
const websiteTabRef = ref<HTMLButtonElement | null>(null)
const webpageTabRef = ref<HTMLButtonElement | null>(null)
const mobileSearchExpanded = ref(false)
const mobileSearchBoxRef = ref<{ focus?: () => void } | null>(null)
const items = ref<ItemGroup[]>([])
const filterItems = ref<ItemGroup[]>([])
const currentGroupType = ref<'website' | 'webpage'>(loadSavedGroupType())
const currentSearchKeyword = ref('')
let loadSeq = 0
let resizeRafId: number | null = null

const isLoggedIn = computed(() => authStore.visitMode === VisitMode.VISIT_MODE_LOGIN)
const isCleanMode = computed(() => panelState.panelConfig.cleanCanvasMode === true)
const effectiveBackgroundSrc = computed(() => resolveBackgroundImageSrc(panelState.panelConfig.backgroundImageSrc))
const isSearching = computed(() => currentSearchKeyword.value.trim() !== '' && Boolean(panelState.panelConfig.searchBoxSearchIcon))
const dragGroupName = computed(() => `panel-items-${currentGroupType.value}`)
const safeFooterHtml = computed(() => sanitizeFooterHtml(panelState.panelConfig.footerHtml || ''))
const isDragging = ref(false)
let dragResetTimer: ReturnType<typeof setTimeout> | null = null
let touchLongPressTimer: ReturnType<typeof setTimeout> | null = null
let resetLongPressFlagTimer: ReturnType<typeof setTimeout> | null = null
let touchStartX = 0
let touchStartY = 0
let touchLongPressTriggered = false
let suppressClickUntil = 0
let suppressOutsideClickUntil = 0
let suppressOutsideCloseUntil = 0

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

function handleDocumentTouchStartCapture() {
  if (dropdownShow.value && !touchLongPressTriggered) {
    // 松手后用户发起全新一次触摸时，立即解除防误关窗口，点击菜单外空白处可即时关闭
    suppressOutsideCloseUntil = 0
  }
  else if (!dropdownShow.value && !touchLongPressTriggered) {
    // 菜单已关闭后发起的新一次正常触摸，立即解除上一次关菜单带来的防透传拦截
    suppressClickUntil = 0
    suppressOutsideClickUntil = 0
  }
}

function handleDocumentClickCapture(e: MouseEvent) {
  if (Date.now() < suppressOutsideClickUntil) {
    // 菜单点外部关闭后紧随其后的合成 click 一律拦截在捕获阶段，杜绝透传触发底层图标/按钮/收藏行
    suppressOutsideClickUntil = 0
    e.preventDefault()
    e.stopPropagation()
  }
}

function handleItemTouchStart(e: TouchEvent, item: Panel.ItemInfo) {
  if (!isMobile.value || e.touches.length !== 1)
    return
  // 菜单处于打开状态时，触摸菜单外任意图标仅用于关闭菜单，不启动新长按计时
  if (dropdownShow.value)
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
  const mt = Number(panelState.panelConfig.marginTop ?? 30)
  const mb = Number(panelState.panelConfig.marginBottom ?? 30)
  const mx = Number(panelState.panelConfig.marginX ?? 50)
  const maxWidth = (panelState.panelConfig.maxWidth ?? 1200) + (panelState.panelConfig.maxWidthUnit || 'px')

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

function updateIsMobile() {
  const nextMobile = window.innerWidth <= 640
  if (isMobile.value && !nextMobile)
    mobileSearchExpanded.value = false
  isMobile.value = nextMobile
}

function openMobileSearch() {
  mobileSearchExpanded.value = true
  nextTick(() => {
    mobileSearchBoxRef.value?.focus?.()
  })
}

function closeMobileSearch() {
  mobileSearchExpanded.value = false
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

function openPage(openMethod: number, url: string, title?: string) {
  const target = (url || '').trim()
  if (!target)
    return
  if (!isSafeNavigationUrl(target)) {
    ms.error(t('common.unsafeUrlBlocked'))
    return
  }
  switch (openMethod) {
    case 1:
      window.location.href = target
      break
    case 2:
      window.open(target, '_blank', 'noopener,noreferrer')
      break
    case 3:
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

function handleItemClick(_itemGroupIndex: number, item: Panel.ItemInfo) {
  if (dropdownShow.value) {
    dropdownShow.value = false
    return
  }
  if (isDragging.value || Date.now() < suppressClickUntil || !item)
    return

  openPage(item.openMethod, item.url, item.title)
}

function handleItemKeyDown(e: KeyboardEvent, itemGroupIndex: number, item: Panel.ItemInfo) {
  if (e.target !== e.currentTarget)
    return
  if (e.key === 'Enter') {
    e.preventDefault()
    handleItemClick(itemGroupIndex, item)
  }
  else if (e.key === ' ') {
    // 阻止空格键触发页面向下滚动，激活放在 keyup 以符合原生按钮/链接习惯
    e.preventDefault()
  }
}

function handleItemKeyUp(e: KeyboardEvent, itemGroupIndex: number, item: Panel.ItemInfo) {
  if (e.target !== e.currentTarget)
    return
  if (e.key === ' ') {
    e.preventDefault()
    handleItemClick(itemGroupIndex, item)
  }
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
  if (mainUrl) {
    list.push({
      key: 'link:0',
      label: extras.length > 0 ? t('panelHome.defaultLink') : t('panelHome.openInNewTab'),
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

async function getList() {
  const seq = ++loadSeq
  const reqType = currentGroupType.value
  isLoading.value = true
  try {
    const res = await getListWithGroups<Common.ListResponse<ItemGroup[]>>(reqType)
    if (seq !== loadSeq || reqType !== currentGroupType.value)
      return
    if (res.code === 0 && res.data?.list) {
      items.value = res.data.list.map(g => ({
        ...g,
        items: Array.isArray(g.items) ? g.items : [],
        hoverStatus: false,
      }))
      groupRefs.value = {}
      refreshFilteredView()
      nextTick(() => recalcCatalogDots())
    }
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
  if (!itemId || !targetGroupId || sourceGroupId === targetGroupId || isMovingItem)
    return

  const sourceGroup = items.value.find(g => (g.id as number) === sourceGroupId)
  const targetGroup = items.value.find(g => (g.id as number) === targetGroupId)
  if (!sourceGroup?.items || !targetGroup)
    return

  const srcIdx = sourceGroup.items.findIndex(it => (it.id as number) === itemId)
  if (srcIdx < 0)
    return

  isMovingItem = true
  const prevSourceItems = [...sourceGroup.items]
  const prevTargetItems = [...(targetGroup.items || [])]
  const movedItem = sourceGroup.items[srcIdx]
  const prevGroupId = movedItem.itemIconGroupId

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

    const okTarget = await persistGroupSort(targetGroup)
    if (!okTarget) {
      movedItem.itemIconGroupId = prevGroupId
      sourceGroup.items = prevSourceItems
      targetGroup.items = prevTargetItems
      refreshFilteredView()
      return
    }
    if (sourceGroup.items.length > 0)
      await persistGroupSort(sourceGroup)

    refreshFilteredView()
    nextTick(() => recalcCatalogDots())
    ms.success(t('panelHome.movedToGroup', { name: targetGroup.title || '' }))
  }
  catch {
    movedItem.itemIconGroupId = prevGroupId
    sourceGroup.items = prevSourceItems
    targetGroup.items = prevTargetItems
    refreshFilteredView()
    ms.error(t('common.saveFail'))
  }
  finally {
    isMovingItem = false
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
      handleEditItem({
        ...selected,
        icon: selected.icon ? { ...selected.icon } : null,
        extraLinks: Array.isArray(selected.extraLinks)
          ? selected.extraLinks.map(lk => ({ ...lk }))
          : undefined,
      })
      break
    case 'delete':
      dialog.warning({
        title: t('common.warning'),
        content: t('common.deleteConfirmByName', { name: selected.title }),
        positiveText: t('common.confirm'),
        negativeText: t('common.cancel'),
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
  if (!isLoggedIn.value)
    return
  handleEditItem({
    ...item,
    icon: item.icon ? { ...item.icon } : null,
    extraLinks: Array.isArray(item.extraLinks) ? item.extraLinks.map(lk => ({ ...lk })) : undefined,
  })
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

function copyUrlToClipboard(url: string) {
  if (navigator.clipboard) {
    navigator.clipboard.writeText(url).then(() => {
      ms.success(t('common.copySuccess'))
    }).catch(() => {
      fallbackCopy(url)
    })
  }
  else {
    fallbackCopy(url)
  }
}

function fallbackCopy(text: string) {
  const textArea = document.createElement('textarea')
  textArea.value = text
  textArea.style.position = 'fixed'
  textArea.style.top = '-9999px'
  document.body.appendChild(textArea)
  textArea.focus()
  textArea.select()
  try {
    document.execCommand('copy')
    ms.success(t('common.copySuccess'))
  }
  catch {
    ms.error(t('common.copyFailManual'))
  }
  document.body.removeChild(textArea)
}

function handleContextMenu(e: MouseEvent, _itemGroupIndex: number, item: Panel.ItemInfo) {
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
        item.title.toLowerCase().includes(keyword)
        || item.url.toLowerCase().includes(keyword)
        || (item.description || '').toLowerCase().includes(keyword)
        || (item.note || '').toLowerCase().includes(keyword),
      )
      if (matched && matched.length > 0)
        filtered.push({ ...group, items: matched, hoverStatus: false })
    }
    filterItems.value = filtered
  }
  else {
    filterItems.value = items.value
  }
}

function handleEditSuccess(item: Panel.ItemInfo) {
  upsertItemLocal(item)
  refreshFilteredView()
  nextTick(() => recalcCatalogDots())
}

function setSortingCursor(active: boolean) {
  if (typeof document === 'undefined')
    return
  document.body.classList.toggle('sp-is-sorting', active)
}

function handleDragChoose() {
  setSortingCursor(true)
}

function handleDragUnchoose() {
  setSortingCursor(false)
}

function handleDragStart() {
  if (dragResetTimer) {
    clearTimeout(dragResetTimer)
    dragResetTimer = null
  }
  dropdownShow.value = false
  isDragging.value = true
  setSortingCursor(true)
}

async function persistGroupSort(group: ItemGroup): Promise<boolean> {
  if (!group.id)
    return true
  const list = group.items || []
  const saveItems: Common.SortItemRequest[] = list
    .filter(el => Boolean(el.id))
    .map((el, i) => ({
      id: el.id as number,
      sort: i + 1,
    }))
  if (saveItems.length === 0)
    return true
  const { code, msg } = await saveSort({
    itemIconGroupId: group.id as number,
    sortItems: saveItems,
  })
  if (code !== 0) {
    ms.error(`${t('common.saveFail')}: ${msg || ''}`)
    return false
  }
  list.forEach((it, i) => {
    it.itemIconGroupId = group.id as number
    it.sort = i + 1
  })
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

  if (!isLoggedIn.value || isSearching.value)
    return

  await nextTick()

  const fromGroupId = Number(evt?.from?.dataset?.groupId || 0)
  const toGroupId = Number(evt?.to?.dataset?.groupId || 0)
  if (!toGroupId)
    return

  const isCrossGroup = fromGroupId > 0 && fromGroupId !== toGroupId
  if (!isCrossGroup && evt?.oldIndex === evt?.newIndex)
    return

  const toGroup = items.value.find(g => Number(g.id) === toGroupId)
  const fromGroup = isCrossGroup ? items.value.find(g => Number(g.id) === fromGroupId) : undefined
  if (!toGroup)
    return

  try {
    // 跨组拖拽：先保存目标分组（后端原子更新 item_icon_group_id + sort），再重排原分组剩余条目
    const okTo = await persistGroupSort(toGroup)
    if (!okTo) {
      await getList()
      return
    }
    if (fromGroup) {
      const okFrom = await persistGroupSort(fromGroup)
      if (!okFrom) {
        await getList()
        return
      }
      ms.success(t('panelHome.movedToGroup', { name: toGroup.title || '' }))
    }
    else {
      ms.success(t('common.saveSuccess'))
    }
    nextTick(() => recalcCatalogDots())
  }
  catch {
    ms.error(t('common.saveFail'))
    await getList()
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
        h(SvgIcon, { icon: iconName, style: 'font-size: 15px; opacity: 0.78;' }),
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
        h(SvgIcon, { icon: 'lucide:folder', style: 'font-size: 14px; opacity: 0.76; flex-shrink: 0;' }),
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
        h(SvgIcon, { icon: 'mdi:open-in-new', style: 'font-size: 14px; opacity: 0.78; flex-shrink: 0;' }),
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
          [h(SvgIcon, { icon: 'ion-copy', style: 'font-size: 13px;' })],
        ),
      ],
    )

  const links = getItemLinks(selected)
  for (const link of links) {
    options.push({
      label: () => renderLinkOption(link),
      key: link.key,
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
      { label: () => renderIconLabel(t('common.edit'), 'basil:edit-solid'), key: 'edit' },
      { label: () => renderIconLabel(t('common.delete'), 'material-symbols:delete', true), key: 'delete' },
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

function handleSetHoverStatus(group: ItemGroup, hoverStatus: boolean) {
  group.hoverStatus = hoverStatus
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
  currentGroupType.value = groupType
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

function getGroupSectionStyle(_group: ItemGroup, groupIndex: number) {
  const marginTop = `${groupIndex === 0 ? (panelState.panelConfig.tabsToFirstGroupGapPx ?? 30) : (panelState.panelConfig.groupToGroupGapPx ?? 40)}px`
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

onMounted(() => {
  resetMobileViewportScale()
  updateIsMobile()
  window.addEventListener('resize', handleWindowResize, { passive: true })
  document.addEventListener('touchstart', handleDocumentTouchStartCapture, { capture: true, passive: true })
  document.addEventListener('click', handleDocumentClickCapture, true)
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
  window.removeEventListener('resize', handleWindowResize)
  document.removeEventListener('touchstart', handleDocumentTouchStartCapture, { capture: true })
  document.removeEventListener('click', handleDocumentClickCapture, true)
  if (resizeRafId !== null) {
    window.cancelAnimationFrame(resizeRafId)
    resizeRafId = null
  }
  if (dragResetTimer) {
    clearTimeout(dragResetTimer)
    dragResetTimer = null
  }
})
</script>

<template>
  <div class="sp-home" :class="isCleanMode ? 'is-clean-canvas' : 'is-wallpaper-canvas'">
    <!-- 壁纸背景层（仅非纯净画布模式启用） -->
    <template v-if="!isCleanMode">
      <div
        class="sp-wallpaper-layer"
        :style="{
          filter: `blur(${panelState.panelConfig.backgroundBlur ?? 20}px)`,
          backgroundImage: `url(${effectiveBackgroundSrc})`,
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
        <!-- 顶部：Logo + 时钟（按配置可选显示） -->
        <header v-if="panelState.panelConfig.topHeaderShow" class="sp-hero">
          <div
            class="sp-hero-brand"
            :style="{ marginBottom: `${panelState.panelConfig.searchToBelowGapPx ?? 30}px` }"
          >
            <h1 class="sp-brand-title">
              {{ panelState.panelConfig.logoText || 'AnGe-Panel' }}
            </h1>
            <span class="sp-brand-sep" aria-hidden="true" />
            <div class="sp-brand-clock">
              <Clock :hide-second="!panelState.panelConfig.clockShowSecond" />
            </div>
          </div>
        </header>

        <!-- 内容区 -->
        <main class="sp-content-wrap">
          <!-- 单行统一顶栏：左对齐页签 | 居中搜索（PC） | 右对齐横向主题与设置（移动端含可向左展开覆盖页签的搜索图标） -->
          <div
            class="sp-topbar"
            :class="{
              'is-mobile': isMobile,
              'is-mobile-search-open': isMobile && mobileSearchExpanded,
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

            <!-- 右：移动端搜索图标 + 主题 / 设置横向操作组 -->
            <div class="sp-topbar-right">
              <button
                v-if="isMobile && panelState.panelConfig.searchBoxShow"
                type="button"
                class="sp-top-search-btn"
                :class="{ 'is-hidden': mobileSearchExpanded }"
                :aria-label="$t('panelHome.expandSearch')"
                @click="openMobileSearch"
              >
                <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.7" class="w-[18px] h-[18px]">
                  <circle cx="9" cy="9" r="5.5" />
                  <path d="m13.5 13.5 3.5 3.5" stroke-linecap="round" />
                </svg>
              </button>

              <div class="sp-top-tool-group">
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

                <button
                  v-if="isLoggedIn"
                  type="button"
                  class="sp-tool-btn"
                  :title="$t('appLauncher.title')"
                  :aria-label="$t('appLauncher.title')"
                  @click="settingModalShow = !settingModalShow"
                >
                  <SvgIcon icon="lucide:sliders-horizontal" class="text-[17px]" />
                </button>

                <button
                  v-else
                  type="button"
                  class="sp-tool-btn"
                  :title="$t('panelHome.goToLogin')"
                  :aria-label="$t('panelHome.goToLogin')"
                  @click="router.push('/login')"
                >
                  <SvgIcon icon="material-symbols:account-circle" class="text-[18px]" />
                </button>
              </div>
            </div>

            <!-- 移动端搜索展开层：从搜索图标处向左展开并覆盖页签，点击框内 × 收缩 -->
            <Transition name="sp-mobile-search-slide">
              <div
                v-if="isMobile && panelState.panelConfig.searchBoxShow && mobileSearchExpanded"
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
          </div>

          <!-- 骨架加载态 -->
          <div v-if="isLoading && filterItems.length === 0" class="sp-loading-grid">
            <NSkeleton v-for="n in 8" :key="n" height="72px" style="border-radius: var(--sp-ui-radius);" />
          </div>

          <!-- 搜索无匹配 -->
          <div v-else-if="!isLoading && filterItems.length === 0 && currentSearchKeyword.trim() !== ''" class="sp-empty-state">
            <SvgIcon icon="lucide:search-x" class="text-[28px] opacity-60" />
            <span>{{ $t('panelHome.searchNoMatch', { keyword: currentSearchKeyword }) }}</span>
          </div>

          <!-- 分组列表 -->
          <section
            v-for="(itemGroup, itemGroupIndex) in filterItems"
            :key="itemGroup.id ?? itemGroupIndex"
            :ref="(el) => setGroupRef(el, itemGroup.id)"
            class="sp-group-section"
            :style="getGroupSectionStyle(itemGroup, itemGroupIndex)"
            @mouseenter="handleSetHoverStatus(itemGroup, true)"
            @mouseleave="handleSetHoverStatus(itemGroup, false)"
          >
            <!-- 分组头部（极简：标题 + 数量 + 悬停显示的 + 添加按钮） -->
            <div class="sp-group-header">
              <div class="sp-group-title-wrap">
                <h2 class="sp-group-title">
                  {{ itemGroup.title }}
                </h2>
                <span v-if="itemGroup.items" class="sp-group-count font-mono-tabular">
                  {{ itemGroup.items.length }}
                </span>
                <button
                  v-if="isLoggedIn"
                  type="button"
                  class="sp-group-add-btn"
                  :class="{ 'is-visible': itemGroup.hoverStatus || isMobile }"
                  :title="t('common.add')"
                  :aria-label="t('common.add')"
                  @click="handleAddItem(itemGroup.id)"
                >
                  <SvgIcon icon="lucide:plus" class="text-[15px]" />
                </button>
              </div>
            </div>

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
                  :style="{ gap: `${panelState.panelConfig.webpageListGapPx ?? 10}px` }"
                  :disabled="!isLoggedIn || isSearching || isMobile"
                  @choose="handleDragChoose"
                  @unchoose="handleDragUnchoose"
                  @start="handleDragStart"
                  @end="handleDragEnd"
                >
                  <div
                    v-for="item in itemGroup.items"
                    :key="item.id"
                    role="link"
                    tabindex="0"
                    :aria-label="item.title"
                    class="sp-webpage-row group"
                    :class="{ 'is-pinned': item.pinned }"
                    @click="handleItemClick(itemGroupIndex, item)"
                    @keydown="(e) => handleItemKeyDown(e, itemGroupIndex, item)"
                    @keyup="(e) => handleItemKeyUp(e, itemGroupIndex, item)"
                    @contextmenu="(e) => handleContextMenu(e, itemGroupIndex, item)"
                    @touchstart.passive="(e) => handleItemTouchStart(e, item)"
                    @touchmove.passive="handleItemTouchMove"
                    @touchend="handleItemTouchEnd"
                    @touchcancel="handleItemTouchEnd"
                  >
                    <span class="sp-webpage-indicator" aria-hidden="true" />
                    <NEllipsis
                      class="sp-webpage-title flex-1"
                      :tooltip="false"
                      :line-clamp="1"
                    >
                      {{ item.title }}
                    </NEllipsis>

                    <span v-if="item.pinned" class="sp-pin-badge">{{ $t('common.pin') }}</span>

                    <div
                      v-if="isLoggedIn && !isDragging && !isMobile"
                      class="sp-webpage-row-actions"
                    >
                      <button
                        type="button"
                        class="sp-row-action-btn"
                        :title="item.pinned ? $t('common.unpin') : $t('common.pin')"
                        @click.stop="quickTogglePinWebpage(item)"
                      >
                        <SvgIconOnline class="text-[14px]" :icon="item.pinned ? 'mdi:pin-off' : 'mdi:pin'" />
                      </button>
                      <button
                        type="button"
                        class="sp-row-action-btn"
                        :title="t('common.edit')"
                        @click.stop="quickEditWebpage(item)"
                      >
                        <SvgIcon class="text-[14px]" icon="basil:edit-solid" />
                      </button>
                      <button
                        type="button"
                        class="sp-row-action-btn is-danger"
                        :title="t('common.delete')"
                        @click.stop="quickDeleteWebpage(item)"
                      >
                        <SvgIcon class="text-[14px]" icon="material-symbols:delete" />
                      </button>
                    </div>
                  </div>
                </VueDraggable>

                <button
                  v-if="itemGroup.items.length === 0 && isLoggedIn && !isDragging"
                  type="button"
                  class="sp-empty-add-row mt-2"
                  @click="handleAddItem(itemGroup.id)"
                >
                  <SvgIcon icon="lucide:plus" class="text-[15px]" />
                  <span>{{ $t('common.add') }}</span>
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
                    :disabled="!isLoggedIn || isSearching || isMobile"
                    @choose="handleDragChoose"
                    @unchoose="handleDragUnchoose"
                    @start="handleDragStart"
                    @end="handleDragEnd"
                  >
                    <div
                      v-for="item in itemGroup.items"
                      :key="item.id"
                      role="link"
                      tabindex="0"
                      :aria-label="item.title"
                      class="sp-item-focus-target"
                      @keydown="(e) => handleItemKeyDown(e, itemGroupIndex, item)"
                      @keyup="(e) => handleItemKeyUp(e, itemGroupIndex, item)"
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
                        @click="handleItemClick(itemGroupIndex, item)"
                      />
                    </div>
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
                    :disabled="!isLoggedIn || isSearching || isMobile"
                    @choose="handleDragChoose"
                    @unchoose="handleDragUnchoose"
                    @start="handleDragStart"
                    @end="handleDragEnd"
                  >
                    <div
                      v-for="item in itemGroup.items"
                      :key="item.id"
                      role="link"
                      tabindex="0"
                      :aria-label="item.title"
                      class="sp-item-focus-target"
                      @keydown="(e) => handleItemKeyDown(e, itemGroupIndex, item)"
                      @keyup="(e) => handleItemKeyUp(e, itemGroupIndex, item)"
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
                        @click="handleItemClick(itemGroupIndex, item)"
                      />
                    </div>
                  </VueDraggable>

                  <button
                    v-if="itemGroup.items.length === 0 && isLoggedIn && !isDragging"
                    type="button"
                    class="sp-empty-add-tile"
                    @click="handleAddItem(itemGroup.id)"
                  >
                    <SvgIcon icon="lucide:plus" class="text-[20px]" />
                  </button>
                </div>
              </div>
            </div>
          </section>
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
      :bottom="Math.max(16, Number(panelState.panelConfig.marginBottom ?? 30))"
      style="background-color: transparent; border: none; box-shadow: none;"
    >
      <div class="sp-backtop-btn" :title="$t('common.backToTop')">
        <SvgIcon icon="icon-park-outline:to-top" class="text-[17px]" />
      </div>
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
      class="sp-modal-card"
      style="max-width: 1020px; width: 92vw; height: 78vh;"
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
          sandbox="allow-scripts allow-same-origin allow-forms allow-popups"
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
  -webkit-user-select: none;
  user-select: none;
  -webkit-touch-callout: none;
  background-color: var(--sp-canvas);
  color: var(--sp-ink);
}

.sp-home.is-wallpaper-canvas {
  background-color: #111318;
  color: var(--sp-bg-text);
}

.sp-wallpaper-layer {
  position: absolute;
  inset: -80px;
  background-repeat: no-repeat;
  background-size: cover;
  background-position: center;
  transform: translateZ(0);
  will-change: transform;
  contain: strict;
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
  font-size: 28px;
  font-weight: 600;
  letter-spacing: -0.025em;
  line-height: 1.1;
}

.sp-home.is-clean-canvas .sp-brand-title {
  color: var(--sp-ink);
}

.sp-home.is-wallpaper-canvas .sp-brand-title,
.sp-home.is-wallpaper-canvas .sp-brand-clock {
  color: var(--sp-bg-text);
  text-shadow: none;
}

.sp-brand-sep {
  width: 1px;
  height: 22px;
  background-color: var(--sp-border-strong);
}

.sp-home.is-wallpaper-canvas .sp-brand-sep {
  background-color: var(--sp-bg-sep);
}

/* 顶部单行一体化导航栏（PC：左页签 / 中搜索 / 右横向主题与设置；移动：左页签 / 右搜索图标与横向主题设置） */
.sp-topbar {
  --sp-topbar-h: 42px;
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

.sp-topbar.is-mobile-search-open .sp-topbar-left {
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
  box-shadow: none;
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
  padding: 3px;
  gap: 2px;
  border-radius: var(--sp-ui-radius);
  border: none;
  background-color: var(--sp-search-surface-bg);
  backdrop-filter: var(--sp-search-surface-blur);
  box-shadow: none;
  box-sizing: border-box;
  transition: box-shadow var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-top-tool-group:hover {
  background-color: var(--sp-search-surface-bg-hover);
  box-shadow: var(--sp-control-hover-glow);
}

.sp-mobile-search-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 92px;
  height: var(--sp-topbar-h);
  z-index: 35;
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
  padding: 3px;
  gap: 2px;
  border-radius: var(--sp-ui-radius);
  border: none;
  background-color: var(--sp-tabs-surface-bg);
  backdrop-filter: var(--sp-tabs-surface-blur);
  box-shadow: none;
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
  border-radius: max(0px, calc(var(--sp-ui-radius) - 3px));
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
.sp-loading-grid {
  margin-top: 28px;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(216px, 1fr));
  gap: 12px;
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
.sp-group-header {
  display: flex;
  align-items: center;
  margin-bottom: 14px;
}

.sp-group-title-wrap {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.sp-group-title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  letter-spacing: -0.01em;
}

.sp-home.is-clean-canvas .sp-group-title {
  color: var(--sp-ink);
}

.sp-home.is-wallpaper-canvas .sp-group-title {
  color: var(--sp-bg-text);
  text-shadow: none;
}

.sp-group-count {
  font-size: 12px;
  line-height: 1;
  padding: 3px 8px;
  border-radius: var(--sp-ui-radius-pill);
  background-color: var(--sp-control-bg);
  border: none;
  box-shadow: none;
  color: var(--sp-control-ink-secondary);
}

.sp-group-add-btn {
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
  opacity: 0;
  transition: opacity var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease),
              box-shadow var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease);
}

.sp-group-add-btn.is-visible,
.sp-group-add-btn:focus-visible {
  opacity: 1;
}

.sp-group-add-btn:hover {
  background-color: var(--sp-control-bg);
  color: var(--sp-hover-text-on-surface);
  box-shadow: var(--sp-control-hover-glow);
}

.sp-home.is-wallpaper-canvas .sp-group-add-btn {
  color: var(--sp-bg-text-muted);
}

.sp-home.is-wallpaper-canvas .sp-group-add-btn:hover {
  background-color: var(--sp-control-bg);
  color: var(--sp-hover-text-on-surface);
  box-shadow: var(--sp-control-hover-glow);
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
  gap: 12px;
}

.sp-icon-compact-grid {
  --sp-compact-tile-w: 84px;
  --sp-compact-box-w: 60px;
  width: calc(100% + var(--sp-compact-tile-w) - var(--sp-compact-box-w));
  margin-left: calc((var(--sp-compact-box-w) - var(--sp-compact-tile-w)) / 2);
  display: grid;
  grid-template-columns: repeat(auto-fill, var(--sp-compact-tile-w));
  justify-content: space-between;
  gap: 15px 15px;
}

.sp-empty-add-card {
  min-height: 70px;
  width: 100%;
  border-radius: var(--sp-ui-radius);
  border: none;
  background-color: var(--sp-icon-surface-bg);
  backdrop-filter: var(--sp-icon-surface-blur);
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
  gap: 10px;
  min-height: 44px;
  padding: 0 14px;
  border-radius: var(--sp-ui-radius-sm);
  border: none;
  background-color: var(--sp-icon-surface-bg);
  color: var(--sp-icon-surface-ink);
  backdrop-filter: var(--sp-icon-surface-blur);
  box-shadow: none;
  cursor: pointer;
  flex-shrink: 0;
  transition: box-shadow var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease),
              color var(--sp-dur-fast) var(--sp-ease);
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

.sp-webpage-title {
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
              color var(--sp-dur-fast) var(--sp-ease),
              box-shadow var(--sp-dur-fast) var(--sp-ease);
}

.sp-row-action-btn:hover {
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
  box-shadow: var(--sp-control-hover-glow);
}

.sp-row-action-btn.is-danger:hover {
  color: var(--sp-crimson);
  background-color: rgba(185, 28, 28, 0.1);
}

.sp-empty-add-row {
  height: 44px;
  border-radius: var(--sp-ui-radius-sm);
  border: none;
  background-color: var(--sp-icon-surface-bg);
  backdrop-filter: var(--sp-icon-surface-blur);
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
  transition: background-color var(--sp-dur-fast) var(--sp-ease), box-shadow var(--sp-dur-fast) var(--sp-ease);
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
  box-shadow: none;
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
  width: calc(var(--sp-topbar-h, 42px) - 6px);
  height: calc(var(--sp-topbar-h, 42px) - 6px);
  border: none;
  border-radius: max(0px, calc(var(--sp-ui-radius) - 3px));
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
  width: 48px;
  padding: 0 5px;
  gap: 2px;
}

.sp-topbar.is-mobile .sp-topbar-right {
  gap: 6px;
}

.sp-topbar.is-mobile .sp-tool-btn.sp-theme-trigger {
  width: 44px;
}

.sp-tool-btn:hover {
  background-color: var(--sp-search-surface-subtle);
  color: var(--sp-hover-text-on-surface);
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
  box-shadow: none;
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
    box-shadow: none;
  }

  .sp-mode-switcher:hover {
    background-color: var(--sp-tabs-surface-bg);
    box-shadow: none;
  }

  .sp-empty-add-card:hover,
  .sp-empty-add-tile:hover,
  .sp-empty-add-row:hover,
  .sp-webpage-row:hover {
    background-color: var(--sp-icon-surface-bg);
    box-shadow: none;
  }

  .sp-group-add-btn:hover,
  .sp-row-action-btn:hover {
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

  .sp-brand-title {
    font-size: 22px;
  }

  .sp-icon-info-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
  }

  .sp-icon-compact-grid {
    --sp-compact-tile-w: 80px;
    --sp-compact-box-w: 64px;
    width: calc(100% + var(--sp-compact-tile-w) - var(--sp-compact-box-w));
    margin-left: calc((var(--sp-compact-box-w) - var(--sp-compact-tile-w)) / 2);
    grid-template-columns: repeat(4, var(--sp-compact-tile-w));
    justify-content: space-between;
    gap: 12px 0;
  }

  .sp-empty-add-tile {
    width: 64px;
    height: 64px;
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

:global(.sp-menu-link-row) {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 148px;
  max-width: 240px;
}

:global(.sp-menu-link-text) {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

:global(.sp-menu-copy-btn) {
  width: 24px;
  height: 24px;
  margin-right: -4px;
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
  overflow-y: auto;
}

/* 滚动条统一视觉（标准 scrollbar-color 优先，旧版 WebKit 回退隔离至 @supports 避免冲突） */
:global(.show-native-scrollbar) {
  scrollbar-width: thin;
  scrollbar-color: var(--sp-scrollbar-thumb) transparent;
}

@supports not (scrollbar-color: auto) {
  :global(.show-native-scrollbar) {
    scrollbar-width: auto;
  }

  :global(.show-native-scrollbar::-webkit-scrollbar) {
    width: 8px;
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
