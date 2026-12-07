import type { Hono } from 'hono'
import { consumeCaptcha, newCaptchaAnswer, renderCaptchaSvg, storeCaptcha } from './captcha'
import type { AppVariables, Env, UserRow } from './env'
import { MODE1, MODE2, VERSION_CODE, VERSION_NAME } from './env'
import { asNumber, clientIp, errorByCode, errorCode, errorDatabase, errorMsg, errorParam, ok, okList, randomFrom, randomHex, readJson, runeLength, text, wantsEnglish } from './http'
import { publicMode, publicUserId, requireAdmin, requireLogin } from './middleware'
import { hashPassword, overBudgetMessage, verifyPassword } from './password'
import { clearLoginFailure, clearPasswordFailure, isLoginRateLimited, isPasswordRateLimited, recordLoginFailure, recordPasswordFailure } from './rateLimit'
import type { RateLimitKV } from './rateLimit'
import { registerFileRoutes } from './files'
import { registerIconRoutes } from './icons'
import { registerPanelRoutes } from './panel'
import { deleteSession, parseSessionValue, saveSession } from './session'
import { findUserById, findUserByToken, findUserByUsername, getSetting, upsertSetting } from './users'

type AppHono = Hono<{ Bindings: Env, Variables: AppVariables }>

function limitKv(env: Env): RateLimitKV {
  return {
    get: key => env.KV.get(key),
    put: (key, value, opts) => env.KV.put(key, value, opts),
    delete: key => env.KV.delete(key),
  }
}

function sessionKv(env: Env) {
  return {
    get: (key: string) => env.KV.get(key),
    put: (key: string, value: string) => env.KV.put(key, value),
    delete: (key: string) => env.KV.delete(key),
  }
}

function loginUserJson(user: UserRow, cToken: string) {
  return {
    id: user.id,
    createTime: user.created_at,
    updateTime: user.updated_at,
    DeletedAt: null,
    username: user.username,
    password: '',
    name: user.name,
    headImage: user.head_image,
    status: user.status,
    role: user.role,
    mail: user.mail,
    referralCode: '',
    token: cToken,
    userId: 0,
  }
}

async function ensureBToken(env: Env, user: UserRow) {
  if (user.token)
    return user.token
  for (let attempt = 0; attempt < 5; attempt++) {
    const candidate = randomFrom(MODE2, 32)
    const existing = await findUserByToken(env.DB, candidate)
    if (existing)
      continue
    const updated = await env.DB.prepare(
      `UPDATE user SET token = ?, updated_at = ? WHERE id = ? AND (token = '' OR token IS NULL)`,
    ).bind(candidate, new Date().toISOString(), user.id).run()
    if ((updated.meta?.changes ?? 0) > 0)
      return candidate
    const refreshed = await findUserById(env.DB, user.id)
    if (refreshed?.token)
      return refreshed.token
  }
  return ''
}

async function loginCaptchaEnabled(env: Env) {
  const raw = await getSetting(env.DB, 'system_application')
  if (!raw)
    return false
  try {
    const parsed = JSON.parse(raw) as { loginCaptcha?: boolean }
    return Boolean(parsed.loginCaptcha)
  }
  catch {
    return false
  }
}

function isValidHeadImage(raw: string) {
  const value = raw.trim()
  if (!value)
    return true
  if (value.length > 200)
    return false
  for (let i = 0; i < value.length; i++) {
    const code = value.charCodeAt(i)
    if (code <= 0x20 || code === 0x7F)
      return false
  }
  if (value.startsWith('/') && !value.startsWith('//') && !value.startsWith('/\\'))
    return true
  try {
    const url = new URL(value)
    return (url.protocol === 'http:' || url.protocol === 'https:') && url.host !== ''
  }
  catch {
    return false
  }
}

const SECURITY_NOTE = 'Online upgrade is disabled on Cloudflare Workers.'

