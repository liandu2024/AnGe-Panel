import { describe, expect, it } from 'vitest'
import { computeGlobalRadiusTokens } from '@/shared/radius'

describe('computeGlobalRadiusTokens (AnGe-Panel 主站同构校验)', () => {
  it('enabled=false 时全部退化为 0px 直角', () => {
    expect(computeGlobalRadiusTokens(false, 16)).toEqual({
      base: 0,
      lg: 0,
      sm: 0,
      xs: 0,
      segInner: 0,
      check: 0,
      pill: 0,
    })
  })

  it('rawPx=0 时全部退化为 0px 直角', () => {
    expect(computeGlobalRadiusTokens(true, 0)).toEqual({
      base: 0,
      lg: 0,
      sm: 0,
      xs: 0,
      segInner: 0,
      check: 0,
      pill: 0,
    })
  })

  it('默认 16px 与主站默认值完全一致', () => {
    expect(computeGlobalRadiusTokens(true, 16)).toEqual({
      base: 16,
      lg: 20,
      sm: 13,
      xs: 11,
      segInner: 11,
      check: 5,
      pill: 999,
    })
    expect(computeGlobalRadiusTokens(undefined, undefined)).toEqual({
      base: 16,
      lg: 20,
      sm: 13,
      xs: 11,
      segInner: 11,
      check: 5,
      pill: 999,
    })
  })

  it('小圆角（4px / 6px / 8px）遵循主站下限规则', () => {
    expect(computeGlobalRadiusTokens(true, 4)).toEqual({
      base: 4,
      lg: 5,
      sm: 4,
      xs: 2,
      segInner: 0,
      check: 2,
      pill: 999,
    })
    expect(computeGlobalRadiusTokens(true, 8)).toEqual({
      base: 8,
      lg: 10,
      sm: 5,
      xs: 3,
      segInner: 3,
      check: 3,
      pill: 999,
    })
  })

  it('大圆角与越界值（24px / 30px / 99px / -5px）严格钳制', () => {
    expect(computeGlobalRadiusTokens(true, 24)).toEqual({
      base: 24,
      lg: 28,
      sm: 21,
      xs: 19,
      segInner: 19,
      check: 5,
      pill: 999,
    })
    expect(computeGlobalRadiusTokens(true, 30)).toEqual({
      base: 30,
      lg: 34,
      sm: 26,
      xs: 22,
      segInner: 25,
      check: 5,
      pill: 999,
    })
    expect(computeGlobalRadiusTokens(true, 99)).toEqual(computeGlobalRadiusTokens(true, 30))
    expect(computeGlobalRadiusTokens(true, -5)).toEqual(computeGlobalRadiusTokens(true, 0))
  })
})
