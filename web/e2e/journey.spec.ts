import { expect, test } from '@playwright/test'

import { signIn, makePdf } from './helpers'

// A brand-new user from first sign-in to the dashboard: profile, resume (upload, confirm, skills read by the
// worker), search, alerts, then around the app with the command menu and g-keys. Needs the API and the worker.
test('a new user sets up and reaches the dashboard', async ({ page, isMobile }) => {
  test.skip(isMobile, 'one run is enough; the phone project covers layout in the other specs')
  test.setTimeout(180_000)

  const email = `e2e-journey-${Date.now()}@example.test`
  await signIn(page, email)
  await expect(page).toHaveURL(/\/welcome/)

  // 1. profile
  await page.getByLabel('Full name').fill('Asha Rao')
  await page.getByLabel('Phone').fill('9876543210')
  await page.getByRole('button', { name: 'Save and continue', exact: true }).click()

  // 2. resume: upload, confirm, then the worker reads the skills out of the PDF
  await page.getByLabel('Choose a PDF file').setInputFiles({
    name: 'asha-rao.pdf',
    mimeType: 'application/pdf',
    buffer: makePdf(['Asha Rao, Backend Engineer', 'Go, Kafka, PostgreSQL, Docker, Kubernetes, Redis']),
  })
  await page.getByRole('button', { name: 'Upload', exact: true }).click()
  await page.getByRole('button', { name: 'Confirm resume', exact: true }).click()
  const confirmSkills = page.getByRole('button', { name: /^Confirm \d+ skills/ })
  await expect(confirmSkills).toBeVisible({ timeout: 90_000 })
  await expect(page.getByRole('button', { name: 'Kafka', pressed: true })).toBeVisible()
  await confirmSkills.click()

  // 3. search (server defaults are fine)
  await page.getByRole('button', { name: 'Save and continue', exact: true }).click()

  // 4. alerts: skip
  await page.getByRole('button', { name: /Skip for now|Continue/ }).click()

  // 5. ready: everything ticked; go to the dashboard without starting
  await page.getByRole('button', { name: 'Go to the dashboard', exact: true }).click()
  await expect(page).toHaveURL(/\/$/)
  await expect(page.getByRole('heading', { level: 1 })).toContainText(/Good (morning|afternoon|evening)/)
  // the bot is off by default: nothing of it shows, its place is marked as coming soon
  await expect(page.getByText('Ready for review')).toBeVisible()
  await expect(page.getByText(/Dry run|Master switch|apply queue/)).toHaveCount(0)

  // around the app: the command menu, then g-keys
  await page.keyboard.press('ControlOrMeta+k')
  await page.getByPlaceholder('Go to a page, run an action, find a company…').fill('history')
  await page.keyboard.press('Enter')
  await expect(page).toHaveURL(/\/history/)
  await expect(page.getByRole('heading', { name: 'History', level: 1 })).toBeVisible()

  await page.keyboard.press('g')
  await page.keyboard.press('r')
  await expect(page).toHaveURL(/\/resumes/)
  await expect(page.getByText('asha rao').first()).toBeVisible()
})
