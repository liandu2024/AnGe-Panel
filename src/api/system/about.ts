import { post } from '@/utils/request'

export interface AboutInfo {
  versionName: string
  versionCode: number
  runtimeEnv?: 'docker' | 'openwrt' | 'linux' | string
  osRelease?: string
  goArch?: string
  archLabel?: string
  canSelfUpdate?: boolean
}

export interface UpdateCheckResult {
  currentVersion: string
  latestVersion: string
  hasUpdate: boolean
  canSelfUpdate: boolean
  runtimeEnv: string
  releaseNotes: string
  releaseUrl: string
  publishedAt: string
  assetName: string
  assetSize: number
}

export interface UpdateApplyResult {
  currentVersion: string
  targetVersion: string
  restarting: boolean
}

export interface ExtensionReleaseInfo {
  tagName: string
  version: string
  assetName: string
  assetSize: number
  downloadUrl: string
  releaseUrl: string
  publishedAt: string
  source: 'github_api' | 'fallback' | string
}

export function get<T = AboutInfo>() {
  return post<T>({
    url: '/about',
  })
}

export function checkUpdate<T = UpdateCheckResult>() {
  return post<T>({
    url: '/system/update/check',
  })
}

export function applyUpdate<T = UpdateApplyResult>() {
  return post<T>({
    url: '/system/update/apply',
  })
}

export function getLatestExtensionRelease<T = ExtensionReleaseInfo>() {
  return post<T>({
    url: '/system/extension/latest',
  })
}
