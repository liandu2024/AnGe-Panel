<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useAppStore } from '@/store'
import { resolveEffectiveLanguage } from '@/store/modules/app/helper'
import { t } from '@/locales'

const props = defineProps<{
  hideSecond?: boolean
}>()

const appStore = useAppStore()

interface CurrentDate {
  time: string
  date: string
  week: string
}

const currentDate = ref<CurrentDate>({
  time: '--:--',
  date: '',
  week: '',
})

function updateCurrentDate() {
  const now = new Date()
  const hours = String(now.getHours()).padStart(2, '0')
  const minutes = String(now.getMinutes()).padStart(2, '0')

  if (!props.hideSecond) {
    const seconds = String(now.getSeconds()).padStart(2, '0')
    currentDate.value.time = `${hours}:${minutes}:${seconds}`
  }
  else {
    currentDate.value.time = `${hours}:${minutes}`
  }

  const day = now.getDate()
  const month = now.getMonth() + 1
  const daysOfWeek = [
    t('deskModule.clock.sun'),
    t('deskModule.clock.mon'),
    t('deskModule.clock.tue'),
    t('deskModule.clock.wed'),
    t('deskModule.clock.thu'),
    t('deskModule.clock.fri'),
    t('deskModule.clock.sat'),
  ]
  currentDate.value.week = daysOfWeek[now.getDay()]
  if (resolveEffectiveLanguage(appStore.language) === 'en-US')
    currentDate.value.date = now.toLocaleDateString('en-US', { month: 'short', day: 'numeric' })
  else
    currentDate.value.date = `${month}月${day}日`
}

let intervalId: ReturnType<typeof setInterval> | null = null

watch([() => props.hideSecond, () => appStore.language], () => {
  updateCurrentDate()
})

onMounted(() => {
  updateCurrentDate()
  intervalId = setInterval(updateCurrentDate, 1000)
})

onBeforeUnmount(() => {
  if (intervalId !== null) {
    clearInterval(intervalId)
    intervalId = null
  }
})
</script>

<template>
  <div class="sp-clock">
    <span class="sp-clock-time font-mono-tabular">
      {{ currentDate.time }}
    </span>
    <span class="sp-clock-meta">
      <span>{{ currentDate.date }}</span>
      <span>{{ currentDate.week }}</span>
    </span>
  </div>
</template>

<style scoped>
.sp-clock {
  display: inline-flex;
  align-items: baseline;
  gap: 10px;
}

.sp-clock-time {
  font-size: 28px;
  font-weight: 600;
  letter-spacing: -0.02em;
  line-height: 1.1;
}

.sp-clock-meta {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 15px;
  opacity: 0.72;
}

@media (max-width: 640px) {
  .sp-clock-time {
    font-size: 22px;
  }
  .sp-clock-meta {
    display: none;
  }
}
</style>
