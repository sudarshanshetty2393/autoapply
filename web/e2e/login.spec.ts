import { expect, test } from '@playwright/test'

import { E2E_EMAIL, ensureInvited, skipSetup } from './helpers'

test('the login page explains a refused sign-in', async ({ page }) => {
  await page.goto('/login?error=not_invited')
  await expect(page.getByRole('heading', { name: 'Your job search, running while you sleep.' })).toBeVisible()
  await expect(page.getByRole('alert')).toContainText("isn't invited yet")
  // the Google button is there only when the server has Google sign-in set up (not in CI)
  const config = await (await page.request.get('/api/v1/auth/config')).json()
  if (!config.googleEnabled) return
  await expect(page.getByRole('link', { name: 'Continue with Google' })).toHaveAttribute(
    'href',
    /\/api\/v1\/auth\/login\?next=/,
  )
})

test('dev sign-in returns to the page that was asked for', async ({ page }) => {
  await ensureInvited(E2E_EMAIL)
  await skipSetup(page)
  await page.context().clearCookies()
  await page.goto('/history')
  await expect(page).toHaveURL(/\/login\?next=%2Fhistory/)
  await page.getByRole('button', { name: 'Local dev sign-in' }).click()
  await page.getByLabel('Email').fill(E2E_EMAIL)
  await page.getByRole('button', { name: 'Sign in' }).click()
  await expect(page).toHaveURL(/\/history$/)
  await expect(page.getByRole('heading', { name: 'History', level: 1 })).toBeVisible()
})
