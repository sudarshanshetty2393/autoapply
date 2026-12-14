import { useEffect, useRef, useState } from 'react'

import { cn } from '@/lib/cn'

const revealOff = () =>
  typeof IntersectionObserver === 'undefined' ||
  (typeof window.matchMedia === 'function' && window.matchMedia('(prefers-reduced-motion: reduce)').matches)

/**
 * Scroll reveal: an element that starts below the fold waits low and faded, then rises once when it is seen.
 * Elements already on screen (and everything, for reduced motion or without IntersectionObserver) rest visible.
 * `seen` turns true once the element has been on screen, for effects like filling a score ring.
 */
export function useReveal<T extends HTMLElement>() {
  const ref = useRef<T>(null)
  const [off] = useState(revealOff)
  const [pre, setPre] = useState(false)
  const [seen, setSeen] = useState(off)
  const [delay, setDelay] = useState(0)

  useEffect(() => {
    const el = ref.current
    if (!el || off) return
    let first = true
    const io = new IntersectionObserver(
      (entries) => {
        const entry = entries[entries.length - 1]!
        if (!entry.isIntersecting) {
          // only what starts below the fold waits to rise; what was scrolled past stays put
          if (first && entry.boundingClientRect.top > window.innerHeight) setPre(true)
          first = false
          return
        }
        first = false
        // siblings coming in together arrive one after another
        const i = el.parentElement ? Array.from(el.parentElement.children).indexOf(el) : 0
        setDelay(Math.min(Math.max(i, 0), 5) * 70)
        setPre(false)
        setSeen(true)
        io.disconnect()
      },
      { threshold: 0.15 },
    )
    io.observe(el)
    return () => io.disconnect()
  }, [off])

  const className = cn(
    'transition-[opacity,transform] duration-700 ease-[cubic-bezier(0.2,0.7,0.2,1)]',
    pre && 'translate-y-[18px] opacity-0',
  )
  return { ref, seen, className, style: delay ? { transitionDelay: `${delay}ms` } : undefined }
}
