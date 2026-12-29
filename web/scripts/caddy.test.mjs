import { readFileSync } from 'node:fs'

import { expect, it } from 'vitest'

import { PUBLIC_PAGES } from '../src/seo/pages'

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8')

it('the web server knows every page of the app: unknown addresses answer 404', () => {
  const app = /@app path (.*)/.exec(read('../../deploy/Caddyfile'))[1].split(' ')
  const block = /interface FileRoutesByFullPath \{([\s\S]*?)\n\}/.exec(read('../src/routeTree.gen.ts'))[1]
  const routes = [...block.matchAll(/'([^']+)':/g)].map((m) => m[1])
  expect(routes.length).toBeGreaterThan(20)
  const known = (route) => {
    const path = route.replace(/\$\w+/g, 'x').replace(/(.)\/$/, '$1')
    return (
      PUBLIC_PAGES.some((p) => p.path === path) ||
      app.some((a) => (a.endsWith('/*') ? path.startsWith(a.slice(0, -1)) : a === path))
    )
  }
  expect(routes.filter((r) => !known(r))).toEqual([])
})
