import { h } from 'vue'
import type { VNode } from 'vue'
import type { SelectOption } from 'naive-ui'
import type { Language, Theme } from '@/store/modules/app/helper'

export function renderMonitorIcon(size = 15): VNode {
  return h(
    'svg',
    {
      'viewBox': '0 0 24 24',
      'width': size,
      'height': size,
      'fill': 'none',
      'stroke': 'currentColor',
      'stroke-width': '1.85',
      'stroke-linecap': 'round',
      'stroke-linejoin': 'round',
      'style': 'flex-shrink: 0; opacity: 0.88;',
      'aria-hidden': 'true',
    },
    [
      h('rect', { x: '2.5', y: '3.5', width: '19', height: '13', rx: '2.2' }),
      h('path', { d: 'M8.5 20.5h7M12 16.5v4' }),
    ],
  )
}

export function renderSunIcon(size = 15): VNode {
  return h(
    'svg',
    {
      'viewBox': '0 0 24 24',
      'width': size,
      'height': size,
      'fill': 'none',
      'stroke': 'currentColor',
      'stroke-width': '1.85',
      'stroke-linecap': 'round',
      'stroke-linejoin': 'round',
      'style': 'flex-shrink: 0; opacity: 0.88;',
      'aria-hidden': 'true',
    },
    [
      h('circle', { cx: '12', cy: '12', r: '4' }),
      h('path', { d: 'M12 2.5v2.2M12 19.3v2.2M4.93 4.93l1.56 1.56M17.51 17.51l1.56 1.56M2.5 12h2.2M19.3 12h2.2M4.93 19.07l1.56-1.56M17.51 6.49l1.56-1.56' }),
    ],
  )
}

export function renderMoonIcon(size = 15): VNode {
  return h(
    'svg',
    {
      'viewBox': '0 0 24 24',
      'width': size,
      'height': size,
      'fill': 'none',
      'stroke': 'currentColor',
      'stroke-width': '1.85',
      'stroke-linecap': 'round',
      'stroke-linejoin': 'round',
      'style': 'flex-shrink: 0; opacity: 0.88;',
      'aria-hidden': 'true',
    },
    [
      h('path', { d: 'M20.4 13.4A8.5 8.5 0 1 1 10.6 3.6a6.6 6.6 0 0 0 9.8 9.8Z' }),
    ],
  )
}

export function renderGlobeIcon(size = 15): VNode {
  return h(
    'svg',
    {
      'viewBox': '0 0 24 24',
      'width': size,
      'height': size,
      'fill': 'none',
      'stroke': 'currentColor',
      'stroke-width': '1.8',
      'stroke-linecap': 'round',
      'stroke-linejoin': 'round',
      'style': 'flex-shrink: 0; opacity: 0.88;',
      'aria-hidden': 'true',
    },
    [
      h('circle', { cx: '12', cy: '12', r: '9' }),
      h('path', { d: 'M3.5 9h17M3.5 15h17' }),
      h('path', { d: 'M12 3a13.5 13.5 0 0 0 0 18M12 3a13.5 13.5 0 0 1 0 18' }),
    ],
  )
}

export function renderCheckIcon(size = 14): VNode {
  return h(
    'svg',
    {
      'viewBox': '0 0 24 24',
      'width': size,
      'height': size,
      'fill': 'none',
      'stroke': 'currentColor',
      'stroke-width': '2.2',
      'stroke-linecap': 'round',
      'stroke-linejoin': 'round',
      'style': 'flex-shrink: 0;',
      'aria-hidden': 'true',
    },
    [
      h('path', { d: 'M5 12.5 9.5 17 19 7.5' }),
    ],
  )
}

function renderLanguageBadgeSvg(badgeText: string, size = 15, isLatin = false): VNode {
  const width = isLatin ? Math.round(size * 1.28) : size
  const viewBox = isLatin ? '0 0 30 24' : '0 0 24 24'
  return h(
    'svg',
    {
      'viewBox': viewBox,
      'width': width,
      'height': size,
      'fill': 'none',
      'style': 'flex-shrink: 0; opacity: 0.92; overflow: visible;',
      'aria-hidden': 'true',
    },
    [
      h(
        'text',
        {
          'x': isLatin ? '15' : '12',
          'y': isLatin ? '12.5' : '12.6',
          'text-anchor': 'middle',
          'dominant-baseline': 'central',
          'fill': 'currentColor',
          'font-size': isLatin ? '19.5' : '21.5',
          'font-weight': isLatin ? '700' : '600',
          'letter-spacing': isLatin ? '-0.6' : '0',
          'style': 'font-family: var(--sp-font-sans);',
        },
        badgeText,
      ),
    ],
  )
}

export function renderThemeOptionIcon(theme: Theme, size = 15): VNode {
  if (theme === 'light')
    return renderSunIcon(size)
  if (theme === 'dark')
    return renderMoonIcon(size)
  return renderMonitorIcon(size)
}

export function renderLanguageOptionIcon(language: Language, size = 15): VNode {
  if (language === 'zh-CN')
    return renderLanguageBadgeSvg('简', size, false)
  if (language === 'zh-TW')
    return renderLanguageBadgeSvg('繁', size, false)
  if (language === 'en-US')
    return renderLanguageBadgeSvg('EN', size, true)
  return renderGlobeIcon(size)
}

export function renderThemeSelectLabel(option: SelectOption): VNode {
  const value = String(option.value || 'auto') as Theme
  return h('span', { class: 'sp-choice-label-row' }, [
    h('span', { class: 'sp-choice-icon-slot' }, [renderThemeOptionIcon(value, 14)]),
    h('span', { class: 'sp-choice-label-text' }, String(option.label ?? '')),
  ])
}

export function renderLanguageSelectLabel(option: SelectOption): VNode {
  const value = String(option.value || 'auto') as Language
  return h('span', { class: 'sp-choice-label-row' }, [
    h('span', { class: 'sp-choice-icon-slot' }, [renderLanguageOptionIcon(value, 14)]),
    h('span', { class: 'sp-choice-label-text' }, String(option.label ?? '')),
  ])
}
