<script setup lang="ts">
import { onMounted, ref } from 'vue'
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
const sortStatus = ref(false)
const saving = ref(false)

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
  sortStatus.value = false
  currentGroupType.value = groupType
  refreshList()
}

function handleToggleSort(next: boolean) {
  sortStatus.value = next
  if (!next)
    refreshList()
}

function handleSaveSort() {
  const saveItems: Common.SortItemRequest[] = groups.value.map((el, i) => ({
    id: el.id as number,
    sort: i + 1,
  }))
  saveSort(saveItems).then(({ code, msg }) => {
    if (code === 0) {
      ms.success(t('common.saveSuccess'))
      sortStatus.value = false
      panelState.bumpGroupsVersion()
    }
    else {
      ms.error(`${t('common.saveFail')}: ${msg}`)
    }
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

        <NButton v-if="!sortStatus" size="small" secondary @click="handleToggleSort(true)">
          <template #icon>
            <SvgIcon icon="lucide:arrow-up-down" />
          </template>
          {{ $t('common.sort') }}
        </NButton>

        <template v-else>
          <NButton size="small" secondary @click="handleToggleSort(false)">
            {{ $t('common.cancel') }}
          </NButton>
          <NButton type="warning" size="small" @click="handleSaveSort">
            {{ $t('common.saveSort') }}
          </NButton>
        </template>
      </div>
    </div>

    <div class="sp-gm-list-wrap" :class="{ 'is-sorting': sortStatus }">
      <VueDraggable
        v-model="groups"
        item-key="id"
        :animation="240"
        :delay="220"
        :delay-on-touch-only="true"
        :touch-start-threshold="6"
        :disabled="!sortStatus"
        class="sp-gm-list"
      >
        <div
          v-for="item in groups"
          :key="item.id"
          class="sp-gm-row"
          :class="{ 'cursor-move': sortStatus }"
        >
          <div class="flex items-center gap-2.5 min-w-0">
            <SvgIcon
              :icon="sortStatus ? 'lucide:grip-vertical' : 'lucide:folder'"
              class="text-[16px] shrink-0"
              style="color: var(--sp-ink-muted);"
            />
            <span class="truncate text-[13.5px] font-medium" style="color: var(--sp-ink);">
              {{ item.title }}
            </span>
          </div>

          <div class="flex items-center gap-1.5 shrink-0">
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
              :title="$t('common.delete')"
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
  gap: 14px;
}

.sp-gm-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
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
  border: none;
  background: transparent;
  padding: 5px 14px;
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
  box-shadow: var(--sp-shadow-sm);
}

.sp-gm-list-wrap {
  border-radius: var(--sp-ui-radius);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-subtle);
  padding: 10px;
}

.sp-gm-list-wrap.is-sorting {
  border-style: dashed;
  border-color: var(--sp-accent);
  background-color: var(--sp-accent-tint);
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
  padding: 10px 12px;
  border-radius: var(--sp-ui-radius-sm);
  border: 1px solid var(--sp-border);
  background-color: var(--sp-surface);
  transition: border-color var(--sp-dur-fast) var(--sp-ease),
              box-shadow var(--sp-dur-fast) var(--sp-ease);
}

.sp-gm-row:hover {
  border-color: var(--sp-hover-border);
  box-shadow: 0 0 10px var(--sp-hover-ring);
}
</style>
