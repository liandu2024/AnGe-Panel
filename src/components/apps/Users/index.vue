<script lang="ts" setup>
import { computed, h, onMounted, reactive, ref } from 'vue'
import { NButton, NDataTable, NDropdown, NInput, NTag, useDialog, useMessage } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import EditUser from './EditUser/index.vue'
import { getPublicVisitUser, setPublicVisitUser, deletes as usersDeletes, getList as usersGetList } from '@/api/panel/users'
import { AppPagination, SvgIcon } from '@/components/common'
import { useAuthStore } from '@/store'
import { isImeComposing } from '@/utils/cmn'
import { isApiErrorNotified } from '@/utils/request/apiMessage'
import { t } from '@/locales'
import { AdminAuthRole } from '@/enums/admin'

const message = useMessage()
const authStore = useAuthStore()
const tableIsLoading = ref<boolean>(false)
const editUserDialogShow = ref<boolean>(false)
const keyword = ref<string>('')
const editUserUserInfo = ref<User.Info>()
const dialog = useDialog()
const publicVisitUserId = ref<number | null>(null)
const userList = ref<User.Info[]>([])

const createColumns = ({
  update,
}: {
  update: (row: User.Info) => void
}): DataTableColumns<User.Info> => {
  return [
    {
      title: t('common.username'),
      key: 'username',
      render(row: User.Info) {
        const badges = []
        if (publicVisitUserId.value && publicVisitUserId.value === row.id)
          badges.push(h(NTag, { size: 'tiny', type: 'success', bordered: false }, { default: () => t('adminSettingUsers.pblicText') }))
        if (row.username === authStore.userInfo?.username)
          badges.push(h(NTag, { size: 'tiny', type: 'info', bordered: false }, { default: () => t('adminSettingUsers.currentUseUsername') }))

        return h('div', { class: 'flex items-center gap-1.5 flex-wrap' }, [
          h('span', { class: 'font-medium' }, row.username || '-'),
          ...badges,
        ])
      },
    },
    {
      title: t('common.nikeName'),
      key: 'name',
    },
    {
      title: t('adminSettingUsers.role'),
      key: 'role',
      render(row) {
        switch (row.role) {
          case AdminAuthRole.admin:
            return h(NTag, { size: 'small', type: 'info', bordered: false }, { default: () => t('common.role.admin') })
          case AdminAuthRole.regularUser:
            return h(NTag, { size: 'small', bordered: false }, { default: () => t('common.role.regularUser') })
          default:
            return '-'
        }
      },
    },
    {
      title: t('common.action'),
      key: 'action',
      width: 72,
      render(row) {
        const btn = h(
          NButton,
          {
            'strong': true,
            'tertiary': true,
            'size': 'small',
            'title': t('common.action'),
            'aria-label': t('common.action'),
          },
          { default: () => h(SvgIcon, { icon: 'lucide:ellipsis' }) },
        )

        return h(NDropdown, {
          trigger: 'click',
          onSelect(key: string | number) {
            switch (key) {
              case 'update':
                update(row)
                break
              case 'publicMode':
                if (publicVisitUserId.value && publicVisitUserId.value === row.id) {
                  setPublicVisitUser(null).then(({ code, msg }) => {
                    if (code === 0) {
                      publicVisitUserId.value = null
                      message.success(t('common.success'))
                    }
                    else {
                      message.error(msg || t('common.failed'))
                    }
                  })
                }
                else {
                  setPublicVisitUser(row.id as number).then(({ code, msg }) => {
                    if (code === 0) {
                      publicVisitUserId.value = row.id as number
                      message.success(t('common.success'))
                    }
                    else {
                      message.error(msg || t('common.failed'))
                    }
                  })
                }
                break
              case 'delete':
                dialog.warning({
                  title: t('common.warning'),
                  content: t('adminSettingUsers.deletePromptContent', { name: row.name, username: row.username }),
                  positiveText: t('common.confirm'),
                  negativeText: t('common.cancel'),
                  transformOrigin: 'center',
                  onPositiveClick: () => {
                    deletes([row.id as number])
                  },
                })
                break
              default:
                break
            }
          },
          options: [
            { label: t('common.edit'), key: 'update' },
            {
              label: (publicVisitUserId.value && publicVisitUserId.value === row.id)
                ? t('adminSettingUsers.unsetPublicMode')
                : t('adminSettingUsers.setPublicMode'),
              key: 'publicMode',
            },
            { label: t('common.delete'), key: 'delete' },
          ],
        }, { default: () => btn })
      },
    },
  ]
}

