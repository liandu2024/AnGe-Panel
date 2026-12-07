import { describe, expect, test, vi } from 'vitest'
import { sendEmail } from '../src/mail'
import { callApi, createTestApp, createTestEnv } from './helpers'

describe('public system routes', () => {
  test('about, disclaimer, and unauthenticated notice and preview routes stay open', async () => {
    const env = createTestEnv()
    const app = createTestApp()
    const about = await callApi(app, env, '/api/about', { method: 'POST', body: {} })
    expect(about.json.code).toBe(0)
    expect(about.json.data.appName).toBe('AnGe-Panel')
    expect(about.json.data.versionName).toBe('2.34')
    expect(about.json.data.versionCode).toBe(234)
    expect(about.json.data.canSelfUpdate).toBe(false)

    const disclaimer = await callApi(app, env, '/api/openness/getDisclaimer')
    expect(disclaimer.json).toEqual({ code: 0, msg: 'OK', data: '' })
    const aboutText = await callApi(app, env, '/api/openness/getAboutDescription')
    expect(aboutText.json).toEqual({ code: 0, msg: 'OK', data: '' })

    const notices = await callApi(app, env, '/api/notice/getListByDisplayType', {
      body: { displayType: [1] },
    })
    expect(notices.json.code).toBe(0)
    expect(notices.json.data).toEqual({ list: [], count: 0 })

    for (const path of [
      '/api/panel/icon/site/preview/1',
      '/api/panel/icon/igoutu/preview/2',
      '/api/panel/icon/iconify/preview/mdi/home',
    ]) {
      const res = await app.request(path, { method: 'GET' }, env)
      const body = await res.text()
      expect(res.status).not.toBe(401)
      expect(body).not.toMatch(/"code"\s*:\s*1000/)
    }

    const check = await callApi(app, env, '/api/system/update/check', { body: {} })
    expect(check.json.code).toBe(1000)
  })

  test('resend hook does not call the network when it is unconfigured', async () => {
    const fetchMock = vi.fn()
    vi.stubGlobal('fetch', fetchMock)
    const result = await sendEmail(createTestEnv(), {
      to: 'a@example.com',
      subject: 'hi',
      text: 'body',
    })
    expect(result).toEqual({ sent: false, reason: 'unconfigured' })
    expect(fetchMock).not.toHaveBeenCalled()
    vi.unstubAllGlobals()
  })
})
