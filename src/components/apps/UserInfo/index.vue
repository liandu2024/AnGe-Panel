<script setup lang="ts">
import type { FormInst, FormRules } from 'naive-ui'
import { NButton, NForm, NFormItem, NInput, NSelect, useDialog, useMessage } from 'naive-ui'
import { computed, ref } from 'vue'
import { useAppStore, useAuthStore, usePanelState, useUserStore } from '@/store'
import { languageOptions } from '@/utils/defaultData'
import type { Language, Theme } from '@/store/modules/app/helper'
import { logout } from '@/api'
import { RoundCardModal, SvgIcon } from '@/components/common'
import { updateInfo, updatePassword } from '@/api/system/user'
import { isImeComposing, updateLocalUserInfo } from '@/utils/cmn'
import { renderLanguageSelectLabel, renderThemeSelectLabel } from '@/utils/choiceIcons'
import { t } from '@/locales'

const userStore = useUserStore()
const authStore = useAuthStore()
const appStore = useAppStore()
const panelState = usePanelState()
const ms = useMessage()
const dialog = useDialog()

const languageValue = ref(appStore.language)
const themeValue = ref(appStore.theme)
const nickName = ref(authStore.userInfo?.name || '')
const isEditNickNameStatus = ref(false)
const formRef = ref<FormInst | null>(null)

const languageSelectOptions = computed<{ label: string; key: Language; value: Language }[]>(() => [
  { label: t('login.languageAuto'), key: 'auto', value: 'auto' },
  ...languageOptions,
])

const themeOptions = computed<{ label: string; key: string; value: Theme }[]>(() => [
  { label: t('apps.userInfo.themeStyle.auto').trim(), key: 'auto', value: 'auto' },
  { label: t('apps.userInfo.themeStyle.light').trim(), key: 'light', value: 'light' },
  { label: t('apps.userInfo.themeStyle.dark').trim(), key: 'dark', value: 'dark' },
])

const updatePasswordModalState = ref({
  show: false,
  loading: false,
  form: {
    password: '',
    oldPassword: '',
    confirmPassword: '',
  },
})

const updatePasswordModalFormRules: FormRules = {
  oldPassword: { required: true, trigger: 'blur', message: t('form.required') },
  password: [
    { required: true, trigger: 'blur', message: t('form.required') },
    { min: 6, max: 64, trigger: 'blur', message: t('adminSettingUsers.formRules.passwordLimit') },
  ],
  confirmPassword: { required: true, trigger: 'blur', message: t('form.required') },
}

function resetPasswordForm() {
  updatePasswordModalState.value.form = {
    password: '',
    oldPassword: '',
    confirmPassword: '',
  }
}

async function logoutApi() {
  try {
    await logout()
  }
  catch {
    // 即使接口失败也清理本地会话
  }
  finally {
    userStore.resetUserInfo()
    authStore.removeToken()
    panelState.removeState()
    appStore.removeToken()
    ms.success(t('settingUserInfo.logoutSuccess'))
    location.reload()
  }
}

function handleSaveInfoEnter(e: KeyboardEvent) {
  if (isImeComposing(e))
    return
  e.preventDefault()
  handleSaveInfo()
}

function handleSaveInfo() {
  const nextName = nickName.value.trim()
  if (!nextName) {
    ms.warning(t('form.required'))
    return
  }
  updateInfo(nextName).then(({ code, msg }) => {
    if (code === 0) {
      updateLocalUserInfo()
      isEditNickNameStatus.value = false
      ms.success(t('common.saveSuccess'))
    }
    else {
      ms.error(`${t('common.editFail')}: ${msg}`)
    }
  })
}

function handleUpdatePassword(e: MouseEvent) {
  e.preventDefault()
  formRef.value?.validate((errors) => {
    if (errors)
      return

    if (updatePasswordModalState.value.form.password !== updatePasswordModalState.value.form.confirmPassword) {
      ms.error(t('settingUserInfo.confirmPasswordInconsistentMsg'))
      return
    }
    updatePasswordModalState.value.loading = true
    updatePassword(updatePasswordModalState.value.form.oldPassword, updatePasswordModalState.value.form.password)
      .then(({ code, msg }) => {
        if (code === 0) {
          updatePasswordModalState.value.show = false
          resetPasswordForm()
          ms.success(t('common.success'))
        }
        else {
          ms.error(msg || t('common.failed'))
        }
      })
      .catch(() => {
        ms.error(t('common.serverError'))
      })
      .finally(() => {
        updatePasswordModalState.value.loading = false
      })
  })
}

function handleLogout() {
  dialog.warning({
    title: t('common.warning'),
    content: t('settingUserInfo.confirmLogoutText'),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: () => {
      logoutApi()
    },
  })
}

function handleChangeLanguage(value: Language) {
  languageValue.value = value
  appStore.setLanguage(value)
  location.reload()
}

function handleChangeTheme(value: Theme) {
  themeValue.value = value
  appStore.setTheme(value)
}
</script>

