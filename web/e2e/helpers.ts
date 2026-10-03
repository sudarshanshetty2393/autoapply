import { type APIRequestContext, expect, type Page, request } from '@playwright/test'

export const E2E_EMAIL = process.env.E2E_EMAIL || 'e2e-web@example.test'
/** Becomes ADMIN on first login (the backend's AUTH_BOOTSTRAPADMINEMAIL), and invites the other test users. */
export const E2E_ADMIN_EMAIL = process.env.E2E_ADMIN_EMAIL || 'e2e-admin@example.test'

const baseURL = () => process.env.E2E_BASE_URL || 'http://localhost:5173'

/** Makes sure the email may sign in: an admin invites it (an existing invite is fine). */
export async function ensureInvited(email: string) {
  if (email === E2E_ADMIN_EMAIL) return
  const admin: APIRequestContext = await request.newContext({ baseURL: baseURL() })
  try {
    const login = await admin.post('/api/v1/auth/dev-login', { data: { email: E2E_ADMIN_EMAIL } })
    if (!login.ok()) throw new Error(`admin dev login failed: ${login.status()} ${await login.text()}`)
    const res = await admin.post('/api/v1/admin/invites', { data: { email, role: 'USER' } })
    if (!res.ok() && res.status() !== 409) throw new Error(`invite failed: ${res.status()} ${await res.text()}`)
  } finally {
    await admin.dispose()
  }
}

/** Signs in through the local-only dev login (needs ENV=local and AUTH_DEVLOGIN=true). */
export async function devLogin(page: Page, email = E2E_EMAIL, { goHome = true } = {}) {
  let res = await page.request.post('/api/v1/auth/dev-login', { data: { email } })
  if (res.status() === 403) {
    await ensureInvited(email)
    res = await page.request.post('/api/v1/auth/dev-login', { data: { email } })
  }
  if (!res.ok()) throw new Error(`dev login failed: ${res.status()} ${await res.text()}`)
  if (goHome) await page.goto('/')
}

/** Lets a user who hasn't finished setup into the app ("Finish later"), for this tab. */
export async function skipSetup(page: Page) {
  await page.addInitScript(() => sessionStorage.setItem('aa-onboarding-later', '1'))
}

/** Waits until the page has drawn its heading and no skeletons are left. */
export async function settled(page: Page) {
  await expect(page.locator('h1').first()).toBeVisible({ timeout: 20_000 })
  await expect(page.locator('.animate-shimmer')).toHaveCount(0, { timeout: 20_000 })
}

/** A small one-page PDF whose lines pdftotext can read (same layout as the backend's testutil.MakePDF). */
export function makePdf(lines: string[]) {
  const esc = (s: string) => s.replace(/[\\()]/g, (c) => `\\${c}`)
  const content = `BT /F1 12 Tf 72 720 Td 16 TL\n${lines.map((l) => `(${esc(l)}) Tj T*\n`).join('')}ET\n`
  const objects = [
    '<< /Type /Catalog /Pages 2 0 R >>',
    '<< /Type /Pages /Kids [3 0 R] /Count 1 >>',
    '<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>',
    `<< /Length ${content.length} >>\nstream\n${content}endstream`,
    '<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>',
  ]
  let out = '%PDF-1.4\n'
  const offsets: number[] = []
  objects.forEach((o, i) => {
    offsets.push(out.length)
    out += `${i + 1} 0 obj\n${o}\nendobj\n`
  })
  const xref = out.length
  out += `xref\n0 ${objects.length + 1}\n0000000000 65535 f \n`
  out += offsets.map((o) => `${String(o).padStart(10, '0')} 00000 n \n`).join('')
  out += `trailer\n<< /Size ${objects.length + 1} /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF\n`
  return Buffer.from(out, 'latin1')
}
