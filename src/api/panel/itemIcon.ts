import type { GenericAbortSignal } from 'axios'
import type { Response } from '@/utils/request'
import { get, post } from '@/utils/request'
import request from '@/utils/request/axios'
import { useAppStore, useAuthStore } from '@/store'
import { resolveEffectiveLanguage } from '@/store/modules/app/helper'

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

export interface ImportGroupResult {
  groups: number
  items: number
  skippedItems?: number
}

export function importOverwrite<T = ImportGroupResult>(groups: ImportOverwriteGroupPayload[]) {
  return post<T>({
    url: '/panel/itemIcon/importOverwrite',
    data: { groups },
  })
}

export function importAppend<T = ImportGroupResult>(groups: ImportOverwriteGroupPayload[]) {
  return post<T>({
    url: '/panel/itemIcon/importAppend',
    data: { groups },
  })
}

export interface BackupZipImportResult {
  groups: number
  items: number
  skippedItems?: number
  files: number
  styleRestored: boolean
}

function buildAuthHeaders(): Record<string, string> {
  const authStore = useAuthStore()
  const appStore = useAppStore()
  return {
    token: authStore.token || '',
    lang: resolveEffectiveLanguage(appStore.language),
  }
}

export async function exportBackupZip(appVersion?: string): Promise<{ blob: Blob; filename: string }> {
  const res = await request.post('/panel/backup/export', null, {
    params: appVersion ? { appVersion } : undefined,
    responseType: 'blob',
    headers: buildAuthHeaders(),
  })
  const contentType = String(res.headers['content-type'] || '').toLowerCase()
  const blob = res.data as Blob
  if (contentType.includes('application/json')) {
    const text = await blob.text()
    let msg = ''
    try {
      const parsed = JSON.parse(text) as { msg?: string }
      msg = parsed.msg || ''
    }
    catch {
      msg = text
    }
    throw new Error(msg || 'Export failed')
  }
  const disposition = String(res.headers['content-disposition'] || '')
  const match = /filename="?([^";]+)"?/i.exec(disposition)
  const filename = match?.[1] || 'AnGePanel-Backup.zip'
  return { blob, filename }
}

export async function importBackupZip(
  file: File,
  options: { mode: 'append' | 'overwrite'; importIcons: boolean; importStyle: boolean },
): Promise<Response<BackupZipImportResult>> {
  const formData = new FormData()
  formData.append('file', file)
  formData.append('mode', options.mode)
  formData.append('importIcons', String(options.importIcons))
  formData.append('importStyle', String(options.importStyle))

  const res = await request.post<Response<BackupZipImportResult>>('/panel/backup/import', formData, {
    headers: buildAuthHeaders(),
  })
  return res.data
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