<template>
  <div class="sp-userinfo-wrap">
    <section class="sp-ui-section">
      <div class="sp-ui-row">
        <div>
          <div class="sp-ui-label">
            {{ $t('common.username') }}
          </div>
          <div class="sp-ui-value font-mono-tabular">
            {{ authStore.userInfo?.username }}
          </div>
        </div>
      </div>

      <div class="sp-ui-row">
        <div class="flex-1 min-w-0">
          <div class="sp-ui-label">
            {{ $t('common.nikeName') }}
          </div>
          <div v-if="!isEditNickNameStatus" class="flex items-center gap-3 mt-1">
            <span class="sp-ui-value">{{ authStore.userInfo?.name || '-' }}</span>
            <NButton size="tiny" secondary @click="nickName = authStore.userInfo?.name || ''; isEditNickNameStatus = true">
              {{ $t('common.edit') }}
            </NButton>
          </div>
          <div v-else class="flex items-center gap-2 mt-1 max-w-[300px]">
            <NInput
              v-model:value="nickName"
              size="small"
              type="text"
              :input-props="{ enterkeyhint: 'done' }"
              :placeholder="$t('common.inputPlaceholder')"
              @keydown.enter="handleSaveInfoEnter"
            />
            <NButton size="small" type="primary" @click="handleSaveInfo">
              {{ $t('common.save') }}
            </NButton>
            <NButton size="small" secondary @click="isEditNickNameStatus = false">
              {{ $t('common.cancel') }}
            </NButton>
          </div>
        </div>
      </div>

      <div class="sp-ui-row">
        <div>
          <div class="sp-ui-label">
            {{ $t('common.language') }}
          </div>
          <div class="sp-ui-hint">
            {{ $t('apps.userInfo.languageHint') }}
          </div>
        </div>
        <div class="w-[188px]">
          <NSelect
            v-model:value="languageValue"
            size="small"
            :options="languageSelectOptions"
            :render-label="renderLanguageSelectLabel"
            @update:value="handleChangeLanguage"
          />
        </div>
      </div>

      <div class="sp-ui-row">
        <div>
          <div class="sp-ui-label">
            {{ $t('apps.userInfo.theme') }}
          </div>
          <div class="sp-ui-hint">
            {{ $t('apps.userInfo.themeHint') }}
          </div>
        </div>
        <div class="w-[188px]">
          <NSelect
            v-model:value="themeValue"
            size="small"
            :options="themeOptions"
            :render-label="renderThemeSelectLabel"
            @update:value="handleChangeTheme"
          />
        </div>
      </div>
    </section>

    <section class="sp-ui-actions">
      <NButton size="small" secondary @click="resetPasswordForm(); updatePasswordModalState.show = true">
        <template #icon>
          <SvgIcon icon="lucide:key-round" />
        </template>
        {{ $t('settingUserInfo.updatePassword') }}
      </NButton>

      <NButton size="small" secondary type="error" @click="handleLogout">
        <template #icon>
          <SvgIcon icon="lucide:log-out" />
        </template>
        {{ $t('settingUserInfo.logout') }}
      </NButton>
    </section>

    <RoundCardModal
      v-model:show="updatePasswordModalState.show"
      size="small"
      preset="card"
      style="width: 400px; max-width: 92vw;"
      :title="$t('settingUserInfo.updatePassword')"
    >
      <NForm ref="formRef" :model="updatePasswordModalState.form" :rules="updatePasswordModalFormRules">
        <NFormItem path="oldPassword" :label="$t('settingUserInfo.oldPassword')">
          <NInput
            v-model:value="updatePasswordModalState.form.oldPassword"
            type="password"
            show-password-on="click"
            :input-props="{ autocomplete: 'current-password' }"
            :placeholder="$t('settingUserInfo.oldPassword')"
          />
        </NFormItem>

        <NFormItem path="password" :label="$t('settingUserInfo.newPassword')">
          <NInput
            v-model:value="updatePasswordModalState.form.password"
            type="password"
            show-password-on="click"
            :input-props="{ autocomplete: 'new-password' }"
            :placeholder="$t('settingUserInfo.newPassword')"
          />
        </NFormItem>

        <NFormItem path="confirmPassword" :label="$t('settingUserInfo.confirmPassword')">
          <NInput
            v-model:value="updatePasswordModalState.form.confirmPassword"
            type="password"
            show-password-on="click"
            :input-props="{ autocomplete: 'new-password' }"
            :placeholder="$t('settingUserInfo.confirmPassword')"
          />
        </NFormItem>
      </NForm>

      <template #footer>
        <div class="flex justify-end gap-2">
          <NButton size="small" secondary @click="updatePasswordModalState.show = false">
            {{ $t('common.cancel') }}
          </NButton>
          <NButton type="primary" size="small" :loading="updatePasswordModalState.loading" @click="handleUpdatePassword">
            {{ $t('common.save') }}
          </NButton>
        </div>
      </template>
    </RoundCardModal>
  </div>
</template>

<style scoped>
.sp-userinfo-wrap {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.sp-ui-section {
  display: flex;
  flex-direction: column;
}

.sp-ui-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 0;
  border-bottom: 1px solid var(--sp-border);
  flex-wrap: wrap;
}

.sp-ui-row:first-child {
  padding-top: 0;
}

.sp-ui-label {
  font-size: 13px;
  font-weight: 500;
  line-height: 1.45;
  color: var(--sp-ink);
}

.sp-ui-hint {
  font-size: 12px;
  line-height: 1.5;
  color: var(--sp-ink-muted);
  margin-top: 4px;
}

.sp-ui-value {
  font-size: 13.5px;
  line-height: 1.45;
  color: var(--sp-ink-secondary);
}

.sp-ui-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding-top: 0;
}
</style>
