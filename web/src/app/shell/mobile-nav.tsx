import { Link, useLocation } from '@tanstack/react-router'
import { Menu } from 'lucide-react'
import { useState } from 'react'

import { useBot } from '@/features/bot/use-bot'
import { cn } from '@/lib/cn'
import { Dialog, DialogTrigger, SheetContent } from '@/ui/dialog'

import { isCurrent, mobileNav } from './nav'
import { type Badges, NavList } from './nav-list'

const item = 'relative flex h-16 flex-col items-center justify-center gap-1 text-[10.5px]'

function Count({ n }: { n?: number }) {
  return n ? (
    <span className="absolute top-2 left-[calc(50%+6px)] min-w-4 rounded-full bg-amber px-1 text-center font-mono text-[10px] leading-4 text-ink">
      {n > 99 ? '99+' : n}
    </span>
  ) : null
}

/** Bottom bar on phones: the daily pages with waiting counts, and every other page behind Menu. */
export function MobileNav({ badges, isAdmin }: { badges: Badges; isAdmin: boolean }) {
  const { pathname } = useLocation()
  const bot = useBot()
  const [open, setOpen] = useState(false)
  const inBar = mobileNav.some((i) => isCurrent(i, pathname, {}))
  return (
    <nav
      aria-label="Main"
      className="fixed inset-x-0 bottom-0 z-30 grid grid-cols-5 border-t border-line bg-surface/90 pb-[env(safe-area-inset-bottom,0px)] backdrop-blur-xl lg:hidden"
    >
      {mobileNav.map((i) => (
        <Link
          key={i.to}
          to={i.to}
          activeOptions={{ exact: i.to === '/' }}
          className={cn(item, 'text-muted data-[status=active]:text-accent')}
        >
          <i.icon className="size-5" aria-hidden />
          <span className="max-w-full truncate px-1">{i.label === 'Apply by hand' ? 'By hand' : i.label}</span>
          <Count n={i.badge && badges[i.badge]} />
        </Link>
      ))}
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogTrigger className={cn(item, inBar ? 'text-muted' : 'text-accent')}>
          <Menu className="size-5" aria-hidden />
          Menu
          <Count n={bot ? badges.questions : undefined} />
        </DialogTrigger>
        <SheetContent title="Menu" className="max-w-[340px]">
          <nav aria-label="All pages" className="-mt-3 flex flex-col">
            <NavList badges={badges} isAdmin={isAdmin} large onGo={() => setOpen(false)} />
          </nav>
        </SheetContent>
      </Dialog>
    </nav>
  )
}
