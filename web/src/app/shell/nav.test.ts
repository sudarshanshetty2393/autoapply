import { describe, expect, it } from 'vitest'

import { isCurrent, navGroups } from './nav'

const on = (path: string, search: Record<string, unknown> = {}) =>
  navGroups(true, true)
    .flatMap((g) => g.items)
    .filter((i) => isCurrent(i, path, search))
    .map((i) => i.label)

describe('the current page in the menu', () => {
  it('lights exactly one item, on a page, inside it, and on a view of it', () => {
    expect(on('/')).toEqual(['Dashboard'])
    expect(on('/jobs')).toEqual(['Find jobs'])
    expect(on('/jobs/', { view: 'all', q: 'go' })).toEqual(['Find jobs'])
    expect(on('/jobs/abc')).toEqual(['Find jobs'])
    expect(on('/jobs', { view: 'saved', q: 'go' })).toEqual(['Saved jobs'])
    expect(on('/jobs', { view: 'following' })).toEqual(['Following'])
    expect(on('/writer/abc')).toEqual(['Write a resume'])
    expect(on('/resumes/abc/build')).toEqual(['My resumes'])
    expect(on('/admin')).toEqual(['Admin'])
  })

  it('shows Admin only to admins', () => {
    const labels = navGroups(false, true).flatMap((g) => g.items.map((i) => i.label))
    expect(labels).not.toContain('Admin')
  })

  it("leaves out the bot's pages while the bot is off", () => {
    const labels = (bot: boolean) => navGroups(true, bot).flatMap((g) => g.items.map((i) => i.label))
    expect(labels(true)).toContain('Questions')
    expect(labels(false)).toEqual(labels(true).filter((l) => l !== 'Questions'))
  })
})
