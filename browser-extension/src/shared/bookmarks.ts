import type {
  BookmarkSourceKey,
  BookmarkSourceSnapshot,
  MergedBookmarkFolder,
  MergedBookmarkItem,
} from './types'
import { extractItemDomainKey, isSupportedPageUrl, normalizeNavigationUrl } from './url'

type BookmarkNodeLike = {
  id: string
  title?: string
  url?: string
  folderType?: string
  children?: BookmarkNodeLike[]
}

const SOURCE_TITLE_MATCHERS: Record<BookmarkSourceKey, RegExp> = {
  'bookmarks-bar': /^(书签栏|書籤列|收藏夹栏|我的最愛列|bookmarks?\s*bar|favorites?\s*bar)$/i,
  'other': /^(其他书签|其他書籤|其他收藏夹|其他我的最愛|other\s*(bookmarks?|favorites?))$/i,
  'mobile': /^(移动设备书签|移动设备收藏夹|行動裝置書籤|行動裝置我的最愛|mobile\s*(bookmarks?|favorites?))$/i,
}

const SOURCE_FALLBACK_IDS: Record<BookmarkSourceKey, string> = {
  'bookmarks-bar': '1',
  'other': '2',
  'mobile': '3',
}

/**
 * 兼容 Chrome 与 Edge 全部版本的书签三源识别：
 * 优先级：folderType -> 系统内置 ID ('1'/'2'/'3') -> 多语种标题正则兜底
 */
export function resolveBookmarkRoots(
  treeRoots: BookmarkNodeLike[],
): Record<BookmarkSourceKey, BookmarkNodeLike | null> {
  const result: Record<BookmarkSourceKey, BookmarkNodeLike | null> = {
    'bookmarks-bar': null,
    'other': null,
    'mobile': null,
  }

  const topContainers: BookmarkNodeLike[] = []
  for (const root of treeRoots) {
    if (Array.isArray(root.children) && root.children.length > 0 && root.id === '0') {
      topContainers.push(...root.children)
    }
    else {
      topContainers.push(root)
    }
  }

  const assigned = new Set<string>()
  const keys: BookmarkSourceKey[] = ['bookmarks-bar', 'other', 'mobile']

  // Pass 1: 标准 folderType
  for (const node of topContainers) {
    const ft = (node.folderType || '').toLowerCase() as BookmarkSourceKey
    if (keys.includes(ft) && !result[ft]) {
      result[ft] = node
      assigned.add(node.id)
    }
  }

  // Pass 2: 标题匹配（对 Edge / Chrome 中文、繁体、英文均生效）
  for (const key of keys) {
    if (result[key])
      continue
    const match = topContainers.find(
      n => !assigned.has(n.id) && SOURCE_TITLE_MATCHERS[key].test((n.title || '').trim()),
    )
    if (match) {
      result[key] = match
      assigned.add(match.id)
    }
  }

  // Pass 3: 系统默认 ID 兜底
  for (const key of keys) {
    if (result[key])
      continue
    const fallbackId = SOURCE_FALLBACK_IDS[key]
    const match = topContainers.find(n => !assigned.has(n.id) && n.id === fallbackId)
    if (match) {
      result[key] = match
      assigned.add(match.id)
    }
  }

  return result
}

/**
 * 将某个浏览器书签根源拍平为「合并后的第一级目录」列表：
 * - 直接子文件夹保留为一级目录，内部任意深层子目录自动合并至该一级目录
 * - 根目录散落书签归集为单独一项
 * - 自动过滤空文件夹与非 http/https 链接，按完整域名预判重复数量
 */
export function flattenSourceBookmarks(
  sourceKey: BookmarkSourceKey,
  sourceNode: BookmarkNodeLike | null,
  existingDomainKeys: Set<string>,
  rootLooseLabel: string,
): BookmarkSourceSnapshot {
  const nativeTitle = (sourceNode?.title || '').trim() || rootLooseLabel
  if (!sourceNode || !Array.isArray(sourceNode.children)) {
    return { key: sourceKey, nativeTitle, folders: [], totalItems: 0 }
  }

  const folders: MergedBookmarkFolder[] = []
  const looseItems: MergedBookmarkItem[] = []
  const batchSeenDomains = new Set<string>(existingDomainKeys)

  const makeItem = (node: BookmarkNodeLike, originPath: string): MergedBookmarkItem | null => {
    if (!node.url || !isSupportedPageUrl(node.url))
      return null
    const url = normalizeNavigationUrl(node.url)
    const domainKey = extractItemDomainKey(url)
    const isDuplicate = Boolean(domainKey && batchSeenDomains.has(domainKey))
    if (domainKey && !isDuplicate)
      batchSeenDomains.add(domainKey)
    const title = (node.title || '').trim() || domainKey || url
    return {
      id: node.id,
      title,
      url,
      domainKey,
      originPath,
      isDuplicate,
    }
  }

  for (const child of sourceNode.children) {
    // 根目录直接散落书签
    if (child.url) {
      const item = makeItem(child, '')
      if (item)
        looseItems.push(item)
      continue
    }

    // 第一级子文件夹：DFS 保序吸收全部深层子目录书签
    if (Array.isArray(child.children)) {
      const folderTitle = (child.title || '').trim() || rootLooseLabel
      const collected: MergedBookmarkItem[] = []
      const mergedSubfolders = new Set<string>()

      const walk = (nodes: BookmarkNodeLike[], pathStack: string[]) => {
        for (const cur of nodes) {
          if (cur.url) {
            const originPath = pathStack.join(' / ')
            const item = makeItem(cur, originPath)
            if (item) {
              collected.push(item)
              if (originPath)
                mergedSubfolders.add(originPath)
            }
          }
          else if (Array.isArray(cur.children)) {
            const subName = (cur.title || '').trim()
            walk(cur.children, subName ? [...pathStack, subName] : pathStack)
          }
        }
      }

      walk(child.children, [])

      if (collected.length > 0) {
        const duplicateCount = collected.filter(it => it.isDuplicate).length
        folders.push({
          id: child.id,
          title: folderTitle,
          isRootLoose: false,
          items: collected,
          mergedSubfolders: Array.from(mergedSubfolders),
          duplicateCount,
          newCount: collected.length - duplicateCount,
        })
      }
    }
  }

  if (looseItems.length > 0) {
    const duplicateCount = looseItems.filter(it => it.isDuplicate).length
    folders.push({
      id: `__root__:${sourceKey}`,
      title: rootLooseLabel,
      isRootLoose: true,
      items: looseItems,
      mergedSubfolders: [],
      duplicateCount,
      newCount: looseItems.length - duplicateCount,
    })
  }

  const totalItems = folders.reduce((sum, f) => sum + f.items.length, 0)
  return { key: sourceKey, nativeTitle, folders, totalItems }
}
