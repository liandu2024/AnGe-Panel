import { get, post } from '@/utils/request'

// 登录相关

export interface LoginAppearance {
  cleanCanvasMode: boolean
  backgroundImageSrc: string
  backgroundBlur: number
  backgroundMaskNumber: number
  backgroundMaskLight: number
  backgroundMaskDark: number
  globalRadiusEnabled: boolean
  globalRadiusPx: number
  controlBgOpacity: number
}

export interface LoginConfigResponse {
  loginCaptcha?: boolean
  register?: boolean
  publicVisitEnabled?: boolean
  loginAppearance?: LoginAppearance
}

export function getLoginConfig<T = LoginConfigResponse>() {
  return get<T>({
    url: '/openness/loginConfig',
  })
}

export function login<T>(data: Login.LoginReqest) {
  return post<T>({
    url: '/login',
    data,
  })
}

export function logout<T>() {
  return post<T>({
    url: '/logout',
  })
}

export function UserUpdateInfo<T>(headImage: string, name: string) {
  return post<T>({
    url: '/user/updateInfo',
    data: { headImage, name },
  })
}

export function AdminSystemSettingGetEmail<T>() {
  return post<T>({
    url: '/admin/systemSetting/getEmail',
  })
}

export function AdminSystemSettingGetWebsiteSetting<T>() {
  return post<T>({
    url: '/admin/systemSetting/getApplicationSetting',
  })
}

export function adminSystemSettingRoleManageGetSystemList<T>(data: Common.ListRequest) {
  return post<T>({
    url: '/admin/roleManage/getSystemList',
    data,
  })
}

export function adminSystemSettingRoleManageGetInfo<T>(aiRoleId: number) {
  return post<T>({
    url: '/admin/roleManage/getInfo',
    data: { aiRoleId },
  })
}

export function adminSystemSettingRoleManageDeletes<T>(aiRoleIds: number[]) {
  return post<T>({
    url: '/admin/roleManage/deletes',
    data: { aiRoleIds },
  })
}
