<script setup lang="ts">
import { nextTick, onMounted, ref } from 'vue'
import type { FormInst, FormRules } from 'naive-ui'
import { NButton, NForm, NFormItem, NInput, useDialog, useMessage } from 'naive-ui'
import { VueDraggable } from 'vue-draggable-plus'
import { deletes, edit, getList, saveSort } from '@/api/panel/itemIconGroup'
import { RoundCardModal, SvgIcon } from '@/components/common'
import { usePanelState } from '@/store'
import { isImeComposing } from '@/utils/cmn'
import { t } from '@/locales'

interface EditModalArg {
  show: boolean
  editStatus: number
  model: Panel.ItemIconGroup
  rules: FormRules
}

const formRef = ref<FormInst | null>(null)
const ms = useMessage()
const dialog = useDialog()
const panelState = usePanelState()
const saving = ref(false)
const dragging = ref(false)
let sortSeq = 0

function createDefaultGroup(groupType: 'website' | 'webpage'): Panel.ItemIconGroup {
  return {
    title: '',
    icon: 'lucide:folder',
    sort: 9999,
    groupType,
  }
}

const groups = ref<Panel.ItemIconGroup[]>([])
const currentGroupType = ref<'website' | 'webpage'>('website')

const editModalArg = ref<EditModalArg>({
  show: false,
  editStatus: 1,
  model: createDefaultGroup('website'),
  rules: {
    title: [
      {
        required: true,
        trigger: 'blur',
        message: t('form.required'),
      },
    ],
  },
})

function handleAddGroup() {
  editModalArg.value.editStatus = 1
  editModalArg.value.model = createDefaultGroup(currentGroupType.value)
  editModalArg.value.show = true
}

function handleEditGroup(groupInfo: Panel.ItemIconGroup) {
  editModalArg.value.editStatus = 2
  editModalArg.value.model = { ...groupInfo }
  editModalArg.value.show = true
}

function handleSwitchGroupType(groupType: 'website' | 'webpage') {
  if (currentGroupType.value === groupType)
    return
  currentGroupType.value = groupType
  refreshList()
}

function handleDragStart() {
  dragging.value = true
}

function handleDragEnd() {
  dragging.value = false
}

function handleDragSortUpdate() {
  const reqSeq = ++sortSeq
  const reqType = currentGroupType.value
  nextTick(() => {
    if (reqSeq !== sortSeq || reqType !== currentGroupType.value)
      return
    const saveItems: Common.SortItemRequest[] = groups.value
      .filter(el => typeof el.id === 'number')
      .map((el, i) => ({
        id: el.id as number,
        sort: i + 1,
      }))
    if (saveItems.length === 0)
      return
    saveSort(saveItems).then(({ code, msg }) => {
      if (reqSeq !== sortSeq)
        return
      if (code === 0) {
        ms.success(t('common.saveSuccess'))
        panelState.bumpGroupsVersion()
      }
      else {
        ms.error(`${t('common.saveFail')}: ${msg || ''}`)
        refreshList()
      }
    }).catch(() => {
      if (reqSeq !== sortSeq)
        return
      ms.error(t('common.networkError'))
      refreshList()
    })
  })
}

function handleDelete(groupInfo: Panel.ItemIconGroup) {
  dialog.warning({
    title: t('common.warning'),
    content: t('apps.itemGroupManage.deleteWarnText', { name: groupInfo.title }),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: () => {
      if (!groupInfo.id)
        return
      deletes([groupInfo.id]).then(({ code, msg }) => {
        if (code !== 0) {
          ms.error(`${t('common.deleteFail')}: ${msg || ''}`)
        }
        else {
          ms.success(t('common.deleteSuccess'))
          refreshList()
          panelState.bumpGroupsVersion()
        }
      })
    },
  })
}

function handleSaveGroupEnter(e: KeyboardEvent) {
  if (isImeComposing(e))
    return
  e.preventDefault()
  handleSaveGroup()
}

function handleSaveGroup() {
  formRef.value?.validate((errors) => {
    if (errors)
      return
    saving.value = true
    edit({
      ...editModalArg.value.model,
      title: (editModalArg.value.model.title || '').trim(),
      groupType: editModalArg.value.model.groupType || currentGroupType.value,
    }).then(({ code, msg }) => {
      if (code !== 0) {
        ms.error(msg || t('common.saveFail'))
        return
      }
      ms.success(t('common.saveSuccess'))
      refreshList()
      panelState.bumpGroupsVersion()
      editModalArg.value.show = false
      editModalArg.value.model = createDefaultGroup(currentGroupType.value)
    }).finally(() => {
      saving.value = false
    })
  })
}

let listSeq = 0

function refreshList() {
  const seq = ++listSeq
  const reqType = currentGroupType.value
  getList<Common.ListResponse<Panel.ItemIconGroup[]>>(reqType).then(({ code, data }) => {
    if (seq !== listSeq || reqType !== currentGroupType.value)
      return
    if (code === 0)
      groups.value = data.list || []
  })
}

onMounted(() => {
  refreshList()
})
</script>