const columns = computed<DataTableColumns<User.Info>>(() => createColumns({
  update(row: User.Info) {
    editUserUserInfo.value = { ...row }
    editUserDialogShow.value = true
  },
}))

const userPageSizes = [10, 30, 50, 100]

const pagination = reactive({
  page: 1,
  pageSize: 10,
  itemCount: 0,
})

function handlePageChange(page: number) {
  pagination.page = page
  getList(page)
}

function handlePageSizeChange(pageSize: number) {
  pagination.pageSize = pageSize
  pagination.page = 1
  getList(1)
}

function handleSearchEnter(e: KeyboardEvent) {
  if (isImeComposing(e))
    return
  handleSearch()
}

function handleSearch() {
  pagination.page = 1
  getList(1)
}

function handleAdd() {
  editUserUserInfo.value = {}
  editUserDialogShow.value = true
}

function handleDone() {
  editUserDialogShow.value = false
  message.success(t('common.success'))
  getList(null)
}

let userListSeq = 0

async function getList(page: number | null) {
  const seq = ++userListSeq
  tableIsLoading.value = true
  try {
    const req: AdminUserManage.GetListRequest = {
      page: page || pagination.page,
      limit: pagination.pageSize,
    }
    const kw = keyword.value.trim()
    if (kw)
      req.keyword = kw

    const { code, data } = await usersGetList<Common.ListResponse<User.Info[]>>(req)
    if (seq !== userListSeq)
      return
    if (code === 0) {
      pagination.itemCount = data.count || 0
      userList.value = data.list || []
    }
  }
  finally {
    if (seq === userListSeq)
      tableIsLoading.value = false
  }
}

async function deletes(ids: number[]) {
  const res = await usersDeletes(ids)
  if (res.code === 0) {
    message.success(t('common.deleteSuccess'))
    getList(null)
  }
  else if (!isApiErrorNotified(res)) {
    message.error(res.msg || t('common.deleteFail'))
  }
}

onMounted(() => {
  getPublicVisitUser<User.Info>().then(({ code, data }) => {
    if (code === 0)
      publicVisitUserId.value = data?.id || null
  })
  getList(1)
})
</script>

<template>
  <div class="sp-users-wrap">
    <div class="sp-users-notice">
      {{ $t('adminSettingUsers.alertText') }}
    </div>

    <div class="sp-users-toolbar">
      <div class="flex items-center gap-2 flex-1 max-w-[300px]">
        <NInput
          v-model:value="keyword"
          size="small"
          clearable
          :input-props="{ type: 'search', enterkeyhint: 'search', autocorrect: 'off', autocapitalize: 'none', spellcheck: false }"
          :placeholder="$t('adminSettingUsers.searchPlaceholder')"
          @keydown.enter="handleSearchEnter"
          @clear="handleSearch"
        />
        <NButton size="small" secondary @click="handleSearch">
          {{ $t('common.search') }}
        </NButton>
      </div>

      <NButton type="primary" size="small" @click="handleAdd">
        <template #icon>
          <SvgIcon icon="lucide:user-plus" />
        </template>
        {{ $t('common.add') }}
      </NButton>
    </div>

    <NDataTable
      :columns="columns"
      :data="userList"
      :pagination="false"
      :bordered="false"
      :loading="tableIsLoading"
      :remote="true"
    />

    <AppPagination
      :page="pagination.page"
      :page-size="pagination.pageSize"
      :item-count="pagination.itemCount"
      :page-sizes="userPageSizes"
      :bordered="false"
      @update:page="handlePageChange"
      @update:page-size="handlePageSizeChange"
    />

    <EditUser v-model:visible="editUserDialogShow" :user-info="editUserUserInfo" @done="handleDone" />
  </div>
</template>

<style scoped>
.sp-users-wrap {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.sp-users-notice {
  font-size: 12.5px;
  line-height: 1.5;
  color: var(--sp-ink-secondary);
}

.sp-users-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}
</style>
