<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { NCheckbox, useMessage } from 'naive-ui'
import { useModuleConfig } from '@/store/modules'
import { useAuthStore } from '@/store'
import { VisitMode } from '@/enums/auth'
import { isImeComposing } from '@/utils/cmn'
import { t } from '@/locales'

import SvgSrcBaidu from '@/assets/search_engine_svg/baidu.svg'
import SvgSrcBing from '@/assets/search_engine_svg/bing.svg'
import SvgSrcGoogle from '@/assets/search_engine_svg/google.svg'

const props = withDefaults(defineProps<{
  cleanMode?: boolean
  collapsible?: boolean
}>(), {
  cleanMode: true,
  collapsible: false,
})

const emits = defineEmits<{
  (e: 'itemSearch', keyword: string): void
  (e: 'collapse'): void
}>()

interface State {
  currentSearchEngine: DeskModule.SearchBox.SearchEngine
  searchEngineList: DeskModule.SearchBox.SearchEngine[]
  newWindowOpen: boolean
}

const moduleConfigName = 'deskModuleSearchBox'
const moduleConfig = useModuleConfig()
const authStore = useAuthStore()
const ms = useMessage()

const rootWrapRef = ref<HTMLElement | null>(null)
const inputRef = ref<HTMLInputElement | null>(null)
const searchTerm = ref('')
const isFocused = ref(false)
const searchSelectListShow = ref(false)

const BUILTIN_ENGINES: DeskModule.SearchBox.SearchEngine[] = [
  { iconSrc: SvgSrcGoogle, title: 'Google', url: 'https://www.google.com/search?q=%s' },
  { iconSrc: SvgSrcBaidu, title: 'Baidu', url: 'https://www.baidu.com/s?wd=%s' },
  { iconSrc: SvgSrcBing, title: 'Bing', url: 'https://www.bing.com/search?q=%s' },
]

function resolveEngineAsset(engine?: Partial<DeskModule.SearchBox.SearchEngine>): DeskModule.SearchBox.SearchEngine {
  const matched = BUILTIN_ENGINES.find(
    e => e.title.toLowerCase() === (engine?.title || '').toLowerCase() || e.url === engine?.url,
  )
  if (matched)
    return matched
  return BUILTIN_ENGINES[0]
}

const state = ref<State>({
  currentSearchEngine: BUILTIN_ENGINES[0],
  searchEngineList: BUILTIN_ENGINES,
  newWindowOpen: true,
})

function handleEngineClick() {
  if (authStore.visitMode === VisitMode.VISIT_MODE_PUBLIC)
    return
  searchSelectListShow.value = !searchSelectListShow.value
}

async function persistSearchBoxConfig(engine: DeskModule.SearchBox.SearchEngine, newWindowOpen: boolean) {
  try {
    const res = await moduleConfig.saveToCloud(moduleConfigName, {
      currentSearchEngine: { title: engine.title, url: engine.url, iconSrc: '' },
      newWindowOpen,
    })
    if (res && res.code !== 0)
      ms.error(`${t('common.saveFail')}: ${res.msg || ''}`)
  }
  catch {
    ms.error(t('common.saveFail'))
  }
}

function handleEngineUpdate(engine: DeskModule.SearchBox.SearchEngine) {
  state.value.currentSearchEngine = engine
  searchSelectListShow.value = false
  persistSearchBoxConfig(engine, state.value.newWindowOpen)
}

function handleNewWindowToggle() {
  persistSearchBoxConfig(state.value.currentSearchEngine, state.value.newWindowOpen)
}

function replaceOrAppendKeywordToUrl(url: string, keyword: string) {
  if (url.includes('%s'))
    return url.replace('%s', encodeURIComponent(keyword))
  return url + (keyword ? encodeURIComponent(keyword) : '')
}