export function registerRoutes(app: AppHono) {
  registerPanelRoutes(app)
  registerFileRoutes(app)
  registerIconRoutes(app)

  app.post('/api/login', async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const usernameRaw = text(body.username)
    const password = text(body.password)
    const vcode = text(body.vcode).trim()
    const verificationId = text(body.verificationId).trim()
    if (!usernameRaw.trim())
      return errorParam(c, 'Username is required')
    if (!password)
      return errorParam(c, 'Password is required')
    if (password.length > 64)
      return errorParam(c, 'Password length must be between 4 and 64 characters')
    if (vcode.length > 6)
      return errorParam(c, 'vcode is too long')
    if (verificationId.length > 64)
      return errorParam(c, 'verificationId is too long')

    if (await loginCaptchaEnabled(c.env)) {
      if (!verificationId || !vcode) {
        return errorCode(c, 1101, 'verification required', { verificationId: randomFrom(MODE1, 16) })
      }
      const passed = await consumeCaptcha(limitKv(c.env), verificationId, vcode)
      if (!passed)
        return errorCode(c, 1102, 'verification failed')
    }

    const username = usernameRaw.trim()
    const ip = clientIp(c)
    const now = Date.now()
    const kv = limitKv(c.env)
    if (await isLoginRateLimited(kv, ip, username, now))
      return errorMsg(c, '登录失败次数过多，请 15 分钟后再试')

    const user = await findUserByUsername(c.env.DB, username)
    if (!user) {
      await recordLoginFailure(kv, ip, username, now)
      return errorByCode(c, 1003)
    }
    const verified = await verifyPassword(user.password, password)
    if (verified.overBudget)
      return errorCode(c, 1008, overBudgetMessage(wantsEnglish(c)))
    if (!verified.matched) {
      await recordLoginFailure(kv, ip, username, now)
      return errorByCode(c, 1003)
    }
    if (user.status !== 1)
      return errorByCode(c, 1004)

    await clearLoginFailure(kv, ip, username)
    if (verified.needsUpgrade) {
      const upgraded = await hashPassword(password)
      await c.env.DB.prepare('UPDATE user SET password = ?, updated_at = ? WHERE id = ?').bind(upgraded, new Date().toISOString(), user.id).run()
    }

    const bToken = await ensureBToken(c.env, user)
    if (!bToken)
      return errorMsg(c, '登录失败，请稍后重试')
    const cToken = randomHex(32)
    await saveSession(sessionKv(c.env), cToken, bToken, now, c.env.SESSION_SECRET)
    return ok(c, loginUserJson({ ...user, token: bToken }, cToken))
  })

  app.post('/api/logout', requireLogin, async (c) => {
    await deleteSession(sessionKv(c.env), c.get('cToken'))
    return ok(c)
  })

  app.get('/api/captcha/getImageByCaptchaId/:id/:w/:h', async (c) => {
    const id = c.req.param('id').trim()
    if (!id || id.length > 64)
      return errorParam(c, 'invalid captcha id')
    const width = Number(c.req.param('w'))
    const height = Number(c.req.param('h'))
    const answer = newCaptchaAnswer()
    await storeCaptcha(limitKv(c.env), id, answer)
    const svg = renderCaptchaSvg(answer, width, height)
    return c.body(svg, 200, {
      'content-type': 'image/svg+xml; charset=utf-8',
      'cache-control': 'no-store',
    })
  })

  app.post('/api/user/getInfo', requireLogin, async (c) => {
    const user = c.get('user')
    const reminder = await getSetting(c.env.DB, 'cf_default_password')
    return ok(c, {
      userId: user.id,
      id: user.id,
      headImage: user.head_image,
      name: user.name,
      role: user.role,
      passwordChangeRequired: reminder === '1',
    })
  })

  app.post('/api/user/getAuthInfo', publicMode, async (c) => {
    const user = c.get('user')
    const visitMode = c.get('visitMode') ?? 0
    if (visitMode === 1) {
      return ok(c, {
        user: {
          headImage: user.head_image,
          name: user.name,
          password: '',
          token: '',
        },
        visitMode,
      })
    }
    return ok(c, {
      user: {
        id: user.id,
        headImage: user.head_image,
        name: user.name,
        role: user.role,
        username: user.username,
        password: '',
        token: '',
      },
      visitMode,
    })
  })

  app.post('/api/user/updateInfo', requireLogin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const name = text(body.name).trim()
    const headImage = text(body.headImage).trim()
    if (runeLength(name) < 3 || runeLength(name) > 15)
      return errorParam(c, 'name length must be between 3 and 15 characters')
    if (!isValidHeadImage(headImage))
      return errorParam(c, 'Invalid headImage URL')
    const user = c.get('user')
    await c.env.DB.prepare(
      'UPDATE user SET name = ?, head_image = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL',
    ).bind(name, headImage, new Date().toISOString(), user.id).run()
    return ok(c)
  })

  app.post('/api/user/updatePassword', requireLogin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const oldPassword = text(body.oldPassword)
    const newPassword = text(body.newPassword)
    if (runeLength(newPassword) < 4 || newPassword.length > 64)
      return errorParam(c, 'The new password length must be between 4 and 64 characters')
    const sessionUser = c.get('user')
    const now = Date.now()
    const kv = limitKv(c.env)
    if (await isPasswordRateLimited(kv, sessionUser.id, now))
      return errorMsg(c, '密码校验失败次数过多，请 15 分钟后再试')
    const user = await findUserById(c.env.DB, sessionUser.id)
    if (!user)
      return errorParam(c, 'user query failed')
    const verified = await verifyPassword(user.password, oldPassword)
    if (verified.overBudget)
      return errorCode(c, 1008, overBudgetMessage(wantsEnglish(c)))
    if (!verified.matched) {
      await recordPasswordFailure(kv, user.id, now)
      return errorByCode(c, 1007)
    }
    await clearPasswordFailure(kv, user.id)
    const hashed = await hashPassword(newPassword)
    await c.env.DB.prepare(
      `UPDATE user SET password = ?, token = '', updated_at = ? WHERE id = ?`,
    ).bind(hashed, new Date().toISOString(), user.id).run()
    await deleteSession(sessionKv(c.env), c.get('cToken'))
    await upsertSetting(c.env.DB, 'cf_default_password', '0')
    return ok(c)
  })

  app.post('/api/user/getReferralCode', requireLogin, async (c) => {
    const current = await findUserById(c.env.DB, c.get('user').id)
    if (!current)
      return errorDatabase(c)
    let code = current.referral_code
    if (!code) {
      let generated = ''
      for (let attempt = 0; attempt < 20; attempt++) {
        const candidate = randomFrom(MODE2, 8)
        const clash = await c.env.DB.prepare(
          'SELECT id FROM user WHERE referral_code = ? AND deleted_at IS NULL LIMIT 1',
        ).bind(candidate).first<{ id: number }>()
        if (clash)
          continue
        await c.env.DB.prepare(
          'UPDATE user SET referral_code = ?, updated_at = ? WHERE id = ?',
        ).bind(candidate, new Date().toISOString(), current.id).run()
        generated = candidate
        break
      }
      if (!generated)
        return errorMsg(c, 'failed to generate referral code')
      code = generated
    }
    return ok(c, { referralCode: code })
  })

  app.get('/api/openness/loginConfig', async (c) => {
    const raw = await getSetting(c.env.DB, 'system_application')
    let loginCaptcha = false
    let emailSuffix = ''
    let openRegister = false
    if (raw) {
      try {
        const parsed = JSON.parse(raw) as { loginCaptcha?: boolean, emailSuffix?: string, openRegister?: boolean }
        loginCaptcha = Boolean(parsed.loginCaptcha)
        emailSuffix = text(parsed.emailSuffix)
        openRegister = Boolean(parsed.openRegister)
      }
      catch {
        loginCaptcha = false
      }
    }
    const userId = await publicUserId(c.env.DB)
    let publicVisitEnabled = false
    if (userId) {
      const user = await findUserById(c.env.DB, userId)
      publicVisitEnabled = Boolean(user && user.status === 1)
    }
    return ok(c, {
      loginCaptcha,
      register: { emailSuffix, openRegister },
      publicVisitEnabled,
      loginAppearance: await loadLoginAppearance(c.env),
    })
  })

  app.get('/api/openness/getDisclaimer', async (c) => {
    return ok(c, (await getSetting(c.env.DB, 'disclaimer')) ?? '')
  })

  app.get('/api/openness/getAboutDescription', async (c) => {
    return ok(c, (await getSetting(c.env.DB, 'web_about_description')) ?? '')
  })

  app.post('/api/about', async (c) => {
    return ok(c, {
      appName: 'AnGe-Panel',
      versionName: VERSION_NAME,
      versionCode: VERSION_CODE,
      runtimeEnv: 'cloudflare-workers',
      osRelease: 'Cloudflare Workers',
      goArch: '',
      archLabel: '',
      canSelfUpdate: false,
    })
  })

  app.post('/api/system/update/check', requireLogin, async (c) => {
    try {
      const latest = await fetchLatestRelease()
      const current = VERSION_NAME
      return ok(c, {
        currentVersion: current,
        latestVersion: latest.version,
        hasUpdate: compareVersions(current, latest.version) < 0,
        canSelfUpdate: false,
        runtimeEnv: 'cloudflare-workers',
        releaseNotes: latest.notes,
        releaseUrl: latest.url,
        publishedAt: latest.publishedAt,
        assetName: '',
        assetSize: 0,
      })
    }
    catch {
      return errorMsg(c, wantsEnglish(c)
        ? 'Failed to check for updates. Please verify network connectivity and try again.'
        : '检查更新失败，无法获取最新版本信息，请稍后重试')
    }
  })

  app.post('/api/system/update/apply', requireLogin, requireAdmin, async (c) => {
    return errorMsg(c, wantsEnglish(c)
      ? SECURITY_NOTE
      : 'Cloudflare Workers 不支持在线升级。')
  })

  app.post('/api/system/extension/latest', requireLogin, async (c) => {
    return ok(c, {
      tagName: '',
      version: '',
      assetName: 'ange-panel-extension.zip',
      assetSize: 0,
      downloadUrl: 'https://github.com/liandu2024/AnGe-Panel/releases/latest/download/ange-panel-extension.zip',
      releaseUrl: 'https://github.com/liandu2024/AnGe-Panel/releases',
      publishedAt: '',
      source: 'fallback',
    })
  })

  app.post('/api/panel/users/create', requireLogin, requireAdmin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const username = text(body.username).trim()
    const password = text(body.password)
    if (runeLength(username) < 4)
      return errorParam(c, 'The account must be no less than 4 characters long')
    if (runeLength(password) < 4 || password.length > 64)
      return errorParam(c, 'Password length must be between 4 and 64 characters')
    let role = asNumber(body.role)
    if (role !== 1 && role !== 2)
      role = 2
    const clash = await findUserByUsername(c.env.DB, username)
    if (clash)
      return errorMsg(c, '该账号已存在')
    await c.env.DB.prepare('DELETE FROM user WHERE username = ? AND deleted_at IS NOT NULL').bind(username).run()
    const now = new Date().toISOString()
    const hashed = await hashPassword(password)
    const inserted = await c.env.DB.prepare(
      `INSERT INTO user (created_at, updated_at, username, password, name, head_image, status, role, mail, referral_code, token)
       VALUES (?, ?, ?, ?, ?, ?, 1, ?, ?, '', '')`,
    ).bind(now, now, username, hashed, text(body.name), text(body.headImage).trim(), role, text(body.mail)).run()
    return ok(c, { userId: inserted.meta?.last_row_id ?? 0 })
  })

  app.post('/api/panel/users/getList', requireLogin, requireAdmin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    let page = asNumber(body.page)
    let limit = asNumber(body.limit)
    if (page < 1)
      page = 1
    if (limit <= 0)
      limit = 10
    else if (limit > 200)
      limit = 200
    const keyword = text(body.keyword).trim()
    const where = ['deleted_at IS NULL']
    const params: unknown[] = []
    if (keyword) {
      where.push('(name LIKE ? OR username LIKE ?)')
      params.push(`%${keyword}%`, `%${keyword}%`)
    }
    const clause = where.join(' AND ')
    const countRow = await c.env.DB.prepare(`SELECT COUNT(*) AS n FROM user WHERE ${clause}`).bind(...params).first<{ n: number }>()
    const rows = await c.env.DB.prepare(
      `SELECT id, created_at, updated_at, username, name, head_image, status, role, mail, referral_code
       FROM user WHERE ${clause} ORDER BY id ASC LIMIT ? OFFSET ?`,
    ).bind(...params, limit, (page - 1) * limit).all<Record<string, unknown>>()
    const list = (rows.results ?? []).map(row => ({
      id: asNumber(row.id),
      createTime: String(row.created_at ?? ''),
      updateTime: String(row.updated_at ?? ''),
      username: String(row.username ?? ''),
      password: '',
      name: String(row.name ?? ''),
      headImage: String(row.head_image ?? ''),
      status: asNumber(row.status),
      role: asNumber(row.role),
      mail: String(row.mail ?? ''),
      referralCode: String(row.referral_code ?? ''),
      token: '',
      userId: 0,
    }))
    return okList(c, list, asNumber(countRow?.n))
  })

  app.post('/api/panel/users/update', requireLogin, requireAdmin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const id = asNumber(body.id)
    const username = text(body.username).trim()
    if (runeLength(username) < 4)
      return errorParam(c, 'The account must be no less than 4 characters long')
    const role = asNumber(body.role)
    if (role !== 1 && role !== 2)
      return errorParam(c, 'Invalid role')
    const current = await findUserById(c.env.DB, id)
    if (!current)
      return errorByCode(c, -1)
    const clash = await c.env.DB.prepare(
      'SELECT id FROM user WHERE username = ? AND id != ? AND deleted_at IS NULL LIMIT 1',
    ).bind(username, id).first<{ id: number }>()
    if (clash)
      return errorMsg(c, '该账号已存在')
    if (current.role === 1 && role !== 1) {
      const others = await c.env.DB.prepare(
        'SELECT COUNT(*) AS n FROM user WHERE role = 1 AND status = 1 AND id != ? AND deleted_at IS NULL',
      ).bind(id).first<{ n: number }>()
      if (asNumber(others?.n) === 0)
        return errorMsg(c, 'At least one administrator must be retained')
    }
    await c.env.DB.prepare('DELETE FROM user WHERE username = ? AND deleted_at IS NOT NULL AND id != ?').bind(username, id).run()
    const password = text(body.password)
    const now = new Date().toISOString()
    if (password && password !== '-') {
      if (runeLength(password) < 4 || password.length > 64)
        return errorParam(c, 'Password length must be between 4 and 64 characters')
      const hashed = await hashPassword(password)
      await c.env.DB.prepare(
        `UPDATE user SET username = ?, name = ?, mail = ?, role = ?, password = ?, token = '', updated_at = ? WHERE id = ?`,
      ).bind(username, text(body.name), text(body.mail), role, hashed, now, id).run()
    }
    else {
      await c.env.DB.prepare(
        `UPDATE user SET username = ?, name = ?, mail = ?, role = ?, token = '', updated_at = ? WHERE id = ?`,
      ).bind(username, text(body.name), text(body.mail), role, now, id).run()
    }
    const updated = await findUserById(c.env.DB, id)
    return ok(c, {
      id,
      username,
      name: text(body.name),
      mail: text(body.mail),
      role,
      headImage: updated?.head_image ?? '',
      status: updated?.status ?? current.status,
      password: '',
      token: '',
    })
  })

  app.post('/api/panel/users/deletes', requireLogin, requireAdmin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const userIds = Array.isArray(body.userIds) ? body.userIds.map(asNumber).filter(id => id > 0) : []
    if (userIds.length === 0)
      return ok(c)
    if (userIds.length > 40)
      return errorMsg(c, '单次最多删除 40 个账号，请分批操作')
    const admins = await c.env.DB.prepare(
      'SELECT id FROM user WHERE role = 1 AND status = 1 AND deleted_at IS NULL',
    ).all<{ id: number }>()
    const adminIds = new Set((admins.results ?? []).map(row => asNumber(row.id)))
    const removing = new Set(userIds)
    let remaining = 0
    for (const id of adminIds) {
      if (!removing.has(id))
        remaining++
    }
    if (remaining === 0)
      return errorByCode(c, 1201)
    const now = new Date().toISOString()
    const statements = userIds.flatMap(id => [
      c.env.DB.prepare('UPDATE item_icon SET deleted_at = ? WHERE user_id = ? AND deleted_at IS NULL').bind(now, id),
      c.env.DB.prepare('UPDATE item_icon_group SET deleted_at = ? WHERE user_id = ? AND deleted_at IS NULL').bind(now, id),
      c.env.DB.prepare('UPDATE module_config SET deleted_at = ? WHERE user_id = ? AND deleted_at IS NULL').bind(now, id),
      c.env.DB.prepare('DELETE FROM user_config WHERE user_id = ?').bind(id),
      c.env.DB.prepare('UPDATE file SET deleted_at = ? WHERE user_id = ? AND deleted_at IS NULL').bind(now, id),
      c.env.DB.prepare('DELETE FROM user WHERE id = ?').bind(id),
    ])
    await c.env.DB.batch(statements)
    return ok(c)
  })

  app.post('/api/panel/users/getPublicVisitUser', requireLogin, requireAdmin, async (c) => {
    const userId = await publicUserId(c.env.DB)
    if (!userId)
      return errorByCode(c, -1)
    const user = await findUserById(c.env.DB, userId)
    if (!user)
      return errorByCode(c, -1)
    return ok(c, {
      id: user.id,
      username: user.username,
      name: user.name,
      headImage: user.head_image,
      status: user.status,
      role: user.role,
      mail: user.mail,
      referralCode: user.referral_code,
      password: '',
      token: '',
    })
  })

  app.post('/api/panel/users/setPublicVisitUser', requireLogin, requireAdmin, async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    if (body.userId == null) {
      await upsertSetting(c.env.DB, 'panel_public_user_id', 'null')
      return ok(c)
    }
    const userId = asNumber(body.userId)
    const user = await findUserById(c.env.DB, userId)
    if (!user)
      return errorByCode(c, -1)
    await upsertSetting(c.env.DB, 'panel_public_user_id', JSON.stringify(userId))
    return ok(c)
  })

  app.post('/api/notice/getListByDisplayType', async (c) => {
    const body = await readJson(c)
    if (!body)
      return errorParam(c, 'invalid JSON')
    const displayType = Array.isArray(body.displayType)
      ? body.displayType.map(asNumber).filter(value => Number.isInteger(value))
      : []
    if (displayType.length === 0)
      return okList(c, [], 0)
    let loggedIn = false
    const cToken = c.req.header('token')?.trim() ?? ''
    if (cToken) {
      const raw = await c.env.KV.get(`session:${cToken}`)
      if (raw) {
        const parsed = parseSessionValue(raw)
        if (parsed.valid && parsed.bToken) {
          const sessionUser = await findUserByToken(c.env.DB, parsed.bToken)
          loggedIn = Boolean(sessionUser && sessionUser.status === 1)
        }
      }
    }
    const marks = displayType.map(() => '?').join(', ')
    const guest = loggedIn ? '' : ' AND IFNULL(is_login, 0) != 1'
    const rows = await c.env.DB.prepare(
      `SELECT id, created_at, updated_at, title, content, display_type, one_read, url, is_login, user_id
       FROM notice WHERE deleted_at IS NULL AND display_type IN (${marks})${guest}`,
    ).bind(...displayType).all<Record<string, unknown>>()
    const list = (rows.results ?? []).map(row => ({
      id: asNumber(row.id),
      createTime: String(row.created_at ?? ''),
      updateTime: String(row.updated_at ?? ''),
      title: String(row.title ?? ''),
      content: String(row.content ?? ''),
      displayType: asNumber(row.display_type),
      oneRead: asNumber(row.one_read),
      url: String(row.url ?? ''),
      isLogin: asNumber(row.is_login),
      userId: asNumber(row.user_id),
    }))
    return okList(c, list, list.length)
  })

}

