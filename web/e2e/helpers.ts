import type { Page } from '@playwright/test'

export const E2E_EMAIL = process.env.E2E_EMAIL || 'e2e-web@example.test'

/** Signs in through the local-only dev login (needs ENV=local and AUTH_DEVLOGIN=true). */
export async function devLogin(page: Page, email = E2E_EMAIL) {
  const res = await page.request.post('/api/v1/auth/dev-login', { data: { email } })
  if (!res.ok()) throw new Error(`dev login failed: ${res.status()} ${await res.text()}`)
  await page.goto('/')
}
