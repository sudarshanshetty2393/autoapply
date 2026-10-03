import AxeBuilder from '@axe-core/playwright'
import { expect, test } from '@playwright/test'

import { devLogin } from './helpers'

test('a signed-in user sees the app shell', async ({ page }) => {
  await devLogin(page)
  await expect(page.getByRole('navigation', { name: 'Main' }).first()).toBeVisible()
})

test('the shell has no accessibility violations', async ({ page }) => {
  await devLogin(page)
  const results = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa']).analyze()
  expect(results.violations).toEqual([])
})
