import { type MouseEvent, useEffect, useState } from 'react'

/** The sections in the top menu (and the footer's Product column). */
export const MENU = [
  { id: 'how', label: 'How it works' },
  { id: 'fit', label: 'AI fit review' },
  { id: 'extension', label: 'Extension' },
  { id: 'freshers', label: 'For freshers' },
  { id: 'pricing', label: 'Pricing' },
] as const

const reducedMotion = () =>
  typeof window.matchMedia === 'function' && window.matchMedia('(prefers-reduced-motion: reduce)').matches

/** Scrolls to an in-page section (smoothly unless motion is reduced) and moves keyboard focus there. */
export function scrollToSection(id: string) {
  const behavior: ScrollBehavior = reducedMotion() ? 'auto' : 'smooth'
  if (id === 'top') {
    window.scrollTo({ top: 0, behavior })
    return
  }
  const el = document.getElementById(id)
  if (!el) return
  el.scrollIntoView({ behavior, block: 'start' })
  el.focus({ preventScroll: true })
}

/**
 * One click handler for the whole landing page: in-page links (`#how`, `#top`…) scroll there without touching the
 * URL, so the router never sees a hash change. Other links behave as usual.
 */
export function onAnchorClick(e: MouseEvent) {
  if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return
  const a = (e.target as Element).closest?.('a[href^="#"]')
  const href = a?.getAttribute('href')
  if (!href || href.length < 2) return
  e.preventDefault()
  scrollToSection(href.slice(1))
}

/** True once the page has scrolled past the very top (the top bar turns solid). */
export function useScrolled(offset = 24) {
  const [scrolled, setScrolled] = useState(false)
  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > offset)
    onScroll()
    window.addEventListener('scroll', onScroll, { passive: true })
    return () => window.removeEventListener('scroll', onScroll)
  }, [offset])
  return scrolled
}

/** The id of the section crossing the middle of the screen, for the menu's underline. */
export function useActiveSection(ids: readonly string[]) {
  const [active, setActive] = useState<string>()
  const key = ids.join(',')
  useEffect(() => {
    if (typeof IntersectionObserver === 'undefined') return
    const io = new IntersectionObserver(
      (entries) => {
        for (const e of entries) if (e.isIntersecting) setActive(e.target.id)
      },
      { rootMargin: '-45% 0px -50% 0px' },
    )
    for (const id of key.split(',')) {
      const el = document.getElementById(id)
      if (el) io.observe(el)
    }
    return () => io.disconnect()
  }, [key])
  return active
}
