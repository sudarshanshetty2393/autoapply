import { useLayoutEffect, useRef, useState } from 'react'

import { Skeleton } from '@/ui/skeleton'

const A4 = { w: 794, h: 1123 } // CSS pixels at 96 dpi

/** The page as it will print, scaled to the column. */
export function PagePreview({ html }: { html?: string }) {
  const box = useRef<HTMLDivElement>(null)
  const [scale, setScale] = useState(0.45)
  useLayoutEffect(() => {
    const el = box.current
    if (!el) return
    const fit = () => setScale(el.clientWidth / A4.w)
    fit()
    const ro = new ResizeObserver(fit)
    ro.observe(el)
    return () => ro.disconnect()
  }, [])

  return (
    <div
      ref={box}
      className="overflow-hidden rounded-xl border border-line bg-white shadow-panel"
      style={{ height: A4.h * scale }}
    >
      {html ? (
        <iframe
          title="Page preview"
          srcDoc={html}
          sandbox=""
          tabIndex={-1}
          className="pointer-events-none origin-top-left border-0"
          style={{ width: A4.w, height: A4.h, transform: `scale(${scale})` }}
        />
      ) : (
        <Skeleton className="h-full w-full rounded-none" />
      )}
    </div>
  )
}
