import { useEffect, useRef } from 'react'

/** "g" then a letter jumps to a page, like Gmail and GitHub. */
export const GO_KEYS: Record<string, string> = {
  d: '/',
  j: '/jobs',
  m: '/matches',
  l: '/manual',
  q: '/questions',
  h: '/history',
  r: '/resumes',
  w: '/writer',
  p: '/profile',
  f: '/search',
  c: '/companies',
  s: '/settings',
}

const SEQUENCE_MS = 1200

const typing = (t: EventTarget | null) => {
  const el = t as HTMLElement | null
  return !!el && (el.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(el.tagName))
}

/**
 * Global keys: ⌘K / Ctrl+K toggles the palette (works everywhere), "g x" navigates
 * (ignored while typing or while a dialog is open).
 */
export function useGlobalKeys({ onPalette, onGo }: { onPalette: () => void; onGo: (to: string) => void }) {
  const gAt = useRef(0)
  const handlers = useRef({ onPalette, onGo })
  // the listener is added once; keep it calling the latest callbacks
  useEffect(() => {
    handlers.current = { onPalette, onGo }
  })

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 'k') {
        e.preventDefault()
        handlers.current.onPalette()
        return
      }
      if (e.metaKey || e.ctrlKey || e.altKey || typing(e.target)) return
      if (document.querySelector('[role="dialog"]')) return

      const now = e.timeStamp || performance.now()
      if (e.key === 'g') {
        gAt.current = now
        return
      }
      const to = GO_KEYS[e.key]
      if (to && gAt.current && now - gAt.current < SEQUENCE_MS) {
        e.preventDefault()
        gAt.current = 0
        handlers.current.onGo(to)
      } else {
        gAt.current = 0
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [])
}
