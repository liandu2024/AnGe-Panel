<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { NButton, NInput, NSpin, useMessage } from 'naive-ui'
import { getListWithGroups } from '@/api/panel/itemIcon'
import { SvgIcon } from '@/components/common'
import { usePanelState } from '@/store'
import { isImeComposing } from '@/utils/cmn'
import {
  LINK_SLOT_NAME_MAX_LENGTH,
  computeLinkSlotStats,
  getDefaultLinkSlotLabel,
  resolveLinkSlotLabel,
  sanitizeLinkSlotNames,
} from '@/utils/linkSlots'
import { t } from '@/locales'

interface SlotRowView {
  slot: number
  key: string
  defaultLabel: string
  metaLabel: string
  effectiveLabel: string
  itemCount: number
  isCustom: boolean
}

const panelState = usePanelState()
const ms = useMessage()

const loading = ref(false)
const loadedOnce = ref(false)
const saving = ref(false)
const maxLinkCount = ref(1)
const slotItemCounts = ref<number[]>([0])
const draftNames = ref<Record<string, string>>({
  ...sanitizeLinkSlotNames(panelState.panelConfig.linkSlotNames),
})

let loadSeq = 0

function syncDraftsFromStore() {
  draftNames.value = {
    ...sanitizeLinkSlotNames(panelState.panelConfig.linkSlotNames),
  }
}

const normalizedDraftNames = computed(() => sanitizeLinkSlotNames(draftNames.value))

const hasAnyCustomName = computed(() => Object.keys(normalizedDraftNames.value).length > 0)

const slotRows = computed<SlotRowView[]>(() => {
  const rows: SlotRowView[] = []
  const names = normalizedDraftNames.value
  for (let slot = 0; slot < maxLinkCount.value; slot++) {
    const key = String(slot)
    const defaultLabel = getDefaultLinkSlotLabel(slot, t)
    const customName = names[key] || ''
    const isCustom = Boolean(customName)
    const baseMeta = slot === 0 ? t('apps.linkSlotManage.slotPrimaryLabel') : defaultLabel
    rows.push({
      slot,
      key,
      defaultLabel,
      metaLabel: isCustom ? t('apps.linkSlotManage.originalPrefix', { name: defaultLabel }) : baseMeta,
      effectiveLabel: resolveLinkSlotLabel(slot, names, t),
      itemCount: slotItemCounts.value[slot] ?? 0,
      isCustom,
    })
  }
  return rows
})

function commitNamesToStore(scheduleSave = true) {
  const cleaned = sanitizeLinkSlotNames(draftNames.value)
  panelState.panelConfig.linkSlotNames = cleaned
  if (scheduleSave)
    panelState.schedulePanelConfigSave(650)
}

function handleSlotInput(slotKey: string, val: string) {
  draftNames.value = {
    ...draftNames.value,
    [slotKey]: val,
  }
  commitNamesToStore(true)
}

function handleSlotBlur(slotKey: string) {
  const raw = draftNames.value[slotKey] ?? ''
  const trimmed = raw.trim().slice(0, LINK_SLOT_NAME_MAX_LENGTH)
  if (trimmed !== raw) {
    const next = { ...draftNames.value }
    if (trimmed)
      next[slotKey] = trimmed
    else
      delete next[slotKey]
    draftNames.value = next
    commitNamesToStore(true)
  }
}

function handleSlotEnter(slotKey: string, e: KeyboardEvent) {
  if (isImeComposing(e))
    return
  handleSlotBlur(slotKey)
  handleSaveNow()
}

function handleResetSlot(slot: number) {
  const key = String(slot)
  if (!draftNames.value[key])
    return
  const next = { ...draftNames.value }
  delete next[key]
  draftNames.value = next
  commitNamesToStore(true)
}

function handleResetAll() {
  if (!hasAnyCustomName.value)
    return
  draftNames.value = {}
  commitNamesToStore(true)
}

async function handleSaveNow() {
  if (saving.value)
    return
  const cleaned = sanitizeLinkSlotNames(draftNames.value)
  draftNames.value = { ...cleaned }
  panelState.panelConfig.linkSlotNames = cleaned
  saving.value = true
  try {
    const { ok, msg } = await panelState.savePanelConfigToCloud()
    if (ok)
      ms.success(t('apps.baseSettings.configSaved'))
    else
      ms.error(t('apps.baseSettings.configFailed', { message: msg || '' }))
  }
  finally {
    saving.value = false
  }
}