function handleSearchClick(e?: KeyboardEvent | MouseEvent) {
  if (isImeComposing(e))
    return
  const q = searchTerm.value.trim()
  if (!q)
    return
  const fullUrl = replaceOrAppendKeywordToUrl(state.value.currentSearchEngine.url, q)
  handleClearSearchTerm()
  if (state.value.newWindowOpen)
    window.open(fullUrl, '_blank', 'noopener,noreferrer')
  else
    window.location.href = fullUrl
}

function handleItemSearch() {
  emits('itemSearch', searchTerm.value)
}

function handleClearSearchTerm() {
  searchTerm.value = ''
  searchSelectListShow.value = false
  emits('itemSearch', '')
}

function handleCloseOrClear() {
  handleClearSearchTerm()
  if (props.collapsible)
    emits('collapse')
}

function handleEscapeKey() {
  if (searchSelectListShow.value) {
    searchSelectListShow.value = false
    return
  }
  handleCloseOrClear()
}

function focusInput() {
  inputRef.value?.focus()
}

function hasOpenPopover() {
  return searchSelectListShow.value
}

function closePopover() {
  searchSelectListShow.value = false
}

defineExpose({
  focus: focusInput,
  hasOpenPopover,
  closePopover,
})

function handleDocumentClick(e: MouseEvent) {
  if (!searchSelectListShow.value)
    return
  if (rootWrapRef.value && !rootWrapRef.value.contains(e.target as Node))
    searchSelectListShow.value = false
}

function handleGlobalShortcut(e: KeyboardEvent) {
  if (e.key === 'Escape' && searchSelectListShow.value) {
    searchSelectListShow.value = false
    return
  }
  if (e.key !== '/' || e.ctrlKey || e.metaKey || e.altKey)
    return
  const target = e.target as HTMLElement | null
  const tag = target?.tagName?.toLowerCase()
  if (tag === 'input' || tag === 'textarea' || tag === 'select' || target?.isContentEditable)
    return
  // 任意弹窗/抽屉处于打开态时不抢夺键盘焦点
  if (document.querySelector('[role="dialog"], [aria-modal="true"], .n-modal-mask, .n-drawer-mask'))
    return
  e.preventDefault()
  inputRef.value?.focus()
}

onMounted(() => {
  window.addEventListener('keydown', handleGlobalShortcut)
  document.addEventListener('mousedown', handleDocumentClick)
  moduleConfig.getValueByNameFromCloud<Partial<State>>(moduleConfigName).then(({ code, data }) => {
    if (code === 0 && data) {
      state.value = {
        currentSearchEngine: resolveEngineAsset(data.currentSearchEngine),
        searchEngineList: BUILTIN_ENGINES,
        newWindowOpen: typeof data.newWindowOpen === 'boolean' ? data.newWindowOpen : true,
      }
    }
  }).catch(() => {
    // 保持默认引擎
  })
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleGlobalShortcut)
  document.removeEventListener('mousedown', handleDocumentClick)
})
</script>

