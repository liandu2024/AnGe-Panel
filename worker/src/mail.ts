import type { Env } from './env'

export interface OutboundEmail {
  to: string
  subject: string
  text: string
}

export async function sendEmail(env: Env, message: OutboundEmail): Promise<{ sent: boolean, reason?: string }> {
  const apiKey = env.RESEND_API_KEY?.trim() ?? ''
  const from = env.RESEND_FROM?.trim() ?? ''
  if (!apiKey || !from)
    return { sent: false, reason: 'unconfigured' }

  const response = await fetch('https://api.resend.com/emails', {
    method: 'POST',
    headers: {
      'Authorization': `Bearer ${apiKey}`,
      'content-type': 'application/json',
    },
    body: JSON.stringify({
      from,
      to: [message.to],
      subject: message.subject,
      text: message.text,
    }),
  })
  if (!response.ok)
    return { sent: false, reason: 'send failed' }
  return { sent: true }
}
