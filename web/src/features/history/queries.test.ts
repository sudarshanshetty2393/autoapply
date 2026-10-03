import { describe, expect, it } from 'vitest'

import { exportUrl, screenshotUrl } from './queries'

describe('exportUrl', () => {
  it('has no query string without filters', () => {
    expect(exportUrl({})).toBe('/api/v1/applications/export.csv')
  })

  it('keeps only the filters that are set', () => {
    expect(exportUrl({ dryRun: 'false', company: 'Okta & Co', status: undefined, from: '2026-09-01' })).toBe(
      '/api/v1/applications/export.csv?dryRun=false&company=Okta+%26+Co&from=2026-09-01',
    )
  })
})

it('screenshotUrl escapes the id', () => {
  expect(screenshotUrl('a/b', 'after')).toBe('/api/v1/applications/a%2Fb/screenshots/after')
})
