import { defineStore } from 'pinia'
import { getStorage, removeToken as hRemoveToken, setStorage } from './helper'
import { VisitMode } from '@/enums/auth'

export interface AuthState {
  token: string | null
  userInfo: User.Info | null
  visitMode: VisitMode
}

function createDefaultState(): AuthState {
  return {
    token: null,
    userInfo: null,
    visitMode: VisitMode.VISIT_MODE_PUBLIC,
  }
}

export const useAuthStore = defineStore('auth-store', {
  state: (): AuthState => {
    const stored = getStorage()
    if (stored) {
      return {
        ...createDefaultState(),
        ...stored,
        visitMode: stored.token ? (stored.visitMode ?? VisitMode.VISIT_MODE_LOGIN) : VisitMode.VISIT_MODE_PUBLIC,
      }
    }
    return createDefaultState()
  },

  actions: {
    setToken(token: string) {
      this.token = token
      this.visitMode = token ? VisitMode.VISIT_MODE_LOGIN : VisitMode.VISIT_MODE_PUBLIC
      this.saveStorage()
    },

    setUserInfo(userInfo: User.Info) {
      this.userInfo = userInfo
      this.saveStorage()
    },

    setVisitMode(visitMode: VisitMode) {
      this.visitMode = visitMode
      this.saveStorage()
    },

    saveStorage() {
      setStorage(this.$state)
    },

    removeToken() {
      Object.assign(this.$state, createDefaultState())
      hRemoveToken()
    },
  },
})