async function loadSlotStats(showRefreshToast = false) {
  const seq = ++loadSeq
  loading.value = true
  try {
    const [websiteRes, webpageRes] = await Promise.all([
      getListWithGroups<Common.ListResponse<Panel.ItemIconGroup[]>>('website'),
      getListWithGroups<Common.ListResponse<Panel.ItemIconGroup[]>>('webpage'),
    ])
    if (seq !== loadSeq)
      return

    const websiteGroups = (websiteRes.code === 0 && Array.isArray(websiteRes.data?.list)) ? websiteRes.data.list : []
    const webpageGroups = (webpageRes.code === 0 && Array.isArray(webpageRes.data?.list)) ? webpageRes.data.list : []
    const stats = computeLinkSlotStats([websiteGroups, webpageGroups])
    maxLinkCount.value = stats.maxLinkCount
    slotItemCounts.value = stats.slotItemCounts
    loadedOnce.value = true

    if (showRefreshToast)
      ms.success(t('apps.linkSlotManage.detectedCount', { count: stats.maxLinkCount }))
  }
  catch {
    if (seq !== loadSeq)
      return
    ms.error(t('common.networkError'))
    loadedOnce.value = true
  }
  finally {
    if (seq === loadSeq)
      loading.value = false
  }
}

watch(
  () => panelState.groupsVersion,
  () => {
    loadSlotStats(false)
  },
)

onMounted(() => {
  syncDraftsFromStore()
  loadSlotStats(false)
})

onBeforeUnmount(() => {
  panelState.flushPendingPanelConfigSave()
})
</script>

<template>
  <div class="sp-link-manage">
    <!-- 顶部标题与操作栏 -->
    <div class="sp-ls-head">
      <div class="sp-ls-head-meta">
        <div class="sp-ls-title-row">
          <h3 class="sp-ls-title">
            {{ $t('apps.linkSlotManage.appName') }}
          </h3>
          <span class="sp-ls-detected-pill font-mono-tabular">
            {{ $t('apps.linkSlotManage.detectedCount', { count: maxLinkCount }) }}
          </span>
        </div>
        <p class="sp-ls-desc">
          {{ $t('apps.linkSlotManage.desc') }}
        </p>
      </div>

      <div class="sp-ls-head-actions">
        <NButton size="small" secondary :loading="loading" @click="loadSlotStats(true)">
          <template #icon>
            <SvgIcon icon="lucide:refresh-cw" />
          </template>
          {{ $t('common.refresh') }}
        </NButton>
        <NButton size="small" secondary :disabled="!hasAnyCustomName" @click="handleResetAll">
          <template #icon>
            <SvgIcon icon="lucide:rotate-ccw" />
          </template>
          {{ $t('apps.linkSlotManage.resetAll') }}
        </NButton>
      </div>
    </div>

    <!-- 首次加载态 -->
    <div v-if="loading && !loadedOnce" class="sp-ls-loading">
      <NSpin size="small" />
    </div>

    <!-- 动态链接槽位列表 -->
    <template v-else>
      <div class="sp-ls-list-card">
        <div
          v-for="row in slotRows"
          :key="row.key"
          class="sp-ls-row"
          :class="{ 'is-custom': row.isCustom }"
        >
          <div class="sp-ls-meta">
            <span class="sp-ls-icon-box" aria-hidden="true">
              <svg
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.8"
                stroke-linecap="round"
                stroke-linejoin="round"
                class="sp-ls-net-svg"
              >
                <rect x="9" y="3" width="6" height="5" rx="1.2" />
                <rect x="3" y="16" width="6" height="5" rx="1.2" />
                <rect x="15" y="16" width="6" height="5" rx="1.2" />
                <path d="M12 8v4" />
                <path d="M6 16v-2a2 2 0 0 1 2-2h8a2 2 0 0 1 2 2v2" />
              </svg>
              <span
                v-if="row.slot > 0"
                class="sp-ls-slot-badge font-mono-tabular"
                :class="{ 'is-accent': row.isCustom }"
              >
                {{ row.slot + 1 }}
              </span>
            </span>

            <div class="sp-ls-meta-text">
              <span class="sp-ls-slot-name" :title="row.metaLabel">
                {{ row.metaLabel }}
              </span>
              <span class="sp-ls-count-tag font-mono-tabular">
                {{ $t('apps.linkSlotManage.itemCount', { count: row.itemCount }) }}
              </span>
            </div>
          </div>

          <div class="sp-ls-input-wrap">
            <NInput
              :value="draftNames[row.key] ?? ''"
              size="small"
              clearable
              :maxlength="LINK_SLOT_NAME_MAX_LENGTH"
              :placeholder="row.defaultLabel"
              :input-props="{ 'aria-label': $t('apps.linkSlotManage.inputAriaLabel', { name: row.defaultLabel }) }"
              @update:value="(v: string) => handleSlotInput(row.key, v)"
              @blur="handleSlotBlur(row.key)"
              @keydown.enter="handleSlotEnter(row.key, $event)"
            />
          </div>

          <div class="sp-ls-status-cell">
            <span v-if="row.isCustom" class="sp-ls-custom-tag">
              <span class="sp-ls-custom-dot" aria-hidden="true" />
              <span>{{ $t('apps.linkSlotManage.customBadge') }}</span>
            </span>
          </div>

          <div class="sp-ls-action-cell">
            <NButton
              size="tiny"
              secondary
              :disabled="!row.isCustom"
              @click="handleResetSlot(row.slot)"
            >
              {{ $t('apps.linkSlotManage.resetOne') }}
            </NButton>
          </div>
        </div>
      </div>

      <!-- 仅 1 个链接时的说明引导 -->
      <div v-if="maxLinkCount <= 1" class="sp-ls-single-hint">
        <SvgIcon icon="lucide:info" class="sp-ls-single-hint-icon" />
        <span>{{ $t('apps.linkSlotManage.singleSlotHint') }}</span>
      </div>

      <!-- 首页切换菜单预览 -->
      <div class="sp-ls-preview">
        <div class="sp-ls-preview-title">
          {{ $t('apps.linkSlotManage.previewTitle') }}
        </div>
        <div class="sp-ls-preview-chips">
          <span
            v-for="row in slotRows"
            :key="`preview-${row.key}`"
            class="sp-ls-preview-chip"
            :class="{ 'is-active': row.slot === 0 }"
          >
            <svg
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.8"
              stroke-linecap="round"
              stroke-linejoin="round"
              class="sp-ls-preview-svg"
              aria-hidden="true"
            >
              <rect x="9" y="3" width="6" height="5" rx="1.2" />
              <rect x="3" y="16" width="6" height="5" rx="1.2" />
              <rect x="15" y="16" width="6" height="5" rx="1.2" />
              <path d="M12 8v4" />
              <path d="M6 16v-2a2 2 0 0 1 2-2h8a2 2 0 0 1 2 2v2" />
            </svg>
            <span
              v-if="row.slot > 0"
              class="sp-ls-preview-num font-mono-tabular"
              :class="{ 'is-accent': row.isCustom }"
            >
              {{ row.slot + 1 }}
            </span>
            <span class="sp-ls-preview-label">{{ row.effectiveLabel }}</span>
            <svg
              v-if="row.slot === 0"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2.2"
              stroke-linecap="round"
              stroke-linejoin="round"
              class="sp-ls-preview-check"
              aria-hidden="true"
            >
              <polyline points="20 6 9 17 4 12" />
            </svg>
          </span>
        </div>
      </div>
    </template>

    <!-- 底部操作栏 -->
    <div class="sp-ls-footer">
      <span class="sp-ls-footer-hint">{{ $t('apps.linkSlotManage.footerHint') }}</span>
      <NButton size="small" type="primary" :loading="saving" @click="handleSaveNow">
        <template #icon>
          <SvgIcon icon="lucide:save" />
        </template>
        {{ $t('common.save') }}
      </NButton>
    </div>
  </div>
