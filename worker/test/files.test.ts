import { describe, expect, test } from 'vitest'
import { callApi, createTestApp, createTestEnv } from './helpers'

const png = new Uint8Array([0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D])
const svg = '<svg xmlns="http://www.w3.org/2000/svg"><rect width="2" height="2"/></svg>'

describe('R2 file APIs and /uploads', () => {
  test('uploads an allowed image, lists it, serves it, and rejects bad files', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    const login = await callApi(app, env, '/api/login', { body: { username: 'admin', password: 'admin' } })
    const token = login.json.data.token as string

    const form = new FormData()
    form.append('imgfile', new File([png], '../../etc/passwd.png', { type: 'image/png' }), '../../etc/passwd.png')
    const uploaded = await app.request('/api/file/uploadImg?fileType=icon', { method: 'POST', headers: { token }, body: form }, env)
    const uploadedJson = await uploaded.json() as { code: number, data: { imageUrl: string, id: number, fileType: string } }
    expect(uploaded.status).toBe(200)
    expect(uploadedJson.code).toBe(0)
    expect(uploadedJson.data.fileType).toBe('icon')
    expect(uploadedJson.data.imageUrl.startsWith('/uploads/')).toBe(true)
    expect(uploadedJson.data.imageUrl.includes('..')).toBe(false)

    const served = await app.request(uploadedJson.data.imageUrl, { method: 'GET' }, env)
    expect(served.status).toBe(200)
    expect(served.headers.get('x-content-type-options')).toBe('nosniff')
    expect(served.headers.get('cache-control')).toContain('max-age=86400')
    expect(new Uint8Array(await served.arrayBuffer()).slice(0, 4)).toEqual(png.slice(0, 4))

    const svgForm = new FormData()
    svgForm.append('imgfile', new File([svg], 'mark.svg', { type: 'image/svg+xml' }))
    const svgUp = await app.request('/api/file/uploadImg', { method: 'POST', headers: { token }, body: svgForm }, env)
    const svgJson = await svgUp.json() as { code: number, data: { imageUrl: string } }
    expect(svgJson.code).toBe(0)
    const svgRes = await app.request(svgJson.data.imageUrl, { method: 'GET' }, env)
    expect(svgRes.headers.get('content-security-policy')).toContain('sandbox')
    expect(svgRes.headers.get('x-content-type-options')).toBe('nosniff')

    const bad = new FormData()
    bad.append('imgfile', new File([new Uint8Array([1, 2, 3])], 'note.exe'))
    const rejected = await app.request('/api/file/uploadImg', { method: 'POST', headers: { token }, body: bad }, env)
    expect((await rejected.json() as { code: number }).code).toBe(1301)

    const script = new FormData()
    script.append('imgfile', new File(['<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>'], 'bad.svg'))
    const scriptRejected = await app.request('/api/file/uploadImg', { method: 'POST', headers: { token }, body: script }, env)
    expect((await scriptRejected.json() as { code: number }).code).toBe(1301)

    const batch = new FormData()
    for (let i = 0; i < 21; i++)
      batch.append('files[]', new File([png], `f${i}.png`))
    const tooMany = await app.request('/api/file/uploadFiles', { method: 'POST', headers: { token }, body: batch }, env)
    const tooManyJson = await tooMany.json() as { code: number, msg: string }
    expect(tooManyJson.code).toBe(-1)
    expect(tooManyJson.msg).toContain('20')

    const okBatch = new FormData()
    okBatch.append('files[]', new File([png], 'a.png'))
    okBatch.append('files[]', new File([png], 'b.png'))
    const batchRes = await app.request('/api/file/uploadFiles?fileType=wallpaper', { method: 'POST', headers: { token }, body: okBatch }, env)
    const batchJson = await batchRes.json() as { code: number, data: { succMap: Record<string, string>, errFiles: string[] } }
    expect(batchJson.code).toBe(0)
    expect(Object.keys(batchJson.data.succMap)).toEqual(['a.png', 'b.png'])
    expect(batchJson.data.errFiles).toEqual([])

    const list = await callApi(app, env, '/api/file/getList', { token, body: { fileType: 'icon' } })
    expect(list.json.code).toBe(0)
    expect(list.json.data.list.some((row: { src: string }) => row.src === uploadedJson.data.imageUrl)).toBe(true)
    expect(list.json.data.list.every((row: { fileType: string }) => row.fileType === 'icon')).toBe(true)

    const removed = await callApi(app, env, '/api/file/deletes', { token, body: { ids: [uploadedJson.data.id] } })
    expect(removed.json.code).toBe(0)
    const gone = await app.request(uploadedJson.data.imageUrl, { method: 'GET' }, env)
    expect(gone.status).toBe(404)

    const anon = await app.request('/api/file/uploadImg', { method: 'POST', body: form }, env)
    expect((await anon.json() as { code: number }).code).toBe(1000)
  })
})
