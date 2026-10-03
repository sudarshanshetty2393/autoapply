import * as TabsPrimitive from '@radix-ui/react-tabs'
import type { ReactNode } from 'react'

import { cn } from '@/lib/cn'

export const Tabs = TabsPrimitive.Root
export const TabsContent = TabsPrimitive.Content

export function TabsList({ children, className }: { children: ReactNode; className?: string }) {
  return (
    <TabsPrimitive.List
      className={cn(
        'inline-flex max-w-full gap-1 overflow-x-auto rounded-xl border border-line bg-surface p-1',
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
