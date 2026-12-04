import { defineStore } from 'pinia'
import { DEFAULT_BG_MASK_DARK, DEFAULT_BG_MASK_LIGHT, clampWallpaperMask, defaultState, defaultStatePanelConfig, getLocalState, normalizePanelConfig, removeLocalState, resolveBackgroundImageSrc, setLocalState } from './helper'
import type { PanelStateNetworkModeEnum } from '@/enums'
import { get as getUserConfig } from '@/api/panel/userConfig'
import type { LoginAppearance } from '@/api'
import { DEFAULT_CONTROL_BG_OPACITY, clampControlBgOpacity } from '@/utils/surfaceAppearance'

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

    // 获取云端面板配置（原地 Object.assign 保持响应式引用不丢失）
    updatePanelConfigByCloud() {
      getUserConfig<Panel.userConfig>().then((res) => {
        if (res.code === 0 && res.data?.panel) {
          const normalized = normalizePanelConfig(res.data.panel)
          Object.assign(this.panelConfig, normalized)
          this.recordState()
        }
      }).catch(() => {
        // 保持本地缓存配置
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
        this.panelConfig.globalRadiusPx = Math.max(0, Math.min(24, Math.round(appearance.globalRadiusPx)))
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
