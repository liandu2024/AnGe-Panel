import { post } from '@/utils/request'

export interface AboutInfo {
  versionName: string
  versionCode: number
  runtimeEnv?: 'docker' | 'openwrt' | 'linux' | string
  osRelease?: string
  goArch?: string
  archLabel?: string
}

export function get<T = AboutInfo>() {
  return post<T>({
    url: '/about',
  })
}
