export interface ComputedRadiusTokens {
  base: number
  lg: number
  sm: number
  xs: number
  segInner: number
  check: number
  pill: number
}

/**
 * 与 AnGe-Panel 主站 src/hooks/useTheme.ts computeGlobalRadiusTokens 100% 同构：
 * - enabled === false 或 rawPx === 0 -> 全部退化为 0px 锐利直角
 * - 否则在 0..30px 间按同心几何推导出 base / lg / sm / xs / segInner / check / pill
 */
export function computeGlobalRadiusTokens(enabled?: boolean, rawPx?: number): ComputedRadiusTokens {
  if (enabled === false) {
    return { base: 0, lg: 0, sm: 0, xs: 0, segInner: 0, check: 0, pill: 0 }
  }

  const parsed = Number(rawPx)
  const base = Number.isFinite(parsed) ? Math.max(0, Math.min(30, Math.round(parsed))) : 16
  if (base === 0) {
    return { base: 0, lg: 0, sm: 0, xs: 0, segInner: 0, check: 0, pill: 0 }
  }

  const xs = base <= 6 ? Math.max(2, base - 2) : Math.min(22, base - 5)
  return {
    base,
    lg: Math.min(34, base + Math.min(4, Math.ceil(base * 0.2))),
    sm: base <= 4 ? base : Math.min(26, base - 3),
    xs,
    segInner: Math.max(0, base - 5),
    check: Math.min(5, Math.max(2, Math.round(base * 0.35))),
    pill: 999,
  }
}

export function applyGlobalRadiusCssVars(
  root: HTMLElement,
  enabled?: boolean,
  rawPx?: number,
): ComputedRadiusTokens {
  const r = computeGlobalRadiusTokens(enabled, rawPx)
  root.style.setProperty('--sp-ui-radius', `${r.base}px`)
  root.style.setProperty('--sp-ui-radius-lg', `${r.lg}px`)
  root.style.setProperty('--sp-ui-radius-sm', `${r.sm}px`)
  root.style.setProperty('--sp-ui-radius-xs', `${r.xs}px`)
  root.style.setProperty('--sp-ui-radius-seg-inner', `${r.segInner}px`)
  root.style.setProperty('--sp-ui-radius-check', `${r.check}px`)
  root.style.setProperty('--sp-ui-radius-pill', `${r.pill}px`)
  return r
}
