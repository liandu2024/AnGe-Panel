import { strFromU8, unzipSync, zipSync, strToU8 } from 'fflate'
import { describe, expect, test } from 'vitest'
import { callApi, createTestApp, createTestEnv } from './helpers'

describe('panel backup', () => {
  test('zip export and import round-trip, and a JSON file import appends', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    const login = await callApi(app, env, '/api/login', { body: { username: 'admin', password: 'admin' } })
    const token = login.json.data.token as string
    await callApi(app, env, '/api/panel/itemIcon/importOverwrite', {
      token,
      body: {
        groups: [{
          title: 'Saved',
          groupType: 'website',
          isPrivate: false,
          items: [{ title: 'One', url: 'https://one.example', icon: { itemType: 2, src: 'https://one.example/a.png' } }],
        }],
      },
    })
    await callApi(app, env, '/api/panel/userConfig/set', {
      token,
      body: { panel: { cleanCanvasMode: true }, searchEngine: { name: 'google' } },
    })

    const exported = await app.request('/api/panel/backup/export', { method: 'POST', headers: { token } }, env)
    expect(exported.status).toBe(200)
    expect(exported.headers.get('content-type')).toContain('application/zip')
    expect(exported.headers.get('content-disposition')).toContain('AnGePanel-Backup')
    const zipBytes = new Uint8Array(await exported.arrayBuffer())
    const files = unzipSync(zipBytes)
    const manifest = JSON.parse(strFromU8(files['backup.json']))
    expect(manifest.format).toBe('ange-panel-backup')
    expect(manifest.icons[0].title).toBe('Saved')
    expect(manifest.icons[0].children[0].url).toBe('https://one.example')
    expect(manifest.userConfig.panel.cleanCanvasMode).toBe(true)

    const jsonExport = await callApi(app, env, '/api/panel/backup/export?format=json', { token, body: {} })
    expect(jsonExport.json.code).toBe(0)
    expect(jsonExport.json.data.format).toBe('ange-panel-backup')
    expect(jsonExport.json.data.icons[0].title).toBe('Saved')

    await callApi(app, env, '/api/panel/itemIcon/importOverwrite', {
      token,
      body: { groups: [{ title: 'Temp', groupType: 'website', items: [] }] },
    })

    const form = new FormData()
    form.append('file', new Blob([zipBytes], { type: 'application/zip' }), 'backup.zip')
    form.append('mode', 'overwrite')
    form.append('importIcons', 'true')
    form.append('importStyle', 'true')
    const imported = await app.request('/api/panel/backup/import', { method: 'POST', headers: { token }, body: form }, env)
    const importedJson = await imported.json() as { code: number, data: { groups: number, items: number, styleRestored: boolean } }
    expect(imported.status).toBe(200)
    expect(importedJson.code).toBe(0)
    expect(importedJson.data.groups).toBe(1)
    expect(importedJson.data.items).toBe(1)
    expect(importedJson.data.styleRestored).toBe(true)
    const restored = await callApi(app, env, '/api/panel/itemIconGroup/getList', { token, body: {} })
    expect(restored.json.data.list.map((group: { title: string }) => group.title)).toEqual(['Saved'])
    const style = await callApi(app, env, '/api/panel/userConfig/get', { token, body: {} })
    expect(style.json.data.panel.cleanCanvasMode).toBe(true)

    const extra = {
      format: 'ange-panel-backup',
      version: 2,
      icons: [{ title: 'JsonGroup', groupType: 'webpage', children: [{ title: 'Page', url: 'https://page.example', icon: { itemType: 2, src: '' } }] }],
    }
    const jsonZip = zipSync({ 'backup.json': strToU8(JSON.stringify(extra)) })
    const appendForm = new FormData()
    appendForm.append('file', new Blob([jsonZip], { type: 'application/json' }), 'extra.json')
    appendForm.append('mode', 'append')
    appendForm.append('importIcons', 'true')
    appendForm.append('importStyle', 'false')
    const appended = await app.request('/api/panel/backup/import', { method: 'POST', headers: { token }, body: appendForm }, env)
    const appendedJson = await appended.json() as { code: number, data: { groups: number } }
    expect(appendedJson.code).toBe(0)
    expect(appendedJson.data.groups).toBe(1)
    const both = await callApi(app, env, '/api/panel/itemIconGroup/getList', { token, body: {} })
    const names = both.json.data.list.map((group: { title: string }) => group.title)
    expect(names).toContain('Saved')
    expect(names).toContain('JsonGroup')
  })
})
