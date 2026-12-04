import type { App } from 'vue'
import { createI18n } from 'vue-i18n'
import enUS from './en-US.json'
import zhCN from './zh-CN.json'
import zhTW from './zh-TW.json'

const defaultLocale = 'en-US'

const i18n = createI18n({
  locale: defaultLocale,
  fallbackLocale: defaultLocale,
  allowComposition: true,
  messages: {
    'en-US': enUS,
    'zh-CN': zhCN,
    'zh-TW': zhTW,
  },
})

export const t = i18n.global.t

// 避免循环依赖appstore(authstore)language此处暂时先使用any
// 后面有时间调整
export function setLocale(locale: any) {
  i18n.global.locale = locale
  if (typeof document !== 'undefined' && typeof locale === 'string')
    document.documentElement.lang = locale
}

export function setupI18n(app: App) {
  app.use(i18n)
}

export default i18n
