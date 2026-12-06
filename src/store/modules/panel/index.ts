import { defineStore } from 'pinia'
import { DEFAULT_BG_MASK_DARK, DEFAULT_BG_MASK_LIGHT, clampWallpaperMask, defaultState, defaultStatePanelConfig, getLocalState, normalizePanelConfig, removeLocalState, resolveBackgroundImageSrc, setLocalState } from './helper'
import type { PanelStateNetworkModeEnum } from '@/enums'
import { get as getUserConfig, set as setUserConfig } from '@/api/panel/userConfig'
import type { LoginAppearance } from '@/api'
import { DEFAULT_CONTROL_BG_OPACITY, clampControlBgOpacity } from '@/utils/surfaceAppearance'
import { message, syncDiscreteTheme } from '@/utils/request/apiMessage'
import { t } from '@/locales'

let pendingSaveTimer: ReturnType<typeof setTimeout> | null = null
let saveQueue: Promise<void> = Promise.resolve()

export interface PanelCloudSaveResult {
  ok: boolean
  msg?: string
}

export const usePanelState = defineStore('panel', {
  state: (): Panel.State => getLocalState() || defaultState(),

  actions: {
    setLeftSiderCollapsed(collapsed: boolean) {
      this.leftSiderCollapsed = collapsed
    },

    setRightSiderCollapsed(collapsed: boolean) {
      this.rightSiderCollapsed = collapsed
    },

    setNetworkMode(mode: PanelStateNetworkModeEnum) {
      this.networkMode = mode
      this.recordState()
    },

    bumpGroupsVersion() {
      this.groupsVersion = (this.groupsVersion || 0) + 1
    },

    // 串行化提交面板配置到云端，避免跨子应用并发写入发生乱序覆盖
    savePanelConfigToCloud(options?: { notifyOnError?: boolean }): Promise<PanelCloudSaveResult> {
      if (pendingSaveTimer !== null) {
        clearTimeout(pendingSaveTimer)
        pendingSaveTimer = null
      }
      this.recordState()
      const snapshot: Panel.panelConfig = { ...this.panelConfig }

      let outcome: PanelCloudSaveResult = { ok: false }
      const job = saveQueue.then(async () => {
        try {
          const res = await setUserConfig({ panel: snapshot })
          if (res.code === 0) {
            outcome = { ok: true }
          }
          else {
            outcome = { ok: false, msg: res.msg }
            if (options?.notifyOnError) {
              syncDiscreteTheme()
              message.error(t('apps.baseSettings.configFailed', { message: res.msg || '' }))
            }
          }
        }
        catch (err) {
          console.warn('[panelStore] savePanelConfigToCloud failed:', err)
          outcome = { ok: false, msg: t('common.networkError') }
          if (options?.notifyOnError) {
            syncDiscreteTheme()
            message.error(t('common.networkError'))
          }
        }
      })
      saveQueue = job.catch(() => {})
      return job.then(() => outcome)
    },

    // 防抖保存面板配置到云端（挂载在 store 级而非单个组件内，卸载不丢配置）
    schedulePanelConfigSave(delayMs = 650) {
      this.recordState()
      if (pendingSaveTimer !== null)
        clearTimeout(pendingSaveTimer)
      pendingSaveTimer = setTimeout(() => {
        pendingSaveTimer = null
        this.savePanelConfigToCloud({ notifyOnError: true })
      }, delayMs)
    },

    // 若存在尚未落盘的防抖保存任务，立即冲刷提交到云端（失败时通过全局消息提示，绝不静默吞错）
    flushPendingPanelConfigSave() {
      if (pendingSaveTimer !== null) {
        clearTimeout(pendingSaveTimer)
        pendingSaveTimer = null
        this.savePanelConfigToCloud({ notifyOnError: true })
      }
    },

    // 获取云端面板配置（原地 Object.assign 保持响应式引用不丢失；返回 Promise 供备份导入后等待即时生效）
    updatePanelConfigByCloud(): Promise<boolean> {
      if (pendingSaveTimer !== null) {
        clearTimeout(pendingSaveTimer)
        pendingSaveTimer = null
      }
      return getUserConfig<Panel.userConfig>().then((res) => {
        if (res.code === 0 && res.data?.panel) {
          const normalized = normalizePanelConfig(res.data.panel)
          Object.assign(this.panelConfig, normalized)
          this.recordState()
          return true
        }
        else if (res.code !== 0) {
          console.warn('[panelStore] updatePanelConfigByCloud returned non-zero code:', res.code, res.msg)
        }
        return false
      }).catch((err) => {
        console.warn('[panelStore] updatePanelConfigByCloud failed, using cached config:', err)
        return false
      })
    },

    // 登录页未登录态同步公开的视觉外观参数（背景图与全局圆角等），不覆盖已保存的个人私密布局
    applyLoginAppearance(appearance?: Partial<LoginAppearance> | null) {
      if (!appearance)
        return
      if (typeof appearance.cleanCanvasMode === 'boolean')
        this.panelConfig.cleanCanvasMode = appearance.cleanCanvasMode
      if (typeof appearance.backgroundImageSrc === 'string')
        this.panelConfig.backgroundImageSrc = resolveBackgroundImageSrc(appearance.backgroundImageSrc)
      if (typeof appearance.backgroundBlur === 'number' && Number.isFinite(appearance.backgroundBlur))
        this.panelConfig.backgroundBlur = Math.max(0, Math.min(40, appearance.backgroundBlur))
      if (typeof appearance.backgroundMaskNumber === 'number' && Number.isFinite(appearance.backgroundMaskNumber))
        this.panelConfig.backgroundMaskNumber = clampWallpaperMask(appearance.backgroundMaskNumber, DEFAULT_BG_MASK_LIGHT)
      if (typeof appearance.backgroundMaskLight === 'number' && Number.isFinite(appearance.backgroundMaskLight))
        this.panelConfig.backgroundMaskLight = clampWallpaperMask(appearance.backgroundMaskLight, DEFAULT_BG_MASK_LIGHT)
      if (typeof appearance.backgroundMaskDark === 'number' && Number.isFinite(appearance.backgroundMaskDark))
        this.panelConfig.backgroundMaskDark = clampWallpaperMask(appearance.backgroundMaskDark, DEFAULT_BG_MASK_DARK)
      if (typeof appearance.globalRadiusEnabled === 'boolean')
        this.panelConfig.globalRadiusEnabled = appearance.globalRadiusEnabled
      if (typeof appearance.globalRadiusPx === 'number' && Number.isFinite(appearance.globalRadiusPx))
        this.panelConfig.globalRadiusPx = Math.max(0, Math.min(30, Math.round(appearance.globalRadiusPx)))
      if (typeof appearance.controlBgOpacity === 'number' && Number.isFinite(appearance.controlBgOpacity))
        this.panelConfig.controlBgOpacity = clampControlBgOpacity(appearance.controlBgOpacity, DEFAULT_CONTROL_BG_OPACITY)
    },

    resetPanelConfig() {
      Object.assign(this.panelConfig, defaultStatePanelConfig())
      this.recordState()
    },

    recordState() {
      setLocalState(this.$state)
    },

    removeState() {
      removeLocalState()
    },
  },
})