async function loadLoginAppearance(env: Env) {
  const appearance = {
    cleanCanvasMode: false,
    backgroundImageSrc: '',
    backgroundBlur: 20,
    backgroundMaskNumber: 0.1,
    backgroundMaskLight: 0.1,
    backgroundMaskDark: 0.6,
    globalRadiusEnabled: true,
    globalRadiusPx: 16,
    controlBgOpacity: 35,
  }
  const admins = await env.DB.prepare(
    'SELECT id FROM user WHERE role = 1 AND status = 1 AND deleted_at IS NULL ORDER BY id ASC',
  ).all<{ id: number }>()
  for (const admin of admins.results ?? []) {
    const cfg = await env.DB.prepare(
      'SELECT panel_json FROM user_config WHERE user_id = ? LIMIT 1',
    ).bind(admin.id).first<{ panel_json: string }>()
    if (!cfg?.panel_json?.trim())
      continue
    try {
      const panel = JSON.parse(cfg.panel_json) as Record<string, unknown>
      if (typeof panel.cleanCanvasMode === 'boolean')
        appearance.cleanCanvasMode = panel.cleanCanvasMode
      if (typeof panel.backgroundImageSrc === 'string')
        appearance.backgroundImageSrc = sanitizeLoginImage(panel.backgroundImageSrc)
      appearance.backgroundBlur = clamp(asNumber(panel.backgroundBlur ?? appearance.backgroundBlur), 0, 40)
      appearance.backgroundMaskNumber = clamp(asNumber(panel.backgroundMaskNumber ?? appearance.backgroundMaskNumber), 0, 0.9)
      appearance.backgroundMaskLight = clamp(asNumber(panel.backgroundMaskLight ?? appearance.backgroundMaskLight), 0, 0.9)
      appearance.backgroundMaskDark = clamp(asNumber(panel.backgroundMaskDark ?? appearance.backgroundMaskDark), 0, 0.9)
      if (typeof panel.globalRadiusEnabled === 'boolean')
        appearance.globalRadiusEnabled = panel.globalRadiusEnabled
      appearance.globalRadiusPx = Math.round(clamp(asNumber(panel.globalRadiusPx ?? appearance.globalRadiusPx), 0, 30))
      appearance.controlBgOpacity = Math.round(clamp(asNumber(panel.controlBgOpacity ?? appearance.controlBgOpacity), 0, 100))
    }
    catch {
      return appearance
    }
    break
  }
  return appearance
}

