<script setup lang="ts">
import type { FormInst, FormItemInst, FormRules, InputInst } from 'naive-ui'
import { NButton, NForm, NFormItem, NInput, useDialog, useMessage } from 'naive-ui'
import { computed, nextTick, ref, watch } from 'vue'
import { useAppStore, useAuthStore, usePanelState, useUserStore } from '@/store'
import { logout } from '@/api'
import { SvgIcon } from '@/components/common'
import { updateInfo, updatePassword } from '@/api/system/user'
import { isImeComposing, updateLocalUserInfo } from '@/utils/cmn'
import { isApiErrorNotified } from '@/utils/request/apiMessage'
import { t } from '@/locales'

const userStore = useUserStore()
const authStore = useAuthStore()
const appStore = useAppStore()
const panelState = usePanelState()
const ms = useMessage()
const dialog = useDialog()

const nickName = ref(authStore.userInfo?.name || '')
const isEditNickNameStatus = ref(false)
const nickNameError = ref('')
const nickNameShake = ref(false)
const nickNameInputRef = ref<InputInst | null>(null)
const formRef = ref<FormInst | null>(null)
const oldPasswordInputRef = ref<InputInst | null>(null)
const newPasswordInputRef = ref<InputInst | null>(null)
const confirmPasswordInputRef = ref<InputInst | null>(null)
const newPasswordItemRef = ref<FormItemInst | null>(null)
const confirmPasswordItemRef = ref<FormItemInst | null>(null)
const passwordMismatchShake = ref(false)
const oldPasswordServerError = ref('')
const updatingPassword = ref(false)

function triggerPasswordMismatchShake() {
  passwordMismatchShake.value = false
  requestAnimationFrame(() => {
    passwordMismatchShake.value = true
    window.setTimeout(() => {
      passwordMismatchShake.value = false
    }, 280)
  })
}

function triggerNickNameShake() {
  nickNameShake.value = false
  requestAnimationFrame(() => {
    nickNameShake.value = true
    window.setTimeout(() => {
      nickNameShake.value = false
    }, 280)
  })
}

const passwordForm = ref({
  oldPassword: '',
  password: '',
  confirmPassword: '',
})

const passwordFormRules = computed<FormRules>(() => ({
  oldPassword: {
    required: true,
    trigger: 'blur',
    validator: (_rule, value: string) => {
      if (!(value || '').trim())
        return new Error(t('settingUserInfo.oldPasswordRequired'))
      return true
    },
  },
  password: [
    {
      required: true,
      trigger: 'blur',
      validator: (_rule, value: string) => {
        if (!(value || '').trim())
          return new Error(t('settingUserInfo.newPasswordRequired'))
        return true
      },
    },
    { min: 4, max: 64, trigger: 'blur', message: t('adminSettingUsers.formRules.passwordLimit') },
    {
      trigger: ['blur', 'password-sync'],
      validator: (_rule, value: string) => {
        if (value && passwordForm.value.confirmPassword && value !== passwordForm.value.confirmPassword)
          return new Error(t('settingUserInfo.confirmPasswordInconsistentMsg'))
        return true
      },
    },
  ],
  confirmPassword: [
    {
      required: true,
      trigger: 'blur',
      validator: (_rule, value: string) => {
        if (!value)
          return new Error(t('settingUserInfo.confirmPasswordRequired'))
        return true
      },
    },
    {
      trigger: ['blur', 'password-sync'],
      validator: (_rule, value: string) => {
        if (value && passwordForm.value.password && value !== passwordForm.value.password)
          return new Error(t('settingUserInfo.confirmPasswordInconsistentMsg'))
        return true
      },
    },
  ],
}))

function syncPasswordPairValidation() {
  if (!passwordForm.value.password || !passwordForm.value.confirmPassword)
    return
  newPasswordItemRef.value?.validate({ trigger: 'password-sync' }).catch(() => {})
  confirmPasswordItemRef.value?.validate({ trigger: 'password-sync' }).catch(() => {})
}

watch(
  [() => passwordForm.value.password, () => passwordForm.value.confirmPassword],
  ([pwd, confirmPwd]) => {
    // 任意一框修改后若两者已一致，立即同步清除两框不一致高亮
    if (pwd && confirmPwd && pwd === confirmPwd)
      syncPasswordPairValidation()
    else if (!confirmPwd && pwd)
      newPasswordItemRef.value?.validate({ trigger: 'password-sync' }).catch(() => {})
    else if (!pwd && confirmPwd)
      confirmPasswordItemRef.value?.validate({ trigger: 'password-sync' }).catch(() => {})
  },
)

function resetPasswordForm() {
  passwordForm.value = {
    oldPassword: '',
    password: '',
    confirmPassword: '',
  }
  oldPasswordServerError.value = ''
  formRef.value?.restoreValidation()
}

function startEditNickName() {
  nickName.value = authStore.userInfo?.name || ''
  nickNameError.value = ''
  isEditNickNameStatus.value = true
  nextTick(() => nickNameInputRef.value?.focus())
}