<template>
  <search ref="rootWrapRef" class="sp-search-wrap" @keydown.esc="handleEscapeKey">
    <div
      class="sp-search-bar"
      :class="[
        cleanMode ? 'is-clean' : 'is-wallpaper',
        { 'is-focused': isFocused, 'is-collapsible': collapsible },
      ]"
    >
      <button
        v-if="collapsible"
        type="button"
        class="sp-icon-action sp-search-collapse"
        :title="$t('panelHome.collapseSearch')"
        :aria-label="$t('panelHome.collapseSearch')"
        @click="handleCloseOrClear"
      >
        <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" class="w-4 h-4" aria-hidden="true">
          <path d="M6 3.5 10.5 8 6 12.5" />
        </svg>
      </button>

      <button
        type="button"
        class="sp-engine-btn"
        :title="state.currentSearchEngine.title"
        :aria-label="state.currentSearchEngine.title"
        :aria-expanded="searchSelectListShow"
        aria-haspopup="true"
        @click="handleEngineClick"
      >
        <img :src="state.currentSearchEngine.iconSrc" :alt="state.currentSearchEngine.title" class="w-4 h-4 object-contain">
        <svg
          v-if="authStore.visitMode === VisitMode.VISIT_MODE_LOGIN"
          viewBox="0 0 16 16"
          fill="none"
          stroke="currentColor"
          stroke-width="1.6"
          class="w-3 h-3 opacity-55"
          aria-hidden="true"
        >
          <path d="M4.5 6.5 8 10l3.5-3.5" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </button>

      <span class="sp-search-divider" aria-hidden="true" />

      <input
        ref="inputRef"
        v-model="searchTerm"
        type="search"
        enterkeyhint="search"
        autocorrect="off"
        autocapitalize="none"
        spellcheck="false"
        class="sp-search-input"
        :placeholder="$t('deskModule.searchBox.inputPlaceholder')"
        :aria-label="$t('deskModule.searchBox.inputPlaceholder')"
        @focus="isFocused = true"
        @blur="isFocused = false"
        @input="handleItemSearch"
        @keydown.enter="handleSearchClick"
      >

      <button
        v-if="searchTerm !== ''"
        type="button"
        class="sp-icon-action sp-search-close"
        :aria-label="$t('common.clear')"
        @click="handleClearSearchTerm"
      >
        <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" class="w-3.5 h-3.5" aria-hidden="true">
          <path d="m4.5 4.5 7 7m0-7-7 7" stroke-linecap="round" />
        </svg>
      </button>

      <button
        type="button"
        class="sp-icon-action sp-search-submit"
        :aria-label="$t('common.search')"
        @click="handleSearchClick"
      >
        <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.7" class="w-4 h-4" aria-hidden="true">
          <circle cx="9" cy="9" r="5.5" />
          <path d="m13.5 13.5 3.5 3.5" stroke-linecap="round" />
        </svg>
      </button>
    </div>

    <!-- 搜索引擎弹出选择条 -->
    <div v-if="searchSelectListShow" class="sp-engine-popover" :class="cleanMode ? 'is-clean' : 'is-wallpaper'">
      <div class="flex items-center gap-2">
        <button
          v-for="item in BUILTIN_ENGINES"
          :key="item.title"
          type="button"
          class="sp-engine-option"
          :class="{ 'is-active': state.currentSearchEngine.title === item.title }"
          :title="item.title"
          :aria-pressed="state.currentSearchEngine.title === item.title"
          @click="handleEngineUpdate(item)"
        >
          <img :src="item.iconSrc" :alt="item.title" class="w-4 h-4 object-contain">
          <span>{{ item.title }}</span>
        </button>
      </div>

      <NCheckbox v-model:checked="state.newWindowOpen" size="small" class="sp-engine-new-window" @update:checked="handleNewWindowToggle">
        <span class="text-xs">{{ $t('deskModule.searchBox.openWithNewOpen') }}</span>
      </NCheckbox>
    </div>
  </search>
</template>

<style scoped>
.sp-search-wrap {
  display: block;
  width: 100%;
  position: relative;
}

