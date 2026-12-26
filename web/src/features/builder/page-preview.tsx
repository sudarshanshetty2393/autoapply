import { type SyntheticEvent, useLayoutEffect, useRef, useState } from 'react'

import { Skeleton } from '@/ui/skeleton'

const A4 = { w: 794, h: 1123 } // CSS pixels at 96 dpi
const MARGINS = 106 // 14mm above and below
const SHEET = A4.h - MARGINS
const LINES = 52 // on a full page
// what the printer tries (browser/pdf.go): a page a few lines too long is made a little smaller
const SCALES = [1, 0.95, 0.9]

/** Lays the resume out as it will print; returns how much of a page it fills and at which size. */
function layOut(doc: Document) {
  const page = doc.querySelector<HTMLElement>('.page')
  if (!page) return { fill: 1, size: 1 }
  const at = (size: number) => {
    page.style.setProperty('zoom', String(size))
    page.style.maxWidth = `${180 / size}mm`
    return page.getBoundingClientRect().height / SHEET
  }
  for (const size of SCALES) if (at(size) <= 1) return { fill: 1, size }
  return { fill: at(1), size: 1 }
}

/** The resume as it will print, scaled to the column, with a note when it is not simply one page. */
export function PagePreview({ html }: { html?: string }) {
  const box = useRef<HTMLDivElement>(null)
  const [scale, setScale] = useState(0.45)
  const [{ fill, size }, setLayout] = useState({ fill: 1, size: 1 })
  useLayoutEffect(() => {
    const el = box.current
    if (!el) return
    const fit = () => setScale(el.clientWidth / A4.w)
    fit()
    const ro = new ResizeObserver(fit)
    ro.observe(el)
    return () => ro.disconnect()
  }, [])

  const height = fill > 1 ? fill * SHEET + MARGINS : A4.h
  const onLoad = (e: SyntheticEvent<HTMLIFrameElement>) => {
    const doc = e.currentTarget.contentDocument
    if (doc) setLayout(layOut(doc))
  }

  return (
    <div className="flex flex-col gap-2">
      <div
        ref={box}
        className="overflow-hidden rounded-xl border border-line bg-white shadow-panel"
        style={{ height: height * scale }}
      >
        {html ? (
          <iframe
            title="Page preview"
            srcDoc={html}
            // readable from here to measure it; without allow-scripts nothing in it can run
            sandbox="allow-same-origin"
            tabIndex={-1}
            onLoad={onLoad}
            className="pointer-events-none origin-top-left border-0"
            style={{ width: A4.w, height, transform: `scale(${scale})` }}
          />
        ) : (
          <Skeleton className="h-full w-full rounded-none" />
        )}
      </div>
      {html && fill > 1 ? (
        <output className="block text-[13px] text-amber">
          Runs over one page. With under ten years of experience, one is best: shorten or remove about{' '}
          {Math.max(1, Math.ceil((fill - 1) * LINES))} lines.
        </output>
      ) : html && size < 1 ? (
        <output className="block text-[13px] text-muted">Printed slightly smaller so it stays on one page.</output>
      ) : null}
    </div>
  )
}
