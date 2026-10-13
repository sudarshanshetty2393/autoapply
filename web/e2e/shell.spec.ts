import { expect, test } from '@playwright/test'

import { signIn, skipSetup } from './helpers'

test('a signed-in user sees the app shell', async ({ page }) => {
  await skipSetup(page)
  await signIn(page)
  await expect(page.getByRole('navigation', { name: 'Main' }).first()).toBeVisible()
})
