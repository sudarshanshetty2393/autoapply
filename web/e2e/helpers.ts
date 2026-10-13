import { type APIRequestContext, expect, type Page, request } from '@playwright/test'

export const E2E_EMAIL = process.env.E2E_EMAIL || 'e2e-web@example.test'
/** In the backend's AUTH_ADMINEMAILS, so it always signs in as ADMIN; it invites the other test users. */
export const E2E_ADMIN_EMAIL = process.env.E2E_ADMIN_EMAIL || 'e2e-admin@example.test'

const baseURL = () => process.env.E2E_BASE_URL || 'http://localhost:5173'

/**
 * Signs in with Google as a browser would, against the stand-in Google (e2e/mock-google.mjs): the app's
 * /login sends us to its consent page, which we answer with `email`, and its callback sets the session
 * cookie. Returns the login page's error reason ("not_invited"…), or null when signed in.
 */
async function googleSignIn(req: APIRequestContext, email: string): Promise<string | null> {
  const hop = async (url: string) => {
    const res = await req.get(url, { maxRedirects: 0 })
    const location = res.headers()['location']
    if (res.status() !== 302 || !location)
      throw new Error(`sign-in stopped at ${url}: ${res.status()} ${await res.text()}`)
    return location
  }

  const google = new URL(await hop('/api/v1/auth/login'))
  google.searchParams.set('email', email)
  const callback = await hop(google.toString())
  const landing = new URL(await hop(callback), baseURL())

  return landing.searchParams.get('error')
}

/** Makes sure the email may sign in: an admin invites it (an existing invite is fine). */
export async function ensureInvited(email: string) {
  if (email === E2E_ADMIN_EMAIL) return
  const admin: APIRequestContext = await request.newContext({ baseURL: baseURL() })
  try {
    const refused = await googleSignIn(admin, E2E_ADMIN_EMAIL)
    if (refused) throw new Error(`admin sign-in refused: ${refused}`)
    const res = await admin.post('/api/v1/admin/invites', { data: { email, role: 'USER' } })
    if (!res.ok() && res.status() !== 409) throw new Error(`invite failed: ${res.status()} ${await res.text()}`)
  } finally {
    await admin.dispose()
  }
}

/** Signs in with (stand-in) Google, inviting the email first when needed. */
export async function signIn(page: Page, email = E2E_EMAIL, { goHome = true } = {}) {
  let refused = await googleSignIn(page.request, email)
  if (refused === 'not_invited') {
    await ensureInvited(email)
    refused = await googleSignIn(page.request, email)
  }
  if (refused) throw new Error(`sign-in refused: ${refused}`)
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
