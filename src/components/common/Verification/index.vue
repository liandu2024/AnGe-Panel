<script setup lang='ts'>
import { computed, nextTick, ref, watch } from 'vue'
import type { InputInst } from 'naive-ui'
import { NButton, NInput, NModal, useMessage } from 'naive-ui'
import Captcha from '../Captcha/index.vue'
import { isImeComposing } from '@/utils/cmn'
import { t } from '@/locales'

const props = defineProps<{
  visible: boolean
  verificationId: string
  loading?: boolean
  title?: string
}>()
const emit = defineEmits<{
  (e: 'update:visible', visible: boolean): void
  (e: 'update:loading', loading: boolean): void
  (e: 'done', id: number): void// 创建完成
  (e: 'onSubmit', verificationId: string, vCode: string, obj: { refresh: () => void }): void // 提交
}>()
const ms = useMessage()
const vCode = ref<string>('')
const vCodeError = ref('')
const vCodeShake = ref(false)
const vCodeInputRef = ref<InputInst | null>(null)
const captchaRef = ref()

function triggerVCodeShake() {
  vCodeShake.value = false
  requestAnimationFrame(() => {
    vCodeShake.value = true
    window.setTimeout(() => {
      vCodeShake.value = false
    }, 280)
  })
}

// 更新值父组件传来的值
const show = computed({
  get: () => props.visible,
  set: (visible: boolean) => {
    emit('update:visible', visible)
  },
})

watch(show, (newValue) => {
  if (newValue === true) {
    captchaRef.value?.refresh()
    vCode.value = ''
    vCodeError.value = ''
    emit('update:loading', false)
    nextTick(() => vCodeInputRef.value?.focus())
  }
})

function handleSubmitEnter(e: KeyboardEvent) {
  if (isImeComposing(e))
    return
  handleSubmit()
}

// 提交
function handleSubmit() {
  const code = vCode.value.trim()
  if (!code) {
    vCodeError.value = t('form.captchaRequired')
    ms.warning(vCodeError.value)
    triggerVCodeShake()
    nextTick(() => vCodeInputRef.value?.focus())
    return
  }
  vCodeError.value = ''

  if (!props.loading) {
    emit('onSubmit', props.verificationId, code, {
      refresh() {
        captchaRef.value?.refresh()
        vCode.value = ''
        vCodeError.value = ''
        nextTick(() => vCodeInputRef.value?.focus())
      },
    })
  }
}
</script>

<template>
  <div>
    <NModal v-model:show="show" preset="card" transform-origin="center" style="width: 400px" :title="title ?? $t('form.captchaTitle')" :mask-closable="false">
      <Captcha ref="captchaRef" class="rounded border" :src="`/api/captcha/getImageByCaptchaId/${verificationId}/200/60?0`" />
      <div class="flex">
        <div class="flex w-[80%]">
          <NInput
            ref="vCodeInputRef"
            v-model:value="vCode"
            :class="{ 'sp-field-error-shake': vCodeShake }"
            :status="vCodeError ? 'error' : undefined"
            :input-props="{
              'autocomplete': 'one-time-code',
              'autocorrect': 'off',
              'autocapitalize': 'none',
              'spellcheck': false,
              'enterkeyhint': 'done',
              'aria-invalid': vCodeError ? 'true' : undefined,
            }"
            :placeholder="$t('form.captchaPlaceholder')"
            @update:value="vCodeError = ''"
            @keydown.enter="handleSubmitEnter"
          />
        </div>
        <div class="flex ml-[auto]">
          <NButton type="info" :loading="loading" :disabled="loading" @click="handleSubmit">
            {{ $t('common.continue') }}
          </NButton>
        </div>
      </div>
    </NModal>
  </div>
</template>
