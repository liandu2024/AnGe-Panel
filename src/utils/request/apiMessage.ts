import type { ConfigProviderProps } from 'naive-ui'
import { createDiscreteApi, darkTheme, lightTheme } from 'naive-ui'
import { computed, ref } from 'vue'
import type { Response } from './index'
import { t } from '@/locales'
import { useAppStore } from '@/store'

const themeRef = ref<'light' | 'dark'>('light')
const configProviderPropsRef = computed<ConfigProviderProps>(() => ({
  theme: themeRef.value === 'light' ? lightTheme : darkTheme,
}))
const { message: discreteMessage } = createDiscreteApi(['message'], { configProviderProps: configProviderPropsRef })

type MessageApi = typeof discreteMessage

const API_ERROR_NOTIFIED = Symbol('apiErrorNotified')

type NotifiedResponse<T = any> = Response<T> & {
  [API_ERROR_NOTIFIED]?: boolean
}

function getMessageApi(): MessageApi {
  if (typeof window !== 'undefined' && window.$message)
    return window.$message
  return discreteMessage
}

export const message = {
  info: (...args: Parameters<MessageApi['info']>) => getMessageApi().info(...args),
  success: (...args: Parameters<MessageApi['success']>) => getMessageApi().success(...args),
  warning: (...args: Parameters<MessageApi['warning']>) => getMessageApi().warning(...args),
  error: (...args: Parameters<MessageApi['error']>) => getMessageApi().error(...args),
  loading: (...args: Parameters<MessageApi['loading']>) => getMessageApi().loading(...args),
}

export function syncDiscreteTheme() {
  const appStore = useAppStore()
  if (appStore.theme === 'auto') {
    const isDark = typeof window !== 'undefined' && window.matchMedia?.('(prefers-color-scheme: dark)').matches
    themeRef.value = isDark ? 'dark' : 'light'
  }
  else {
    themeRef.value = appStore.theme === 'dark' ? 'dark' : 'light'
  }
}

export function getLocalizedErrorCodeText(code?: number): string {
  if (typeof code !== 'number')
    return ''
  const key = `apiErrorCode.${code}`
  const translated = t(key)
  return translated === key ? '' : translated
}

function localizeKnownBackendMsg(rawMsg?: string): string {
  const msg = (rawMsg || '').trim()
  if (!msg)
    return ''

  if (msg === '该账号已存在')
    return t('apiErrorMsg.accountExists')
  if (msg === 'At least one administrator must be retained')
    return t('apiErrorMsg.keepOneAdmin')
  if (msg === '登录失败次数过多，请 15 分钟后再试')
    return t('apiErrorMsg.loginTooManyAttempts')
  if (msg === '密码校验失败次数过多，请 15 分钟后再试')
    return t('apiErrorMsg.passwordTooManyAttempts')
  if (/The account must be no less than 4 characters long/i.test(msg))
    return t('adminSettingUsers.formRules.usernameRequired')
  if (/(?:The new password|Password) length must be between 4 and 64 characters/i.test(msg))
    return t('adminSettingUsers.formRules.passwordLimit')
  if (/URL scheme must be http or https/i.test(msg))
    return t('iconItem.invalidNavUrl')
  if (/Invalid icon src URL/i.test(msg))
    return t('iconItem.invalidImageUrl')

  const dupMatch = msg.match(/^已有重复链接：\[(.+)\]，请修改[！!]?$/)
  if (dupMatch)
    return t('apiErrorMsg.duplicateUrl', { url: dupMatch[1] })

  return msg
}

export function normalizeApiResponseMessage<T = any>(res?: Response<T> | null): string {
  if (!res)
    return ''
  const codeText = getLocalizedErrorCodeText(res.code)
  if (codeText) {
    res.msg = codeText
    return codeText
  }
  const localized = localizeKnownBackendMsg(res.msg)
  if (localized)
    res.msg = localized
  return res.msg || ''
}

export function markApiErrorNotified(res?: Response | null) {
  if (res && typeof res === 'object')
    (res as NotifiedResponse)[API_ERROR_NOTIFIED] = true
}

export function isApiErrorNotified(res?: Response | null): boolean {
  return Boolean(res && typeof res === 'object' && (res as NotifiedResponse)[API_ERROR_NOTIFIED])
}

export function apiRespErrMsg(res: Response): boolean {
  syncDiscreteTheme()

  const localizedByCode = getLocalizedErrorCodeText(res.code)
  if (!localizedByCode)
    return false

  res.msg = localizedByCode
  message.error(localizedByCode)
  markApiErrorNotified(res)
  return true
}