function clamp(value: number, min: number, max: number) {
  if (!Number.isFinite(value))
    return min
  return Math.min(max, Math.max(min, value))
}

function sanitizeLoginImage(raw: string) {
  const value = raw.trim()
  if (!value)
    return ''
  for (let i = 0; i < value.length; i++) {
    const ch = value[i]
    if (value.charCodeAt(i) <= 0x20 || value.charCodeAt(i) === 0x7F || ch === '(' || ch === ')' || ch === '\'' || ch === '"' || ch === '\\' || ch === ';')
      return ''
  }
  if (value.startsWith('/') && !value.startsWith('//') && !value.startsWith('/\\'))
    return value
  try {
    const url = new URL(value)
    if ((url.protocol === 'http:' || url.protocol === 'https:') && url.host)
      return value
  }
  catch {
    return ''
  }
  return ''
}

async function fetchLatestRelease() {
  const response = await fetch('https://api.github.com/repos/liandu2024/AnGe-Panel/releases/latest', {
    headers: {
      'Accept': 'application/vnd.github+json',
      'User-Agent': `AnGe-Panel/${VERSION_NAME}`,
    },
    signal: AbortSignal.timeout(8000),
  })
  if (!response.ok)
    throw new Error(`update API HTTP ${response.status}`)
  const payload = await response.json() as { tag_name?: string, body?: string, html_url?: string, published_at?: string, draft?: boolean, prerelease?: boolean }
  if (payload.draft || payload.prerelease)
    throw new Error('latest release is a draft or prerelease')
  const version = String(payload.tag_name ?? '').trim().replace(/^[vV]/, '')
  if (!version)
    throw new Error('latest release version is empty')
  return {
    version,
    notes: String(payload.body ?? '').trim(),
    url: String(payload.html_url ?? ''),
    publishedAt: String(payload.published_at ?? ''),
  }
}

function compareVersions(a: string, b: string) {
  const pa = a.split('.').map(part => Number.parseInt(part, 10) || 0)
  const pb = b.split('.').map(part => Number.parseInt(part, 10) || 0)
  const length = Math.max(pa.length, pb.length)
  for (let i = 0; i < length; i++) {
    const da = pa[i] ?? 0
    const db = pb[i] ?? 0
    if (da < db)
      return -1
    if (da > db)
      return 1
  }
  return 0
}
