import type { GenericAbortSignal } from 'axios'
import { get, post } from '@/utils/request'

export function addMultiple<T>(req: Panel.ItemInfo[]) {
  return post<T>({
    url: '/panel/itemIcon/addMultiple',
    data: req,
  })
}

export function edit<T>(req: Panel.ItemInfo) {
  return post<T>({
    url: '/panel/itemIcon/edit',
    data: req,
  })
}

export function getListByGroupId<T>(itemIconGroupId: number | undefined) {
  return post<T>({
    url: '/panel/itemIcon/getListByGroupId',
    data: { itemIconGroupId },
  })
}

export function getListWithGroups<T>(groupType?: 'website' | 'webpage') {
  return post<T>({
    url: '/panel/itemIcon/getListWithGroups',
    data: { groupType },
  })
}

export function deletes<T>(ids: number[]) {
  return post<T>({
    url: '/panel/itemIcon/deletes',
    data: { ids },
  })
}

export function saveSort<T>(data: Panel.ItemIconSortRequest) {
  return post<T>({
    url: '/panel/itemIcon/saveSort',
    data,
  })
}

export function saveSortBatch<T>(groups: Panel.ItemIconSortRequest[]) {
  return post<T>({
    url: '/panel/itemIcon/saveSortBatch',
    data: { groups },
  })
}

export interface ImportOverwriteGroupPayload {
  title: string
  icon?: string
  description?: string
  groupType?: 'website' | 'webpage' | string
  isPrivate?: boolean
  sort?: number
  items: Panel.ItemInfo[]
}

export function importOverwrite<T>(groups: ImportOverwriteGroupPayload[]) {
  return post<T>({
    url: '/panel/itemIcon/importOverwrite',
    data: { groups },
  })
}

export function getSiteFavicon<T>(url: string) {
  return post<T>({
    url: '/panel/itemIcon/getSiteFavicon',
    data: { url },
  })
}

export function searchIgoutuIcons(
  q: string,
  options?: { amount?: number; offset?: number; signal?: GenericAbortSignal },
) {
  return get<Panel.IgoutuSearchResult>({
    url: '/panel/icon/igoutu/search',
    data: {
      q,
      amount: options?.amount ?? 40,
      offset: options?.offset ?? 0,
    },
    signal: options?.signal,
  })
}

export function downloadIgoutuIcon(item: {
  id: string
  name?: string
  commonName?: string
  platform?: string
  category?: string
}) {
  return post<Panel.IgoutuDownloadResult>({
    url: '/panel/icon/igoutu/download',
    data: item,
  })
}

export function searchIconifyIcons(
  q: string,
  options?: { limit?: number; signal?: GenericAbortSignal },
) {
  return get<Panel.IconifySearchResult>({
    url: '/panel/icon/iconify/search',
    data: {
      q,
      limit: options?.limit ?? 48,
    },
    signal: options?.signal,
  })
}

export function downloadIconifyIcon(item: {
  prefix: string
  name: string
  collection?: string
}) {
  return post<Panel.IconifyDownloadResult>({
    url: '/panel/icon/iconify/download',
    data: item,
  })
}

export function fetchSiteIconCandidates(
  url: string,
  options?: { signal?: GenericAbortSignal },
) {
  return post<Panel.SiteIconCandidatesResult>({
    url: '/panel/icon/site/candidates',
    data: { url },
    signal: options?.signal,
  })
}

export function downloadSiteIcon(id: string) {
  return post<Panel.SiteIconDownloadResult>({
    url: '/panel/icon/site/download',
    data: { id },
  })
}
