import { Hono } from 'hono'
import type { AppVariables, Env } from './env'
import { api } from './http'
import { ensureInit } from './init'
import { registerRoutes } from './routes'

const SECURITY_HEADERS: Record<string, string> = {
  'X-Content-Type-Options': 'nosniff',
  'Referrer-Policy': 'strict-origin-when-cross-origin',
  'Permissions-Policy': 'camera=(), geolocation=(), microphone=()',
  'X-Frame-Options': 'SAMEORIGIN',
  'Cross-Origin-Opener-Policy': 'same-origin-allow-popups',
  'Cross-Origin-Resource-Policy': 'same-origin',
  'Content-Security-Policy': "frame-ancestors 'self'; object-src 'none'; base-uri 'self'",
}

export function createApp() {
  const app = new Hono<{ Bindings: Env, Variables: AppVariables }>()

  app.use('*', async (c, next) => {
    await next()
    for (const [name, value] of Object.entries(SECURITY_HEADERS)) {
      if (!c.res.headers.has(name))
        c.res.headers.set(name, value)
    }
  })

  app.use('/api/*', async (c, next) => {
    try {
      await ensureInit(c.env)
    }
    catch (error) {
      console.error('init failed', error)
      return api(c, 1200, 'Server error[Database error]')
    }
    await next()
  })

  registerRoutes(app)
  app.all('/api/*', c => api(c, -1, 'Not found'))
  app.all('*', async (c) => {
    if (c.env.ASSETS)
      return c.env.ASSETS.fetch(c.req.raw as never)
    return c.text('Not Found', 404)
  })

  app.onError((error, c) => {
    console.error(error)
    return api(c, -1, 'Server error')
  })

  return app
}
