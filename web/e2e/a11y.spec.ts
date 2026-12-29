import AxeBuilder from '@axe-core/playwright'
import { expect, type Page, test } from '@playwright/test'

import { signIn, E2E_ADMIN_EMAIL, settled, skipSetup } from './helpers'

// Every page, in both themes, checked against WCAG 2.1 A and AA. The admin user sees every page (Admin too).
const PAGES = [
  '/',
  '/jobs',
  '/jobs?view=all',
  '/jobs?view=following',
  '/jobs?check=true',
  '/matches',
  '/manual',
  '/questions',
  '/history',
  '/resumes',
  '/writer',
  '/profile',
  '/profile?tab=answers',
  '/profile?tab=skills',
  '/search',
  '/companies',
  '/plans',
  '/plans?for=EXTENSION',
  '/settings',
  '/settings?tab=alerts',
  '/settings?tab=extension',
  '/settings?tab=salary',
  '/settings?tab=account',
  '/admin',
  '/admin?tab=payments',
  '/admin?tab=coupons',
  '/about',
  '/contact',
  '/refunds',
  '/terms',
  '/privacy',
]

async function audit(page: Page) {
  const { violations } = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa']).analyze()
  // one readable line per problem when it fails
  return violations.map((v) => `${v.id}: ${v.help} → ${v.nodes.map((n) => n.target.join(' ')).join(', ')}`)
}

for (const theme of ['dark', 'light'] as const) {
  test.describe(`${theme} theme`, () => {
    // audit the settled page: with reduced motion nothing is mid-fade (a half-faded heading reads as low contrast)
    test.use({ colorScheme: theme, reducedMotion: 'reduce' })

    test('the login page', async ({ page }) => {
      await page.goto('/login')
      await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
      expect(await audit(page)).toEqual([])
    })

    test('the public job pages', async ({ page }) => {
      // made by the backend, for people without an account and search engines
      expect((await page.goto('/job-openings'))?.status()).toBe(200)
      await expect(page.getByRole('heading', { name: 'Jobs in India', level: 1 })).toBeVisible()
      expect(await audit(page)).toEqual([])
      expect((await page.goto('/job-openings/no-such-page'))?.status()).toBe(404)
      expect(await audit(page)).toEqual([])
    })

    for (const path of PAGES) {
      test(path, async ({ page }) => {
        await skipSetup(page)
        await signIn(page, E2E_ADMIN_EMAIL, { goHome: false })
        await page.goto(path)
        await settled(page)
        expect(await audit(page)).toEqual([])
      })
    }
  })
}
