export const LINK_SLOT_NAME_MAX_LENGTH = 20
export const MAX_LINK_SLOT_INDEX = 50

const SLOT_KEY_RE = /^(?:0|[1-9]\d*)$/

export type LinkSlotTranslateFn = (key: string, params?: Record<string, unknown>) => string

export function sanitizeLinkSlotNames(raw?: unknown): Record<string, string> {
  if (!raw || typeof raw !== 'object' || Array.isArray(raw))
    return {}
  const result: Record<string, string> = {}
  for (const [key, val] of Object.entries(raw as Record<string, unknown>)) {
    if (!SLOT_KEY_RE.test(key))
      continue
    const idx = Number(key)
    if (!Number.isInteger(idx) || idx < 0 || idx > MAX_LINK_SLOT_INDEX)
      continue
    if (typeof val !== 'string')
      continue
    const trimmed = val.trim().slice(0, LINK_SLOT_NAME_MAX_LENGTH)
    if (trimmed)
      result[String(idx)] = trimmed
  }
  return result
}

export function getDefaultLinkSlotLabel(slot: number, translate: LinkSlotTranslateFn): string {
  if (slot <= 0)
    return translate('panelHome.linkSlotDefault')
  if (slot === 1)
    return translate('panelHome.linkSlotSecond')
  if (slot === 2)
    return translate('panelHome.linkSlotThird')
  return translate('panelHome.linkSlotNth', { index: slot + 1 })
}

export function resolveLinkSlotLabel(
  slot: number,
  customNames: Record<string, string> | null | undefined,
  translate: LinkSlotTranslateFn,
): string {
  const safeSlot = (Number.isInteger(slot) && slot > 0) ? slot : 0
  const raw = customNames?.[String(safeSlot)]
  const trimmed = typeof raw === 'string' ? raw.trim() : ''
  if (trimmed)
    return trimmed
  return getDefaultLinkSlotLabel(safeSlot, translate)
}

export function getItemExtraUrls(item?: Panel.ItemInfo | null): string[] {
  if (!item)
    return []
  const extraUrls: string[] = []
  if (Array.isArray(item.extraLinks)) {
    for (const lk of item.extraLinks) {
      const u = (lk?.url || '').trim()
      if (u)
        extraUrls.push(u)
    }
  }
  else if (item.lanUrl && item.lanUrl.trim()) {
    extraUrls.push(item.lanUrl.trim())
  }
  return extraUrls
}

export function computeGroupsMaxLinkCount(groupList: Panel.ItemIconGroup[]): number {
  let maxCount = 1
  for (const g of groupList) {
    for (const item of g.items || []) {
      const baseCount = (item.url || '').trim() ? 1 : 0
      const extraCount = getItemExtraUrls(item).length
      const total = Math.max(baseCount + extraCount, extraCount > 0 ? extraCount + 1 : 0)
      if (total > maxCount)
        maxCount = total
    }
  }
  return maxCount
}

export interface LinkSlotStats {
  maxLinkCount: number
  slotItemCounts: number[]
}

export function computeLinkSlotStats(groupLists: Panel.ItemIconGroup[][]): LinkSlotStats {
  let maxLinkCount = 1
  const counts: number[] = [0]

  for (const groupList of groupLists) {
    for (const g of groupList) {
      for (const item of g.items || []) {
        const hasMain = Boolean((item.url || '').trim())
        const extraUrls = getItemExtraUrls(item)
        const total = Math.max((hasMain ? 1 : 0) + extraUrls.length, extraUrls.length > 0 ? extraUrls.length + 1 : 0)
        if (total > maxLinkCount)
          maxLinkCount = total

        while (counts.length < maxLinkCount)
          counts.push(0)

        if (hasMain || extraUrls.length > 0)
          counts[0] += 1

        for (let i = 0; i < extraUrls.length; i++) {
          const slotIdx = i + 1
          while (counts.length <= slotIdx)
            counts.push(0)
          counts[slotIdx] += 1
        }
      }
    }
  }

  while (counts.length < maxLinkCount)
    counts.push(0)

  return {
    maxLinkCount,
    slotItemCounts: counts,
  }
}
