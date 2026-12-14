import { expect, test } from '@playwright/test'

import { E2E_EMAIL, ensureInvited, skipSetup } from './helpers'

test('the login page explains a refused sign-in', async ({ page }) => {
  await page.goto('/login?error=not_invited')
  await expect(page.getByRole('heading', { name: 'Your job search, running while you sleep.' })).toBeVisible()
  await expect(page.getByRole('alert')).toContainText("isn't invited yet")
  await expect(page.getByRole('link', { name: 'Start free with Google' })).toHaveAttribute(
    'href',
    /\/api\/v1\/auth\/login\?next=/,
  )
  await expect(page.getByText(/dev sign-in/i)).toHaveCount(0)
})

test('Google sign-in returns to the page that was asked for', async ({ page }) => {
  await ensureInvited(E2E_EMAIL)
  await skipSetup(page)
  await page.context().clearCookies()
  await page.goto('/history')
  await expect(page).toHaveURL(/\/login\?next=%2Fhistory/)
  await page.getByRole('link', { name: 'Start free with Google' }).click()
  // the stand-in Google's account picker
  await page.getByLabel('Email').fill(E2E_EMAIL)
  await page.getByRole('button', { name: 'Continue' }).click()
  await expect(page).toHaveURL(/\/history$/)
  await expect(page.getByRole('heading', { name: 'History', level: 1 })).toBeVisible()
})

test('a Google account that is not invited is turned away', async ({ page }) => {
  await page.context().clearCookies()
  await page.goto('/login')
  await page.getByRole('link', { name: 'Start free with Google' }).click()
  await page.getByLabel('Email').fill(`stranger-${Date.now()}@example.test`)
  await page.getByRole('button', { name: 'Continue' }).click()
  await expect(page).toHaveURL(/\/login\?error=not_invited/)
  await expect(page.getByRole('alert')).toContainText("isn't invited yet")
})