function cancelEditNickName() {
  nickNameError.value = ''
  isEditNickNameStatus.value = false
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
    nickNameError.value = t('settingUserInfo.nicknameRequired')
    ms.warning(nickNameError.value)
    triggerNickNameShake()
    nextTick(() => nickNameInputRef.value?.focus())
    return
  }
  nickNameError.value = ''
  updateInfo(nextName).then(({ code, msg }) => {
    if (code === 0) {
      updateLocalUserInfo()
      isEditNickNameStatus.value = false
      nickNameError.value = ''
      ms.success(t('common.saveSuccess'))
    }
    else {
      nickNameError.value = msg || t('common.editFail')
      triggerNickNameShake()
      ms.error(`${t('common.editFail')}: ${msg || ''}`)
      nextTick(() => nickNameInputRef.value?.focus())
    }
  }).catch(() => {
    ms.error(t('common.networkError'))
  })
}

function focusFirstPasswordError(errors: Array<Array<{ field?: string; message?: string }>>) {
  const flatErrors = errors.flat()
  const firstErr = flatErrors[0]
  const firstField = firstErr?.field
  const mismatchMsg = t('settingUserInfo.confirmPasswordInconsistentMsg')
  const isMismatchOnly = flatErrors.some(e => e.message === mismatchMsg)
    && !flatErrors.some(e => e.field === 'oldPassword')
    && !flatErrors.some(e => e.field === 'password' && e.message !== mismatchMsg)

  if (firstErr?.message)
    ms.warning(firstErr.message)
  if (isMismatchOnly)
    triggerPasswordMismatchShake()

  nextTick(() => {
    if (isMismatchOnly)
      confirmPasswordInputRef.value?.focus()
    else if (firstField === 'oldPassword')
      oldPasswordInputRef.value?.focus()
    else if (firstField === 'password')
      newPasswordInputRef.value?.focus()
    else if (firstField === 'confirmPassword')
      confirmPasswordInputRef.value?.focus()
  })
}

function submitUpdatePassword() {
  if (updatingPassword.value)
    return
  oldPasswordServerError.value = ''
  formRef.value?.validate((errors) => {
    if (errors) {
      focusFirstPasswordError(errors)
      return
    }

    updatingPassword.value = true
    updatePassword(passwordForm.value.oldPassword, passwordForm.value.password)
      .then((res) => {
        const { code, msg } = res
        if (code === 0) {
          resetPasswordForm()
          ms.success(t('common.success'))
        }
        else if (code === 1007 || /旧密码|舊密碼|old\s*password/i.test(msg || '')) {
          oldPasswordServerError.value = msg || t('apiErrorCode.1007')
          if (!isApiErrorNotified(res))
            ms.error(oldPasswordServerError.value)
          nextTick(() => oldPasswordInputRef.value?.focus())
        }
        else if (!isApiErrorNotified(res)) {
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
    transformOrigin: 'center',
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
            <NButton size="tiny" secondary @click="startEditNickName">
              {{ $t('common.edit') }}
            </NButton>
          </div>
          <div v-else class="flex items-center gap-2 mt-1 max-w-[300px]">
            <NInput
              ref="nickNameInputRef"
              v-model:value="nickName"
              size="small"
              type="text"
              :class="{ 'sp-field-error-shake': nickNameShake }"
              :status="nickNameError ? 'error' : undefined"
              :input-props="{ 'enterkeyhint': 'done', 'aria-invalid': nickNameError ? 'true' : undefined }"
              :placeholder="$t('common.inputPlaceholder')"
              @update:value="nickNameError = ''"
              @keydown.enter="handleSaveInfoEnter"
            />
            <NButton size="small" type="primary" @click="handleSaveInfo">
              {{ $t('common.save') }}
            </NButton>
            <NButton size="small" secondary @click="cancelEditNickName">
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
        <NFormItem
          path="oldPassword"
          :label="$t('settingUserInfo.oldPassword')"
          :validation-status="oldPasswordServerError ? 'error' : undefined"
          :feedback="oldPasswordServerError || undefined"
        >
          <NInput
            ref="oldPasswordInputRef"
            v-model:value="passwordForm.oldPassword"
            type="password"
            show-password-on="click"
            :input-props="{ autocomplete: 'current-password' }"
            :placeholder="$t('settingUserInfo.oldPassword')"
            @update:value="oldPasswordServerError = ''"
            @keydown.enter="handlePasswordEnter"
          />
        </NFormItem>

        <NFormItem ref="newPasswordItemRef" path="password" :label="$t('settingUserInfo.newPassword')">
          <NInput
            ref="newPasswordInputRef"
            v-model:value="passwordForm.password"
            type="password"
            show-password-on="click"
            :class="{ 'sp-field-error-shake': passwordMismatchShake }"
            :input-props="{ autocomplete: 'new-password' }"
            :placeholder="$t('settingUserInfo.newPassword')"
            @blur="syncPasswordPairValidation"
            @keydown.enter="handlePasswordEnter"
          />
        </NFormItem>

        <NFormItem ref="confirmPasswordItemRef" path="confirmPassword" :label="$t('settingUserInfo.confirmPassword')">
          <NInput
            ref="confirmPasswordInputRef"
            v-model:value="passwordForm.confirmPassword"
            type="password"
            show-password-on="click"
            :class="{ 'sp-field-error-shake': passwordMismatchShake }"
            :input-props="{ autocomplete: 'new-password' }"
            :placeholder="$t('settingUserInfo.confirmPassword')"
            @blur="syncPasswordPairValidation"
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
