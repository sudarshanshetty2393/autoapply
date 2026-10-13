import * as TabsPrimitive from '@radix-ui/react-tabs'
import { type ReactNode, useCallback, useEffect, useRef, useState } from 'react'

import { cn } from '@/lib/cn'

export const Tabs = TabsPrimitive.Root
export const TabsContent = TabsPrimitive.Content

const FADE = '28px'

/** A row of tabs. On a narrow screen it scrolls sideways, fading at the edge that has more tabs past it. */
export function TabsList({ children, className }: { children: ReactNode; className?: string }) {
  const ref = useRef<HTMLDivElement>(null)
  const [edges, setEdges] = useState({ left: false, right: false })

  const measure = useCallback(() => {
    const el = ref.current
    if (!el) return
    setEdges({ left: el.scrollLeft > 1, right: el.scrollLeft + el.clientWidth < el.scrollWidth - 1 })
  }, [])

  useEffect(() => {
    const el = ref.current
    if (!el) return
    // bring the selected tab into view, then watch for size changes
    el.querySelector<HTMLElement>('[data-state="active"]')?.scrollIntoView?.({ block: 'nearest', inline: 'nearest' })
    measure()
    if (typeof ResizeObserver === 'undefined') return
    const observer = new ResizeObserver(measure)
    observer.observe(el)
    return () => observer.disconnect()
  }, [measure])

  const mask =
    edges.left || edges.right
      ? `linear-gradient(90deg, ${edges.left ? 'transparent' : 'black'}, black ${FADE}, black calc(100% - ${FADE}), ${edges.right ? 'transparent' : 'black'})`
      : undefined

  return (
    <TabsPrimitive.List
      ref={ref}
      onScroll={measure}
      style={{ maskImage: mask, WebkitMaskImage: mask }}
      className={cn(
        'inline-flex max-w-full [scrollbar-width:none] gap-1 overflow-x-auto rounded-xl border border-line bg-surface p-1',
        className,
      )}
    >
      {children}
    </TabsPrimitive.List>
  )
}

export function TabsTrigger({ value, children, count }: { value: string; children: ReactNode; count?: number }) {
  return (
    <TabsPrimitive.Trigger
      value={value}
      className="inline-flex h-8 items-center gap-2 rounded-lg px-3 text-[13px] font-medium whitespace-nowrap text-muted transition-colors hover:text-fg data-[state=active]:bg-raised data-[state=active]:text-fg data-[state=active]:shadow-[inset_0_0_0_1px_var(--line)]"
    >
      {children}
      {count !== undefined ? <span className="font-mono text-[11px] text-faint tabular-nums">{count}</span> : null}
    </TabsPrimitive.Trigger>
  )
}