</template>

<style scoped>
.sp-link-manage {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.sp-ls-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px 16px;
  flex-wrap: wrap;
}

.sp-ls-head-meta {
  flex: 1;
  min-width: 220px;
}

.sp-ls-title-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.sp-ls-title {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
  line-height: 1.4;
  color: var(--sp-ink);
}

.sp-ls-detected-pill {
  display: inline-flex;
  align-items: center;
  height: 22px;
  padding: 0 9px;
  border-radius: var(--sp-ui-radius-pill);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  color: var(--sp-ink-secondary);
  font-size: 11.5px;
  font-weight: 500;
  line-height: 1;
  white-space: nowrap;
}

.sp-ls-desc {
  margin: 5px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--sp-ink-muted);
}

.sp-ls-head-actions {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.sp-ls-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 160px;
}

.sp-ls-list-card {
  border: 1px solid var(--sp-border);
  border-radius: var(--sp-ui-radius);
  background-color: var(--sp-surface);
  overflow: hidden;
}

.sp-ls-row {
  display: grid;
  grid-template-columns: 184px minmax(0, 1fr) 68px auto;
  align-items: center;
  gap: 12px;
  padding: 11px 14px;
  border-top: 1px solid var(--sp-border);
  transition: background-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-ls-row:first-child {
  border-top: none;
}

.sp-ls-row:hover {
  background-color: var(--sp-subtle);
}

.sp-ls-row:hover .sp-ls-icon-box,
.sp-ls-row:hover .sp-ls-count-tag {
  background-color: var(--sp-surface);
}

.sp-ls-meta {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.sp-ls-icon-box {
  position: relative;
  width: 32px;
  height: 32px;
  border-radius: var(--sp-ui-radius-xs);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  color: var(--sp-ink-secondary);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.sp-ls-net-svg {
  width: 15px;
  height: 15px;
}

.sp-ls-slot-badge {
  position: absolute;
  top: -5px;
  right: -5px;
  min-width: 16px;
  height: 16px;
  padding: 0 4px;
  border-radius: var(--sp-ui-radius-pill);
  border: 1px solid var(--sp-border-strong);
  background-color: var(--sp-surface);
  color: var(--sp-ink-secondary);
  font-size: 10px;
  font-weight: 700;
  line-height: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  box-sizing: border-box;
}

.sp-ls-slot-badge.is-accent {
  border-color: var(--sp-accent);
  background-color: var(--sp-accent);
  color: #ffffff;
}

:global(.dark) .sp-ls-slot-badge.is-accent {
  color: #0a0d12;
}

.sp-ls-meta-text {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}

.sp-ls-slot-name {
  font-size: 12.5px;
  font-weight: 500;
  color: var(--sp-ink);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.sp-ls-count-tag {
  display: inline-flex;
  align-items: center;
  height: 20px;
  padding: 0 6px;
  border-radius: var(--sp-ui-radius-xs);
  background-color: var(--sp-subtle);
  color: var(--sp-ink-muted);
  font-size: 11px;
  line-height: 1;
  white-space: nowrap;
  flex-shrink: 0;
}

.sp-ls-input-wrap {
  min-width: 0;
}

.sp-ls-status-cell {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  min-width: 0;
}

.sp-ls-custom-tag {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 11.5px;
  font-weight: 500;
  color: var(--sp-accent);
  white-space: nowrap;
}

.sp-ls-custom-dot {
  width: 6px;
  height: 6px;
  border-radius: 999px;
  background-color: var(--sp-accent);
  flex-shrink: 0;
}

.sp-ls-action-cell {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  flex-shrink: 0;
}

.sp-ls-single-hint {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 10px 12px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  font-size: 12px;
  line-height: 1.5;
  color: var(--sp-ink-secondary);
}

.sp-ls-single-hint-icon {
  font-size: 15px;
  color: var(--sp-ink-muted);
  margin-top: 1px;
  flex-shrink: 0;
}

.sp-ls-preview {
  padding-top: 14px;
  border-top: 1px solid var(--sp-border);
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.sp-ls-preview-title {
  font-size: 12px;
  font-weight: 500;
  color: var(--sp-ink-secondary);
}

.sp-ls-preview-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.sp-ls-preview-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  padding: 0 11px;
  border-radius: var(--sp-ui-radius-xs);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
  color: var(--sp-ink-secondary);
  font-size: 12px;
  line-height: 1;
  max-width: 196px;
}

.sp-ls-preview-chip.is-active {
  border-color: var(--sp-accent);
  background-color: var(--sp-accent-tint);
  color: var(--sp-accent);
  font-weight: 600;
}

.sp-ls-preview-svg {
  width: 13px;
  height: 13px;
  flex-shrink: 0;
  opacity: 0.86;
}

.sp-ls-preview-num {
  min-width: 16px;
  height: 16px;
  padding: 0 4px;
  border-radius: var(--sp-ui-radius-pill);
  background-color: var(--sp-subtle);
  color: var(--sp-ink-secondary);
  font-size: 10px;
  font-weight: 700;
  line-height: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.sp-ls-preview-num.is-accent {
  background-color: var(--sp-accent);
  color: #ffffff;
}

:global(.dark) .sp-ls-preview-num.is-accent {
  color: #0a0d12;
}

.sp-ls-preview-label {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sp-ls-preview-check {
  width: 13px;
  height: 13px;
  flex-shrink: 0;
}

.sp-ls-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding-top: 14px;
  border-top: 1px solid var(--sp-border);
  flex-wrap: wrap;
}

.sp-ls-footer-hint {
  font-size: 12px;
  color: var(--sp-ink-muted);
}

@media (max-width: 640px) {
  .sp-ls-row {
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 8px 10px;
  }

  .sp-ls-meta {
    grid-column: 1 / 2;
  }

  .sp-ls-action-cell {
    grid-column: 2 / 3;
    grid-row: 1 / 2;
  }

  .sp-ls-input-wrap {
    grid-column: 1 / -1;
  }

  .sp-ls-status-cell {
    display: none;
  }
}
</style>
