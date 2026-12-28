import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  type AnyRouter,
  RouterProvider,
} from '@tanstack/react-router'
import { cleanup, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { mockApi, renderWithQuery } from '@/test/render'

import { LandingPage } from './landing'

// jsdom has no canvas (the live pipeline is decoration) and no scrolling (the router restores scroll)
vi.mock('./pipeline-scene', () => ({ PipelineScene: () => null }))
window.scrollTo = vi.fn() as typeof window.scrollTo

/** The landing inside a small router, so its footer links (Privacy, Terms…) resolve. */
function renderLanding(props: { next?: string; error?: string } = {}) {
  const root = createRootRoute()
  const login = createRoute({ getParentRoute: () => root, path: '/login', component: () => <LandingPage {...props} /> })
  const router = createRouter({
    routeTree: root.addChildren([login]),
    history: createMemoryHistory({ initialEntries: ['/login'] }),
  })
  return renderWithQuery(<RouterProvider router={router as AnyRouter} />)
}

describe('LandingPage', () => {
  afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
  })

  it('has a menu of in-page sections that all exist', async () => {
    mockApi({ GET: { '/api/v1/auth/config': { googleEnabled: true } } })
    renderLanding()
    const menu = await screen.findByRole('navigation', { name: 'Sections' })
    const links = within(menu).getAllByRole('link')
    expect(links.map((l) => l.textContent)).toEqual([
      'How it works',
      'AI fit review',
      'Extension',
      'For freshers',
      'Pricing',
    ])
    for (const l of links) {
      const id = l.getAttribute('href')!.slice(1)
      expect(document.getElementById(id), id).not.toBeNull()
    }
    expect(document.getElementById('faq')).not.toBeNull()
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('Your job search, running while you sleep.')
  })

  it('shows the three plans, with the bot as coming soon with their prices', async () => {
    mockApi({ GET: { '/api/v1/auth/config': { googleEnabled: true } } })
    renderLanding()
    const pricing = await screen.findByRole('region', { name: "Start free. Upgrade when it's working for you." })
    const plans = within(pricing).getAllByRole('heading', { level: 3 })
    expect(plans.map((h) => h.textContent)).toEqual(['Free', 'Pro', 'Pro+'])
    for (const price of ['₹0', '₹499', '₹899']) expect(within(pricing).getByText(price)).toBeInTheDocument()
    expect(within(pricing).getAllByText('/ month')).toHaveLength(2)
    for (const bot of within(pricing).getAllByText(/Auto-apply bot/)) expect(bot).toHaveTextContent('Coming soon')
    expect(screen.getByRole('heading', { name: /The auto-apply bot Coming soon/ })).toBeInTheDocument()
    expect(within(pricing).getByText('Most popular')).toBeInTheDocument()
  })

  it('sends Google sign-in back to the page that was asked for', async () => {
    mockApi({ GET: { '/api/v1/auth/config': { googleEnabled: true } } })
    renderLanding({ next: '/history' })
    const google = await screen.findByRole('link', { name: 'Start free with Google' })
    expect(google).toHaveAttribute('href', '/api/v1/auth/login?next=%2Fhistory')
    // the top bar's calls to action go the same way
    expect(screen.getByRole('link', { name: 'Sign in' })).toHaveAttribute('href', '/api/v1/auth/login?next=%2Fhistory')
  })

  it('never sends sign-in to another site', async () => {
    mockApi({ GET: { '/api/v1/auth/config': { googleEnabled: true } } })
    renderLanding({ next: '//evil.example' })
    expect(await screen.findByRole('link', { name: 'Start free with Google' })).toHaveAttribute(
      'href',
      '/api/v1/auth/login?next=%2F',
    )
  })

  it('explains a refused sign-in', async () => {
    mockApi({ GET: { '/api/v1/auth/config': { googleEnabled: true } } })
    renderLanding({ error: 'not_invited' })
    expect(await screen.findByRole('alert')).toHaveTextContent("This Google account isn't invited yet.")
  })

  it('says so when Google sign-in is not set up', async () => {
    mockApi({ GET: { '/api/v1/auth/config': { googleEnabled: false } } })
    renderLanding()
    expect(await screen.findByText("Google sign-in isn't set up on this server yet.")).toBeInTheDocument()
    expect(screen.queryByRole('link', { name: 'Start free with Google' })).toBeNull()
  })

  it('links the legal pages from the footer', async () => {
    mockApi({ GET: { '/api/v1/auth/config': { googleEnabled: true } } })
    renderLanding()
    const footer = await screen.findByRole('navigation', { name: 'Footer' })
    expect(within(footer).getByRole('link', { name: 'Privacy' })).toHaveAttribute('href', '/privacy')
    expect(within(footer).getByRole('link', { name: 'Terms' })).toHaveAttribute('href', '/terms')
    expect(within(footer).getByRole('link', { name: 'About our crawler' })).toHaveAttribute('href', '/bot')
    expect(within(footer).getByText('support@jobstride.in')).toBeInTheDocument()
  })
})
