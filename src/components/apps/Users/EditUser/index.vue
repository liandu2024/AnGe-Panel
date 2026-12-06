<script setup lang="ts">
import { computed, nextTick, reactive, ref, watch } from 'vue'
import type { FormInst, FormRules, InputInst } from 'naive-ui'
import { NButton, NForm, NFormItem, NInput, NSelect, useMessage } from 'naive-ui'
import { edit as userManageEdit } from '@/api/panel/users'
import { RoundCardModal } from '@/components/common'
import { isImeComposing } from '@/utils/cmn'
import { isApiErrorNotified } from '@/utils/request/apiMessage'
import { t } from '@/locales'

interface Props {
  visible: boolean
  userId?: number
  userInfo?: User.Info
}

interface Emit {
  (e: 'update:visible', visible: boolean): void
  (e: 'done', id: number): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emit>()
const message = useMessage()

function createInitialForm(): User.Info {
  return {
    name: '',
    username: '',
    password: '',
    role: 2,
    status: 1,
  }
}

const model = ref<User.Info>(createInitialForm())
const formRef = ref<FormInst | null>(null)
const usernameInputRef = ref<InputInst | null>(null)
const passwordInputRef = ref<InputInst | null>(null)
const serverErrors = reactive({
  username: '',
  password: '',
})
const saving = ref(false)

const roleOptions = computed(() => [
  { label: t('common.role.regularUser'), value: 2 },
  { label: t('common.role.admin'), value: 1 },
])

const rules = computed<FormRules>(() => ({
  username: [
    {
      required: true,
      trigger: 'blur',
      validator: (_rule, value: string) => {
        if ((value || '').trim().length < 4)
          return new Error(t('adminSettingUsers.formRules.usernameRequired'))
        return true
      },
    },
  ],
  role: {
    required: true,
    trigger: 'change',
    type: 'number',
    message: t('adminSettingUsers.formRules.roleRequired'),
  },
  password: props.userInfo?.id
    ? {
        trigger: 'blur',
        validator: (_rule, value: string) => {
          if (!value)
            return true
          if (value.length < 4 || value.length > 64)
            return new Error(t('adminSettingUsers.formRules.passwordLimit'))
          return true
        },
      }
    : [
        { required: true, trigger: 'blur', message: t('adminSettingUsers.passwordPlaceholder') },
        { min: 4, max: 64, trigger: 'blur', message: t('adminSettingUsers.formRules.passwordLimit') },
      ],
}))

const show = computed({
  get: () => props.visible,
  set: (visible: boolean) => {
    emit('update:visible', visible)
  },
})

watch(show, (isOpen) => {
  if (!isOpen)
    return
  serverErrors.username = ''
  serverErrors.password = ''
  if (props.userInfo?.id)
    model.value = { ...props.userInfo, password: '' }
  else
    model.value = createInitialForm()
  nextTick(() => {
    formRef.value?.restoreValidation()
  })
})

function focusFirstError(errors: Array<Array<{ field?: string; message?: string }>>) {
  const firstErr = errors[0]?.[0]
  const firstField = firstErr?.field
  if (firstErr?.message)
    message.warning(firstErr.message)
  nextTick(() => {
    if (firstField === 'username')
      usernameInputRef.value?.focus()
    else if (firstField === 'password')
      passwordInputRef.value?.focus()
  })
}

async function saveUser() {
  saving.value = true
  serverErrors.username = ''
  serverErrors.password = ''
  try {
    const res = await userManageEdit<User.Info>({
      ...model.value,
      username: (model.value.username || '').trim(),
      name: (model.value.name || '').trim(),
    })
    if (res.code === 0) {
      emit('done', (res.data?.id ?? model.value.id ?? 0) as number)
    }
    else {
      const errText = res.msg || t('common.failed')
      if (!isApiErrorNotified(res))
        message.warning(errText)
      if (/密码|密碼|password/i.test(errText)) {
        serverErrors.password = errText
        nextTick(() => passwordInputRef.value?.focus())
      }
      else if (/账号|帳號|用户名|使用者|exist|duplicate|username|account/i.test(errText)) {
        serverErrors.username = errText
        nextTick(() => usernameInputRef.value?.focus())
      }
    }
  }
  finally {
    saving.value = false
  }
}

function submitForm() {
  if (saving.value)
    return
  serverErrors.username = ''
  serverErrors.password = ''
  formRef.value?.validate((errors) => {
    if (!errors)
      saveUser()
    else
      focusFirstError(errors)
  })
}

function handleValidateButtonClick(e: MouseEvent) {
  e.preventDefault()
  submitForm()
}

function handleFormEnter(e: KeyboardEvent) {
  if (isImeComposing(e))
    return
  e.preventDefault()
  submitForm()
}
</script>

<template>
  <RoundCardModal
    v-model:show="show"
    size="small"
    preset="card"
    style="width: 420px; max-width: 92vw;"
    :title="`${userInfo?.id ? $t('common.edit') : $t('common.add')}`"
  >
    <NForm ref="formRef" :model="model" :rules="rules" @keydown.enter="handleFormEnter">
      <NFormItem
        path="username"
        :label="$t('common.username')"
        :validation-status="serverErrors.username ? 'error' : undefined"
        :feedback="serverErrors.username || undefined"
      >
        <NInput
          ref="usernameInputRef"
          v-model:value="model.username"
          type="text"
          :input-props="{ autocomplete: 'off', autocorrect: 'off', autocapitalize: 'none', spellcheck: false, enterkeyhint: 'next' }"
          :placeholder="$t('common.inputPlaceholder')"
          @update:value="serverErrors.username = ''"
        />
      </NFormItem>

      <NFormItem path="name" :label="$t('common.nikeName')">
        <NInput
          v-model:value="model.name"
          type="text"
          :input-props="{ autocomplete: 'off', enterkeyhint: 'next' }"
          :placeholder="$t('common.inputPlaceholder')"
        />
      </NFormItem>

      <NFormItem path="role" :label="$t('adminSettingUsers.role')">
        <NSelect v-model:value="model.role" :options="roleOptions" />
      </NFormItem>

      <NFormItem
        path="password"
        :label="$t('common.password')"
        :validation-status="serverErrors.password ? 'error' : undefined"
        :feedback="serverErrors.password || undefined"
      >
        <NInput
          ref="passwordInputRef"
          v-model:value="model.password"
          type="password"
          show-password-on="click"
          :input-props="{ autocomplete: 'new-password', enterkeyhint: 'done' }"
          :placeholder="userInfo?.id ? $t('adminSettingUsers.EditpasswordPlaceholder') : $t('adminSettingUsers.passwordPlaceholder')"
          @update:value="serverErrors.password = ''"
        />
      </NFormItem>
    </NForm>

    <template #footer>
      <div class="flex justify-end gap-2">
        <NButton size="small" secondary @click="show = false">
          {{ $t('common.cancel') }}
        </NButton>
        <NButton type="primary" size="small" :loading="saving" @click="handleValidateButtonClick">
          {{ $t('common.save') }}
        </NButton>
      </div>
    </template>
  </RoundCardModal>
</template>
