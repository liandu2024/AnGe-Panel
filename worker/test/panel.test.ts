import { describe, expect, test } from 'vitest'
import { callApi, createTestApp, createTestEnv } from './helpers'

async function adminToken(app: ReturnType<typeof createTestApp>, env: ReturnType<typeof createTestEnv>) {
  const login = await callApi(app, env, '/api/login', { body: { username: 'admin', password: 'admin' } })
  expect(login.json.code).toBe(0)
  return login.json.data.token as string
}

describe('panel groups, items, and config', () => {
  test('groups and items support edit, list, privacy, sort, and delete rules', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    const token = await adminToken(app, env)

    const empty = await callApi(app, env, '/api/panel/itemIconGroup/getList', { token, body: {} })
    expect(empty.json.code).toBe(0)
    expect(empty.json.data.list.map((group: { title: string, groupType: string }) => group.title)).toEqual(['网站', '网页'])

    const created = await callApi(app, env, '/api/panel/itemIconGroup/edit', {
      token,
      body: { title: 'Private', groupType: 'website', isPrivate: true, icon: 'mdi:lock' },
    })
    expect(created.json.code).toBe(0)
    expect(created.json.data.id).toBeGreaterThan(0)
    expect(created.json.data.isPrivate).toBe(true)

    const website = await callApi(app, env, '/api/panel/itemIconGroup/getList', {
      token,
      body: { groupType: 'website' },
    })
    const titles = website.json.data.list.map((group: { title: string }) => group.title)
    expect(titles).toContain('网站')
    expect(titles).toContain('Private')
    expect(titles).not.toContain('网页')

    const siteGroup = website.json.data.list.find((group: { title: string }) => group.title === '网站')
    const item = await callApi(app, env, '/api/panel/itemIcon/edit', {
      token,
      body: {
        itemIconGroupId: siteGroup.id,
        title: 'Example',
        url: 'https://example.com',
        icon: { itemType: 2, src: 'https://example.com/favicon.ico', text: '', backgroundColor: '' },
      },
    })
    expect(item.json.code).toBe(0)
    expect(item.json.data.id).toBeGreaterThan(0)
    expect(item.json.data.url).toBe('https://example.com')

    const dup = await callApi(app, env, '/api/panel/itemIcon/edit', {
      token,
      body: { itemIconGroupId: siteGroup.id, title: 'Again', url: 'https://example.com', icon: { itemType: 2, src: '' } },
    })
    expect(dup.json.code).toBe(-1)
    expect(dup.json.msg).toContain('已有重复链接')

    const badUrl = await callApi(app, env, '/api/panel/itemIcon/edit', {
      token,
      body: { itemIconGroupId: siteGroup.id, title: 'JS', url: 'javascript:alert(1)', icon: { itemType: 2, src: '' } },
    })
    expect(badUrl.json.code).toBe(-1)

    const listed = await callApi(app, env, '/api/panel/itemIcon/getListByGroupId', {
      token,
      body: { itemIconGroupId: siteGroup.id },
    })
    expect(listed.json.code).toBe(0)
    expect(listed.json.data.list).toHaveLength(1)
    expect(listed.json.data.list[0].icon.src).toBe('https://example.com/favicon.ico')

    const withGroups = await callApi(app, env, '/api/panel/itemIcon/getListWithGroups', {
      token,
      body: { groupType: 'website' },
    })
    expect(withGroups.json.code).toBe(0)
    const site = withGroups.json.data.list.find((group: { title: string }) => group.title === '网站')
    expect(site.items).toHaveLength(1)

    await callApi(app, env, '/api/panel/users/setPublicVisitUser', { token, body: { userId: 1 } })
    const publicList = await callApi(app, env, '/api/panel/itemIconGroup/getList', { body: { groupType: 'website' } })
    expect(publicList.json.code).toBe(0)
    expect(publicList.json.data.list.map((group: { title: string }) => group.title)).not.toContain('Private')

    const sorted = await callApi(app, env, '/api/panel/itemIcon/saveSort', {
      token,
      body: { itemIconGroupId: created.json.data.id, sortItems: [{ id: item.json.data.id, sort: 3 }] },
    })
    expect(sorted.json.code).toBe(0)
    const moved = await callApi(app, env, '/api/panel/itemIcon/getListByGroupId', {
      token,
      body: { itemIconGroupId: created.json.data.id },
    })
    expect(moved.json.data.list[0].sort).toBe(3)

    const batch = await callApi(app, env, '/api/panel/itemIcon/saveSortBatch', {
      token,
      body: { groups: [{ itemIconGroupId: siteGroup.id, sortItems: [{ id: item.json.data.id, sort: 1 }] }] },
    })
    expect(batch.json.code).toBe(0)

    const added = await callApi(app, env, '/api/panel/itemIcon/addMultiple', {
      token,
      body: [{ itemIconGroupId: siteGroup.id, title: 'Two', url: 'https://example.org', icon: { itemType: 2, src: '' } }],
    })
    expect(added.json.code).toBe(0)
    expect(added.json.data[0].title).toBe('Two')

    const removed = await callApi(app, env, '/api/panel/itemIcon/deletes', {
      token,
      body: { ids: [added.json.data[0].id] },
    })
    expect(removed.json.code).toBe(0)

    const allGroups = await callApi(app, env, '/api/panel/itemIconGroup/getList', { token, body: {} })
    const keep = await callApi(app, env, '/api/panel/itemIconGroup/deletes', {
      token,
      body: { ids: allGroups.json.data.list.map((group: { id: number }) => group.id) },
    })
    expect(keep.json.code).toBe(1201)
  })

  test('import append and overwrite, userConfig, and moduleConfig', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    const token = await adminToken(app, env)
    const appended = await callApi(app, env, '/api/panel/itemIcon/importAppend', {
      token,
      body: {
        groups: [{
          title: 'Imported',
          groupType: 'webpage',
          items: [{ title: 'Doc', url: 'https://docs.example', icon: { itemType: 2, src: '' } }],
        }],
      },
    })
    expect(appended.json.code).toBe(0)
    expect(appended.json.data.groups).toBe(1)
    expect(appended.json.data.items).toBe(1)

    const overwritten = await callApi(app, env, '/api/panel/itemIcon/importOverwrite', {
      token,
      body: {
        groups: [{
          title: 'Only',
          groupType: 'website',
          children: [{ title: 'Home', url: 'https://home.example', icon: { itemType: 1, text: 'H', backgroundColor: '#fff' } }],
        }],
      },
    })
    expect(overwritten.json.code).toBe(0)
    const groups = await callApi(app, env, '/api/panel/itemIconGroup/getList', { token, body: {} })
    expect(groups.json.data.list.map((group: { title: string }) => group.title)).toEqual(['Only'])

    const setCfg = await callApi(app, env, '/api/panel/userConfig/set', {
      token,
      body: { panel: { backgroundBlur: 8 } },
    })
    expect(setCfg.json.code).toBe(0)
    const setSearch = await callApi(app, env, '/api/panel/userConfig/set', {
      token,
      body: { searchEngine: { name: 'bing' } },
    })
    expect(setSearch.json.code).toBe(0)
    const got = await callApi(app, env, '/api/panel/userConfig/get', { token, body: {} })
    expect(got.json.code).toBe(0)
    expect(got.json.data.panel.backgroundBlur).toBe(8)
    expect(got.json.data.searchEngine.name).toBe('bing')

    const saved = await callApi(app, env, '/api/system/moduleConfig/save', {
      token,
      body: { name: 'clock', value: { show: true } },
    })
    expect(saved.json.code).toBe(0)
    const module = await callApi(app, env, '/api/system/moduleConfig/getByName', {
      token,
      body: { name: 'clock' },
    })
    expect(module.json.code).toBe(0)
    expect(module.json.data.show).toBe(true)

    const anon = await callApi(app, env, '/api/panel/itemIcon/edit', {
      body: { itemIconGroupId: 1, title: 'x', url: 'https://x.test' },
    })
    expect(anon.json.code).toBe(1000)
  })
})
