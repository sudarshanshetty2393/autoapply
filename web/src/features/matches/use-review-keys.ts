import { useEffect } from 'react'

/** Keyboard review: j/k (or arrows) move, a approves, r rejects, Enter or o opens, ? shows help. */
export function useReviewKeys({
  count,
  index,
  setIndex,
  onApprove,
  onReject,
  onOpen,
  onHelp,
  enabled,
}: {
  count: number
  index: number
  setIndex: (i: number) => void
  onApprove?: (i: number) => void
  onReject?: (i: number) => void
  onOpen: (i: number) => void
  onHelp: () => void
  enabled: boolean
}) {
  useEffect(() => {
    if (!enabled) return
    const onKey = (e: KeyboardEvent) => {
      const t = e.target as HTMLElement | null
      if (e.metaKey || e.ctrlKey || e.altKey) return
      if (t && (t.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName))) return
      if (document.querySelector('[role="dialog"]')) return

      const go = (i: number) => {
        e.preventDefault()
        setIndex(Math.max(0, Math.min(count - 1, i)))
      }
      switch (e.key) {
        case 'j':
        case 'ArrowDown':
          return go(index + 1)
        case 'k':
        case 'ArrowUp':
          return go(index - 1)
        case 'a':
          if (onApprove && count) {
            e.preventDefault()
            onApprove(index)
          }
          return
        case 'r':
          if (onReject && count) {
            e.preventDefault()
            onReject(index)
          }
          return
        case 'Enter':
        case 'o':
          if (count) {
            e.preventDefault()
            onOpen(index)
          }
          return
        case '?':
          e.preventDefault()
          onHelp()
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [count, index, setIndex, onApprove, onReject, onOpen, onHelp, enabled])
}