<template>
  <div class="sp-group-manage">
    <div class="sp-gm-toolbar">
      <div class="sp-segment-group" role="group" :aria-label="$t('apps.itemGroupManage.appName')">
        <button
          type="button"
          class="sp-segment-btn"
          :class="{ 'is-active': currentGroupType === 'website' }"
          :aria-pressed="currentGroupType === 'website'"
          @click="handleSwitchGroupType('website')"
        >
          {{ $t('common.websiteNav') }}
        </button>
        <button
          type="button"
          class="sp-segment-btn"
          :class="{ 'is-active': currentGroupType === 'webpage' }"
          :aria-pressed="currentGroupType === 'webpage'"
          @click="handleSwitchGroupType('webpage')"
        >
          {{ $t('common.webpageFav') }}
        </button>
      </div>

      <div class="flex items-center gap-2">
        <NButton type="primary" size="small" @click="handleAddGroup">
          <template #icon>
            <SvgIcon icon="lucide:plus" />
          </template>
          {{ $t('common.add') }}
        </NButton>
      </div>
    </div>

    <div class="sp-gm-list-wrap" :class="{ 'is-dragging': dragging }">
      <VueDraggable
        v-model="groups"
        item-key="id"
        handle=".sp-gm-drag-handle"
        ghost-class="sp-gm-row-ghost"
        chosen-class="sp-gm-row-chosen"
        :animation="220"
        class="sp-gm-list"
        @start="handleDragStart"
        @end="handleDragEnd"
        @update="handleDragSortUpdate"
      >
        <div
          v-for="item in groups"
          :key="item.id"
          class="sp-gm-row"
        >
          <div class="flex items-center gap-2.5 min-w-0">
            <span
              class="sp-gm-drag-handle"
              role="button"
              tabindex="-1"
              :aria-label="$t('common.sort')"
            >
              <svg
                viewBox="0 0 16 16"
                width="15"
                height="15"
                fill="currentColor"
                aria-hidden="true"
              >
                <circle cx="5.5" cy="3.5" r="1.2" />
                <circle cx="10.5" cy="3.5" r="1.2" />
                <circle cx="5.5" cy="8" r="1.2" />
                <circle cx="10.5" cy="8" r="1.2" />
                <circle cx="5.5" cy="12.5" r="1.2" />
                <circle cx="10.5" cy="12.5" r="1.2" />
              </svg>
            </span>
            <SvgIcon
              icon="lucide:folder"
              class="text-[16px] shrink-0"
              style="color: var(--sp-ink-muted);"
            />
            <span class="truncate text-[13.5px] font-medium" style="color: var(--sp-ink);">
              {{ item.title }}
            </span>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <NButton size="tiny" secondary @click="handleEditGroup(item)">
              <template #icon>
                <SvgIcon icon="lucide:square-pen" />
              </template>
              {{ $t('common.edit') }}
            </NButton>
            <NButton
              size="tiny"
              secondary
              type="error"
              :aria-label="$t('common.delete')"
              @click="handleDelete(item)"
            >
              <template #icon>
                <SvgIcon icon="lucide:trash-2" />
              </template>
            </NButton>
          </div>
        </div>
      </VueDraggable>

      <div v-if="groups.length === 0" class="py-10 text-center text-sm" style="color: var(--sp-ink-muted);">
        {{ $t('common.noData') }}
      </div>
    </div>

    <RoundCardModal
      v-model:show="editModalArg.show"
      size="small"
      :title="editModalArg.editStatus === 1 ? $t('common.add') : $t('common.edit')"
      style="width: 400px; max-width: 92vw;"
    >
      <NForm ref="formRef" :model="editModalArg.model" :rules="editModalArg.rules" @keydown.enter="handleSaveGroupEnter">
        <NFormItem path="title" :label="$t('apps.itemGroupManage.groupName')">
          <NInput
            v-model:value="editModalArg.model.title"
            type="text"
            :maxlength="20"
            show-count
            :input-props="{ enterkeyhint: 'done' }"
          />
        </NFormItem>
      </NForm>
      <template #footer>
        <div class="flex justify-end gap-2">
          <NButton size="small" secondary @click="editModalArg.show = false">
            {{ $t('common.cancel') }}
          </NButton>
          <NButton type="primary" size="small" :loading="saving" @click="handleSaveGroup">
            {{ $t('common.confirm') }}
          </NButton>
        </div>
      </template>
    </RoundCardModal>
  </div>
</template>

<style scoped>
.sp-group-manage {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.sp-gm-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.sp-segment-group {
  display: inline-flex;
  padding: 2px;
  gap: 2px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
}

.sp-segment-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 30px;
  border: none;
  background: transparent;
  padding: 0 14px;
  border-radius: var(--sp-ui-radius-xs);
  font-size: 12.5px;
  font-weight: 500;
  color: var(--sp-ink-secondary);
  cursor: pointer;
  transition: background-color var(--sp-dur-fast) var(--sp-ease), color var(--sp-dur-fast) var(--sp-ease);
}

.sp-segment-btn.is-active {
  background-color: var(--sp-surface);
  color: var(--sp-accent);
}

.sp-gm-list-wrap {
  border-radius: var(--sp-ui-radius);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  padding: 10px;
}

.sp-gm-list-wrap.is-dragging {
  border-color: var(--sp-hover-border);
}

.sp-gm-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.sp-gm-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 14px 10px 10px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
  transition: border-color var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-gm-row:hover {
  border-color: var(--sp-hover-border);
}

.sp-gm-drag-handle {
  width: 24px;
  height: 28px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  color: var(--sp-ink-muted);
  border-radius: var(--sp-ui-radius-xs);
  cursor: grab;
  touch-action: none;
  user-select: none;
  transition: color var(--sp-dur-fast) var(--sp-ease),
              background-color var(--sp-dur-fast) var(--sp-ease);
}

.sp-gm-drag-handle:hover {
  color: var(--sp-ink);
  background-color: var(--sp-subtle);
}

.sp-gm-drag-handle:active {
  cursor: grabbing;
  color: var(--sp-accent);
}

.sp-gm-row-chosen {
  border-color: var(--sp-accent);
}

.sp-gm-row-ghost {
  opacity: 0.45;
  border-style: dashed;
  border-color: var(--sp-accent);
  background-color: var(--sp-accent-tint);
}
</style>
