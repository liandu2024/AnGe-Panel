<script setup lang="ts">
import type { FormInst, FormRules } from 'naive-ui'
import { NButton, NForm, NFormItem, NInput, useDialog, useMessage } from 'naive-ui'
import { computed, ref } from 'vue'
import { useAppStore, useAuthStore, usePanelState, useUserStore } from '@/store'
import { logout } from '@/api'
import { SvgIcon } from '@/components/common'
import { updateInfo, updatePassword } from '@/api/system/user'
import { isImeComposing, updateLocalUserInfo } from '@/utils/cmn'
import { t } from '@/locales'

const userStore = useUserStore()
const authStore = useAuthStore()
const appStore = useAppStore()
const panelState = usePanelState()
const ms = useMessage()
const dialog = useDialog()

const nickName = ref(authStore.userInfo?.name || '')
const isEditNickNameStatus = ref(false)
const formRef = ref<FormInst | null>(null)
const updatingPassword = ref(false)

const passwordForm = ref({
  oldPassword: '',
  password: '',
  confirmPassword: '',
})

const passwordFormRules = computed<FormRules>(() => ({
  oldPassword: { required: true, trigger: 'blur', message: t('form.required') },
  password: [
    { required: true, trigger: 'blur', message: t('form.required') },
    { min: 4, max: 64, trigger: 'blur', message: t('adminSettingUsers.formRules.passwordLimit') },
  ],
  confirmPassword: { required: true, trigger: 'blur', message: t('form.required') },
}))

function resetPasswordForm() {
  passwordForm.value = {
    oldPassword: '',
    password: '',
    confirmPassword: '',
  }
  formRef.value?.restoreValidation()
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

function submitUpdatePassword() {
  if (updatingPassword.value)
    return
  formRef.value?.validate((errors) => {
    if (errors)
      return

    if (passwordForm.value.password !== passwordForm.value.confirmPassword) {
      ms.error(t('settingUserInfo.confirmPasswordInconsistentMsg'))
      return
    }
    updatingPassword.value = true
    updatePassword(passwordForm.value.oldPassword, passwordForm.value.password)
      .then(({ code, msg }) => {
        if (code === 0) {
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
        updatingPassword.value = false
      })
  })
}

function handleUpdatePassword(e: MouseEvent) {
  e.preventDefault()
  submitUpdatePassword()
}

function handlePasswordEnter(e: KeyboardEvent) {
  if (isImeComposing(e))
    return
  e.preventDefault()
  submitUpdatePassword()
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
    </section>

    <section class="sp-ui-password-section">
      <div class="sp-ui-section-head">
        <h3 class="sp-ui-section-title">
          {{ $t('settingUserInfo.updatePassword') }}
        </h3>
      </div>

      <NForm
        ref="formRef"
        :model="passwordForm"
        :rules="passwordFormRules"
        size="small"
        class="sp-password-form"
      >
        <NFormItem path="oldPassword" :label="$t('settingUserInfo.oldPassword')">
          <NInput
            v-model:value="passwordForm.oldPassword"
            type="password"
            show-password-on="click"
            :input-props="{ autocomplete: 'current-password' }"
            :placeholder="$t('settingUserInfo.oldPassword')"
            @keydown.enter="handlePasswordEnter"
          />
        </NFormItem>

        <NFormItem path="password" :label="$t('settingUserInfo.newPassword')">
          <NInput
            v-model:value="passwordForm.password"
            type="password"
            show-password-on="click"
            :input-props="{ autocomplete: 'new-password' }"
            :placeholder="$t('settingUserInfo.newPassword')"
            @keydown.enter="handlePasswordEnter"
          />
        </NFormItem>

        <NFormItem path="confirmPassword" :label="$t('settingUserInfo.confirmPassword')">
          <NInput
            v-model:value="passwordForm.confirmPassword"
            type="password"
            show-password-on="click"
            :input-props="{ autocomplete: 'new-password' }"
            :placeholder="$t('settingUserInfo.confirmPassword')"
            @keydown.enter="handlePasswordEnter"
          />
        </NFormItem>
      </NForm>
    </section>

    <section class="sp-ui-actions">
      <NButton type="primary" size="small" :loading="updatingPassword" @click="handleUpdatePassword">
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

.sp-ui-value {
  font-size: 13.5px;
  line-height: 1.45;
  color: var(--sp-ink-secondary);
}

.sp-ui-password-section {
  display: flex;
  flex-direction: column;
  padding-bottom: 4px;
  border-bottom: 1px solid var(--sp-border);
}

.sp-ui-section-head {
  margin-bottom: 12px;
}

.sp-ui-section-title {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
  line-height: 1.4;
  color: var(--sp-ink);
}

.sp-password-form {
  max-width: 420px;
}

.sp-ui-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding-top: 0;
}
</style>
