<script setup lang="ts">
import type { Component } from 'vue'
import { computed, defineAsyncComponent } from 'vue'

const props = defineProps<{
  componentName: string | null
}>()

const asyncComponentMap: Record<string, Component> = {
  ThemeLanguage: defineAsyncComponent(() => import('@/components/apps/ThemeLanguage/index.vue')),
  UserInfo: defineAsyncComponent(() => import('@/components/apps/UserInfo/index.vue')),
  Style: defineAsyncComponent(() => import('@/components/apps/Style/index.vue')),
  ItemGroupManage: defineAsyncComponent(() => import('@/components/apps/ItemGroupManage/index.vue')),
  UploadFileManager: defineAsyncComponent(() => import('@/components/apps/UploadFileManager/index.vue')),
  ImportExport: defineAsyncComponent(() => import('@/components/apps/ImportExport/index.vue')),
  Users: defineAsyncComponent(() => import('@/components/apps/Users/index.vue')),
  About: defineAsyncComponent(() => import('@/components/apps/About/index.vue')),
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
