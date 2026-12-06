import { describe, expect, it } from 'vitest'
import { flattenSourceBookmarks, resolveBookmarkRoots } from '@/shared/bookmarks'

describe('bookmarks tree resolution and multi-level flattening', () => {
  it('resolves Chrome & Edge three bookmark roots across folderType, titles, and fallback ids', () => {
    const edgeTree = [
      {
        id: '0',
        children: [
          { id: '1', title: '收藏夹栏', children: [] },
          { id: '2', title: '其他收藏夹', children: [] },
          { id: '3', title: '移动设备收藏夹', children: [] },
        ],
      },
    ]
    const resolvedEdge = resolveBookmarkRoots(edgeTree)
    expect(resolvedEdge['bookmarks-bar']?.id).toBe('1')
    expect(resolvedEdge.other?.id).toBe('2')
    expect(resolvedEdge.mobile?.id).toBe('3')

    const modernChromeTree = [
      {
        id: '0',
        children: [
          { id: '101', title: 'Custom Bar', folderType: 'bookmarks-bar', children: [] },
          { id: '202', title: 'Custom Other', folderType: 'other', children: [] },
          { id: '303', title: 'Custom Mobile', folderType: 'mobile', children: [] },
        ],
      },
    ]
    const resolvedModern = resolveBookmarkRoots(modernChromeTree)
    expect(resolvedModern['bookmarks-bar']?.id).toBe('101')
    expect(resolvedModern.other?.id).toBe('202')
    expect(resolvedModern.mobile?.id).toBe('303')
  })

  it('merges arbitrary nested subfolders into their level-1 parent folder, skips invalid & empty folders, and counts duplicates', () => {
    const barNode = {
      id: '1',
      title: '书签栏',
      children: [
        // 根目录散落书签
        { id: 'b1', title: 'Google', url: 'https://www.google.com/' },
        { id: 'b2', title: 'Bad Bookmarklet', url: 'javascript:void(0)' },
        // 一级目录含 2 级和 3 级嵌套
        {
          id: 'f1',
          title: '开发文档',
          children: [
            { id: 'b3', title: 'GitHub', url: 'https://github.com/vercel' },
            {
              id: 'f1-1',
              title: '前端',
              children: [
                {
                  id: 'f1-1-1',
                  title: 'Vue 生态',
                  children: [
                    { id: 'b4', title: 'Vue 3', url: 'https://cn.vuejs.org/guide/' },
                    { id: 'b5', title: 'Vite', url: 'https://vitejs.dev/config/' },
                  ],
                },
              ],
            },
            {
              id: 'f1-2',
              title: '后端',
              children: [
                { id: 'b6', title: 'Go', url: 'https://go.dev/doc/' },
                // 同域名批内重复
                { id: 'b7', title: 'Go 2', url: 'https://go.dev/pkg/' },
              ],
            },
          ],
        },
        // 空文件夹（含嵌套空文件夹）应自动跳过
        {
          id: 'f2',
          title: '空目录',
          children: [
            { id: 'f2-1', title: '内部空目录', children: [] },
            { id: 'b8', title: 'Chrome Internal', url: 'chrome://settings' },
          ],
        },
      ],
    }

    const existing = new Set(['vitejs.dev'])
    const snapshot = flattenSourceBookmarks('bookmarks-bar', barNode, existing, '书签栏（根目录）')

    expect(snapshot.folders.map(f => f.title)).toEqual(['开发文档', '书签栏（根目录）'])

    const devFolder = snapshot.folders[0]
    expect(devFolder.isRootLoose).toBe(false)
    expect(devFolder.items.map(i => i.title)).toEqual(['GitHub', 'Vue 3', 'Vite', 'Go', 'Go 2'])
    expect(devFolder.mergedSubfolders).toEqual(['前端 / Vue 生态', '后端'])
    // Vite 与面板已有重复 + Go 2 与批内 Go 重复 = 2
    expect(devFolder.duplicateCount).toBe(2)
    expect(devFolder.newCount).toBe(3)

    const looseFolder = snapshot.folders[1]
    expect(looseFolder.isRootLoose).toBe(true)
    expect(looseFolder.items).toHaveLength(1)
    expect(looseFolder.items[0].url).toBe('https://www.google.com/')
  })
})
