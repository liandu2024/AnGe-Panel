import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { enUS, zhCN, zhTW } from 'naive-ui'
import { useAppStore } from '@/store'
import { resolveEffectiveLanguage } from '@/store/modules/app/helper'
import { setLocale } from '@/locales'

export function useLanguage() {
  const appStore = useAppStore()
  const systemLangTick = ref(0)

  function handleLanguageChange() {
    systemLangTick.value += 1
  }

  onMounted(() => {
    window.addEventListener('languagechange', handleLanguageChange)
  })

  onBeforeUnmount(() => {
    window.removeEventListener('languagechange', handleLanguageChange)
  })

  const effectiveLanguage = computed(() => {
    // 订阅浏览器系统语言变化，确保 auto 模式可实时响应
    void systemLangTick.value
    return resolveEffectiveLanguage(appStore.language)
  })

  const language = computed(() => {
    switch (effectiveLanguage.value) {
      case 'zh-CN':
        setLocale('zh-CN')
        return zhCN
      case 'zh-TW':
        setLocale('zh-TW')
        return zhTW
      case 'en-US':
      default:
        setLocale('en-US')
        return enUS
    }
  })

  return { language, effectiveLanguage }
}
