import { ss } from '@/utils/storage'

const LOCAL_NAME = 'appSetting'

export type Theme = 'light' | 'dark' | 'auto'

export type EffectiveLanguage = 'zh-CN' | 'zh-TW' | 'en-US'
export type Language = 'auto' | EffectiveLanguage

export interface AppState {
  siderCollapsed: boolean
  theme: Theme
  language: Language
}

export function resolveSystemLanguage(preferredLang?: string): EffectiveLanguage {
  const raw = (
    preferredLang
    ?? (typeof navigator !== 'undefined' ? (navigator.languages?.[0] || navigator.language || '') : '')
  ).trim().toLowerCase()

  if (!raw)
    return 'en-US'

  // 繁体中文（台湾/香港/澳门/Hant）
  if (raw === 'zh-tw' || raw === 'zh-hk' || raw === 'zh-mo' || raw.startsWith('zh-hant') || raw.includes('-hant'))
    return 'zh-TW'

  // 简体中文（大陆/新加坡/Hans/纯 zh）
  if (raw === 'zh' || raw === 'zh-cn' || raw === 'zh-sg' || raw.startsWith('zh-hans') || raw.startsWith('zh-'))
    return 'zh-CN'

  // 英文及三语之外的一切语言，统一兜底 English
  return 'en-US'
}

export function resolveEffectiveLanguage(language?: Language | string | null): EffectiveLanguage {
  if (language === 'zh-CN' || language === 'zh-TW' || language === 'en-US')
    return language
  return resolveSystemLanguage()
}

export function defaultSetting(): AppState {
  return { siderCollapsed: false, theme: 'auto', language: 'auto' }
}

export function getLocalSetting(): AppState {
  const localSetting: Partial<AppState> | undefined = ss.get(LOCAL_NAME)
  const merged = { ...defaultSetting(), ...localSetting }
  if (merged.theme !== 'light' && merged.theme !== 'dark' && merged.theme !== 'auto')
    merged.theme = 'auto'
  if (merged.language !== 'auto' && merged.language !== 'zh-CN' && merged.language !== 'zh-TW' && merged.language !== 'en-US')
    merged.language = 'auto'
  return merged
}

export function setLocalSetting(setting: AppState): void {
  ss.set(LOCAL_NAME, setting)
}

export function removeLocalState() {
  ss.remove(LOCAL_NAME)
}
