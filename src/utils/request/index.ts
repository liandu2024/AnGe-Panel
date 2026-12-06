import type { AxiosError, AxiosProgressEvent, AxiosResponse, GenericAbortSignal } from 'axios'
import axios from 'axios'
import request from './axios'
import { apiRespErrMsg, markApiErrorNotified, message, normalizeApiResponseMessage, syncDiscreteTheme } from './apiMessage'
import { t } from '@/locales'
import { useAppStore, useAuthStore, useUserStore } from '@/store'
import { resolveEffectiveLanguage } from '@/store/modules/app/helper'
import { router } from '@/router'

let loginMessageShow = false
export interface HttpOption {
  url: string
  data?: any
  method?: string
  headers?: any
  onDownloadProgress?: (progressEvent: AxiosProgressEvent) => void
  signal?: GenericAbortSignal
  beforeRequest?: () => void
  afterRequest?: () => void
}

export interface Response<T = any> {
  data: T
  msg: string
  code: number
}

function isCanceledRequest(error: unknown): boolean {
  if (axios.isCancel(error))
    return true
  const err = error as Partial<AxiosError> & { name?: string; code?: string }
  return err?.code === 'ERR_CANCELED' || err?.name === 'CanceledError' || err?.name === 'AbortError'
}

function http<T = any>(
  { url, data, method, headers, onDownloadProgress, signal, beforeRequest, afterRequest }: HttpOption,
) {
  const authStore = useAuthStore()
  const appStore = useAppStore()
  const userStore = useUserStore()
  const redirectToLogin = () => {
    authStore.removeToken()
    userStore.resetUserInfo()
    if (router.currentRoute.value.path !== '/login')
      router.push({ path: '/login' })
  }
  const successHandler = (res: AxiosResponse<Response<T>>) => {
    afterRequest?.()
    if (res.data.code === 0)
      return res.data

    // 统一将已知错误码及固定后端错误消息转为当前界面语种，避免弹出英文原文或跨语种提示
    normalizeApiResponseMessage(res.data)

    if (res.data.code === 1001) {
      if (loginMessageShow === false) {
        loginMessageShow = true
        syncDiscreteTheme()
        message.warning(t('api.loginExpires'), {
          onLeave() {
            loginMessageShow = false
          },
        })
      }

      markApiErrorNotified(res.data)
      redirectToLogin()
      return res.data
    }

    if (res.data.code === 1000) {
      markApiErrorNotified(res.data)
      redirectToLogin()
      return res.data
    }

    if (res.data.code === 1005) {
      syncDiscreteTheme()
      message.warning(res.data.msg || t('apiErrorCode.1005'))
      markApiErrorNotified(res.data)
      return res.data
    }

    if (res.data.code === -1)
      return res.data

    if (!apiRespErrMsg(res.data))
      return Promise.reject(res.data)
    else
      return res.data
  }

  const failHandler = (error: unknown) => {
    afterRequest?.()
    if (isCanceledRequest(error))
      return Promise.reject(error)

    syncDiscreteTheme()
    message.error(t('common.networkError'), {
      duration: 4000,
      closable: true,
    })
    const errObj = error as { msg?: string; message?: string }
    throw new Error(errObj?.msg || errObj?.message || 'Error')
  }

  beforeRequest?.()

  method = (method || 'GET').toUpperCase()

  const rawData = typeof data === 'function' ? data() : data
  const params = Array.isArray(rawData) ? rawData : Object.assign({}, rawData ?? {})

  const mergedHeaders: Record<string, any> = {
    ...(headers || {}),
    token: authStore.token,
    lang: resolveEffectiveLanguage(appStore.language),
  }

  return method === 'GET'
    ? request.get(url, { params, headers: mergedHeaders, signal, onDownloadProgress }).then(successHandler, failHandler)
    : request.post(url, params, { headers: mergedHeaders, signal, onDownloadProgress }).then(successHandler, failHandler)
}

export function get<T = any>(
  { url, data, method = 'GET', headers, onDownloadProgress, signal, beforeRequest, afterRequest }: HttpOption,
): Promise<Response<T>> {
  return http<T>({
    url,
    method,
    data,
    headers,
    onDownloadProgress,
    signal,
    beforeRequest,
    afterRequest,
  })
}

export function post<T = any>(
  { url, data, method = 'POST', headers, onDownloadProgress, signal, beforeRequest, afterRequest }: HttpOption,
): Promise<Response<T>> {
  return http<T>({
    url,
    method,
    data,
    headers,
    onDownloadProgress,
    signal,
    beforeRequest,
    afterRequest,
  })
}

export default post
