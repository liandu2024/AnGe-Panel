<script setup lang="ts">
import type { Component } from 'vue'
import { computed, defineAsyncComponent, h } from 'vue'
import { NButton, NSpin } from 'naive-ui'
import { t } from '@/locales'

const props = defineProps<{
  componentName: string | null
}>()

const CHUNK_RELOAD_TS_KEY = 'sp_async_chunk_reload_ts'

function tryReloadOnStaleChunk(err: unknown): boolean {
  if (typeof window === 'undefined')
    return false
  const msg = err instanceof Error ? err.message : String(err || '')
  const isChunkErr = /Failed to fetch dynamically imported module|Importing a module script failed|error loading dynamically imported module|ChunkLoadError/i.test(msg)
  if (!isChunkErr)
    return false
  try {
    const last = Number(window.sessionStorage.getItem(CHUNK_RELOAD_TS_KEY) || 0)
    const now = Date.now()
    if (now - last > 10_000) {
      window.sessionStorage.setItem(CHUNK_RELOAD_TS_KEY, String(now))
      window.location.reload()
      return true
    }
  }
  catch {
    // 忽略 sessionStorage 异常，降级为展示手动刷新按钮
  }
  return false
}

const AsyncLoadingFallback = {
  render() {
    return h('div', { class: 'flex min-h-[220px] items-center justify-center' }, [h(NSpin, { size: 'small' })])
  },
}

const AsyncErrorFallback = {
  render() {
    return h('div', { class: 'flex min-h-[220px] flex-col items-center justify-center gap-3 text-sm', style: 'color: var(--sp-ink-muted);' }, [
      h('span', null, t('common.networkError')),
      h(NButton, { size: 'small', secondary: true, onClick: () => window.location.reload() }, { default: () => t('common.refresh') }),
    ])
  },
}

function createAsyncApp(loader: () => Promise<Component>) {
  return defineAsyncComponent({
    loader,
    loadingComponent: AsyncLoadingFallback,
    errorComponent: AsyncErrorFallback,
    delay: 180,
    onError(error, _retry, fail) {
      if (!tryReloadOnStaleChunk(error))
        fail()
    },
  })
}

const asyncComponentMap: Record<string, Component> = {
  ThemeLanguage: createAsyncApp(() => import('@/components/apps/ThemeLanguage/index.vue')),
  UserInfo: createAsyncApp(() => import('@/components/apps/UserInfo/index.vue')),
  Style: createAsyncApp(() => import('@/components/apps/Style/index.vue')),
  ItemGroupManage: createAsyncApp(() => import('@/components/apps/ItemGroupManage/index.vue')),
  UploadFileManager: createAsyncApp(() => import('@/components/apps/UploadFileManager/index.vue')),
  LinkSlotManage: createAsyncApp(() => import('@/components/apps/LinkSlotManage/index.vue')),
  BrowserExtension: createAsyncApp(() => import('@/components/apps/BrowserExtension/index.vue')),
  ImportExport: createAsyncApp(() => import('@/components/apps/ImportExport/index.vue')),
  Users: createAsyncApp(() => import('@/components/apps/Users/index.vue')),
  About: createAsyncApp(() => import('@/components/apps/About/index.vue')),
}

const currentComponent = computed(() => {
  if (!props.componentName)
    return null
  return asyncComponentMap[props.componentName] || null
})
</script>

<template>
  <div class="min-h-full">
    <component :is="currentComponent" v-if="currentComponent" />
    <div v-else class="flex min-h-full items-center justify-center text-sm" style="color: var(--sp-ink-muted);">
      Component not found
    </div>
  </div>
</template>
