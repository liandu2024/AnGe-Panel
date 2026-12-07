import { createApp } from './app'
import type { Env } from './env'
import { sendEmail } from './mail'

const app = createApp()

export default {
  fetch(request: Request, env: Env, ctx: ExecutionContext) {
    return app.fetch(request, env, ctx)
  },
  // Reserved Resend hook. fetch() never calls it; a later stage can.
  // When RESEND_API_KEY or RESEND_FROM is unset, sendEmail returns unconfigured and does not fetch.
  sendEmail,
}

export { createApp, sendEmail }
