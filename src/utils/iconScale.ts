// 参考 Open-Box 图标缩放机制：
// 像素偏移（scale）按 0px 缩放时图标内容基准（约 40px）定义：
// +1 即加大约 1px，-1 即缩小约 1px，上限 ±20px；其他尺寸图标按同一比例等比缩放，
// 外框尺寸始终固定并 overflow-hidden 居中裁剪，绝不挤动相邻文字或破坏网格对齐。
export const ICON_SCALE_LIMIT = 20
export const ICON_SCALE_REFERENCE = 40

export function clampIconScale(scale?: number | null): number {
  if (typeof scale !== 'number' || !Number.isFinite(scale))
    return 0
  return Math.max(-ICON_SCALE_LIMIT, Math.min(ICON_SCALE_LIMIT, Math.round(scale)))
}

export function iconScaleFactor(scale?: number | null, reference = ICON_SCALE_REFERENCE): number {
  const delta = clampIconScale(scale)
  if (!delta || reference <= 0)
    return 1
  return Math.max(0.4, (reference + delta) / reference)
}

export function formatIconScale(scale?: number | null): string {
  const v = clampIconScale(scale)
  return v > 0 ? `+${v}px` : `${v}px`
}