.sp-search-bar {
  display: flex;
  align-items: center;
  height: var(--sp-topbar-h, 42px);
  padding: 0 var(--sp-topbar-inset, 5px);
  border-radius: var(--sp-ui-radius);
  border: none;
  background-color: var(--sp-search-surface-bg);
  color: var(--sp-search-surface-ink);
  backdrop-filter: var(--sp-search-surface-blur);
  box-shadow: var(--sp-control-rest-shadow, none);
  transition: box-shadow var(--sp-dur-fast) var(--sp-ease), background-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-search-bar:hover {
  background-color: var(--sp-search-surface-bg-hover);
  box-shadow: var(--sp-control-hover-glow);
}

.sp-search-bar.is-collapsible {
  padding: 0 var(--sp-topbar-inset, 5px);
}

.sp-search-collapse {
  flex-shrink: 0;
  color: var(--sp-search-surface-ink);
}

.sp-search-bar.is-collapsible .sp-engine-btn {
  padding: 0 6px;
}

.sp-search-bar.is-collapsible .sp-search-divider {
  margin: 0 4px 0 2px;
}

.sp-search-bar.is-focused {
  box-shadow: var(--sp-control-focus-glow);
}

@media (hover: none) {
  .sp-search-bar:hover {
    background-color: var(--sp-search-surface-bg);
    box-shadow: var(--sp-control-rest-shadow, none);
  }

  .sp-search-bar.is-focused {
    box-shadow: var(--sp-control-focus-glow);
  }
}

.sp-engine-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: calc(var(--sp-topbar-h, 42px) - var(--sp-topbar-inset, 5px) * 2);
  padding: 0 8px;
  border: none;
  background: transparent;
  color: inherit;
  border-radius: max(0px, calc(var(--sp-ui-radius) - var(--sp-topbar-inset, 5px)));
  cursor: pointer;
  transition: background-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-engine-btn:hover {
  background-color: var(--sp-search-surface-subtle);
}

.sp-search-divider {
  width: 1px;
  height: 18px;
  background-color: var(--sp-search-surface-border);
  margin: 0 6px 0 4px;
  flex-shrink: 0;
}

.sp-search-input {
  flex: 1;
  min-width: 0;
  height: 100%;
  border: none;
  outline: none;
  background: transparent;
  color: inherit;
  font-size: 14px;
  padding: 0 6px;
}

.sp-search-input::placeholder {
  color: var(--sp-search-surface-ink-muted);
}

.sp-search-input::-webkit-search-decoration,
.sp-search-input::-webkit-search-cancel-button {
  -webkit-appearance: none;
  appearance: none;
}

.sp-icon-action {
  width: calc(var(--sp-topbar-h, 42px) - var(--sp-topbar-inset, 5px) * 2);
  height: calc(var(--sp-topbar-h, 42px) - var(--sp-topbar-inset, 5px) * 2);
  border: none;
  background: transparent;
  color: var(--sp-search-surface-ink-muted);
  border-radius: max(0px, calc(var(--sp-ui-radius) - var(--sp-topbar-inset, 5px)));
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: background-color var(--sp-dur-fast) var(--sp-ease), color var(--sp-dur-fast) var(--sp-ease);
}

.sp-icon-action:hover {
  background-color: var(--sp-search-surface-subtle);
  color: var(--sp-hover-text-on-surface);
}

.sp-search-bar:hover .sp-search-submit,
.sp-search-submit:hover {
  color: var(--sp-hover-text-on-surface);
}

.sp-engine-popover {
  position: absolute;
  top: calc(100% + 8px);
  left: 0;
  right: 0;
  z-index: 40;
  padding: var(--sp-topbar-inset, 5px);
  border-radius: var(--sp-ui-radius);
  border: none;
  background-color: var(--sp-control-bg);
  color: var(--sp-control-ink);
  backdrop-filter: var(--sp-control-blur);
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
  box-shadow: var(--sp-control-rest-shadow, none);
}

.sp-engine-new-window {
  padding: 0 7px;
}

.sp-engine-option {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: calc(var(--sp-topbar-h, 42px) - var(--sp-topbar-inset, 5px) * 2);
  padding: 0 10px;
  font-size: 12.5px;
  border: none;
  border-radius: max(0px, calc(var(--sp-ui-radius) - var(--sp-topbar-inset, 5px)));
  background-color: var(--sp-control-subtle);
  color: inherit;
  cursor: pointer;
  transition: box-shadow var(--sp-dur-fast) var(--sp-ease), background-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-engine-option:hover {
  box-shadow: var(--sp-control-hover-glow);
  color: var(--sp-hover-text-on-surface);
}

.sp-engine-option.is-active {
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
  font-weight: 500;
}
</style>
