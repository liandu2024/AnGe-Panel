<script setup lang="ts">
import { computed } from 'vue'
import { NPagination } from 'naive-ui'
import { t } from '@/locales'

const props = withDefaults(defineProps<{
  page: number
  pageSize: number
  itemCount: number
  pageSizes?: number[]
  showSizePicker?: boolean
  pageSlot?: number
  summaryText?: string
  bordered?: boolean
}>(), {
  pageSizes: () => [10, 20, 50, 100],
  showSizePicker: true,
  pageSlot: 5,
  summaryText: '',
  bordered: true,
})

const emit = defineEmits<{
  (e: 'update:page', page: number): void
  (e: 'update:pageSize', pageSize: number): void
}>()

const resolvedSummary = computed(() => {
  if (props.summaryText)
    return props.summaryText
  const total = Math.max(0, Number(props.itemCount) || 0)
  if (total === 0)
    return t('apps.uploadsFileManager.pageSummaryEmpty')
  const safeSize = Math.max(1, Number(props.pageSize) || 10)
  const safePage = Math.max(1, Number(props.page) || 1)
  const start = Math.min(total, (safePage - 1) * safeSize + 1)
  const end = Math.min(total, safePage * safeSize)
  return t('apps.uploadsFileManager.pageSummary', { start, end, total })
})

function handleUpdatePage(nextPage: number) {
  emit('update:page', nextPage)
}

function handleUpdatePageSize(nextSize: number) {
  emit('update:pageSize', nextSize)
}
</script>

<template>
  <div v-if="itemCount > 0" class="sp-pagination-bar" :class="{ 'is-bordered': bordered }">
    <span class="sp-pagination-summary font-mono-tabular">{{ resolvedSummary }}</span>
    <NPagination
      :page="page"
      :page-size="pageSize"
      :item-count="itemCount"
      :page-sizes="pageSizes"
      :show-size-picker="showSizePicker"
      :page-slot="pageSlot"
      size="small"
      @update:page="handleUpdatePage"
      @update:page-size="handleUpdatePageSize"
    />
  </div>
</template>

<style scoped>
.sp-pagination-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.sp-pagination-bar.is-bordered {
  padding-top: 12px;
  border-top: 1px solid var(--sp-border);
}

.sp-pagination-summary {
  font-size: 12px;
  line-height: 1.4;
  color: var(--sp-ink-muted);
}

@media (max-width: 540px) {
  .sp-pagination-bar {
    justify-content: center;
  }
}
</style>
