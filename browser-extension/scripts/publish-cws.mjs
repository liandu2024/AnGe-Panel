import { readFileSync, existsSync } from 'node:fs'
import { resolve, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = dirname(fileURLToPath(import.meta.url))
const defaultZipPath = resolve(__dirname, '..', '..', 'public', 'ange-panel-extension.zip')

const extensionId = (process.env.CWS_EXTENSION_ID || 'bkhlfjcacmhiiodgmjibkmfomnamlmff').trim()
const clientId = (process.env.CWS_CLIENT_ID || '').trim()
const clientSecret = (process.env.CWS_CLIENT_SECRET || '').trim()
const refreshToken = (process.env.CWS_REFRESH_TOKEN || '').trim()
const zipPath = (process.env.CWS_ZIP_PATH || defaultZipPath).trim()
const publishTarget = (process.env.CWS_PUBLISH_TARGET || 'default').trim()

if (!clientId || !clientSecret || !refreshToken) {
  console.log('[CWS Publish] Skipped: CWS_CLIENT_ID / CWS_CLIENT_SECRET / CWS_REFRESH_TOKEN not configured.')
  process.exit(0)
}

if (!existsSync(zipPath)) {
  console.error(`[CWS Publish] Zip package not found: ${zipPath}`)
  process.exit(1)
}

async function getAccessToken() {
  const body = new URLSearchParams({
    client_id: clientId,
    client_secret: clientSecret,
    refresh_token: refreshToken,
    grant_type: 'refresh_token',
  })

  const res = await fetch('https://oauth2.googleapis.com/token', {
    method: 'POST',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
    body,
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok || !data.access_token) {
    throw new Error(`OAuth token exchange failed (${res.status}): ${JSON.stringify(data)}`)
  }
  return data.access_token
}

async function uploadPackage(accessToken) {
  const zipBuffer = readFileSync(zipPath)
  const url = `https://www.googleapis.com/upload/chromewebstore/v1.1/items/${encodeURIComponent(extensionId)}`
  const res = await fetch(url, {
    method: 'PUT',
    headers: {
      'Authorization': `Bearer ${accessToken}`,
      'x-goog-api-version': '2',
      'Content-Type': 'application/zip',
    },
    body: zipBuffer,
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok || data.uploadState === 'FAILURE') {
    throw new Error(`Upload failed (${res.status}): ${JSON.stringify(data)}`)
  }
  console.log('[CWS Publish] Upload result:', JSON.stringify(data))
  return data
}

async function publishItem(accessToken) {
  const url = `https://www.googleapis.com/chromewebstore/v1.1/items/${encodeURIComponent(extensionId)}/publish?publishTarget=${encodeURIComponent(publishTarget)}`
  const res = await fetch(url, {
    method: 'POST',
    headers: {
      'Authorization': `Bearer ${accessToken}`,
      'x-goog-api-version': '2',
      'Content-Length': '0',
    },
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    throw new Error(`Publish failed (${res.status}): ${JSON.stringify(data)}`)
  }
  console.log('[CWS Publish] Publish result:', JSON.stringify(data))
  return data
}

async function main() {
  console.log(`[CWS Publish] Starting automated upload & publish for item ${extensionId}...`)
  const token = await getAccessToken()
  await uploadPackage(token)
  await publishItem(token)
  console.log(`[CWS Publish] Submitted to Chrome Web Store review successfully: https://chromewebstore.google.com/detail/${extensionId}`)
}

main().catch((err) => {
  console.error('[CWS Publish] Error:', err)
  process.exit(1)
})
