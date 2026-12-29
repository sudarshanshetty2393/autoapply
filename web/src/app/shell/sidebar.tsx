import { Link } from '@tanstack/react-router'

import { BotComingSoon } from '@/features/bot/coming-soon'
import { useBot } from '@/features/bot/use-bot'
import type { Dashboard } from '@/features/dashboard/queries'
import { PlanBadge } from '@/features/plan/plan-badge'
import { cn } from '@/lib/cn'

import { Logo } from './logo'
import { type Badges, NavList } from './nav-list'

export function Sidebar({
  badges,
  isAdmin,
  controls,
}: {
  badges: Badges
  isAdmin: boolean
  controls?: Dashboard['controls']
}) {
  const bot = useBot()
  return (
    // The column carries the background and border and stretches to the page's full height; the nav inside
    // stays put (sticky, one screen tall) while the page scrolls.
    <div className="hidden w-[248px] shrink-0 border-r border-line bg-surface/60 lg:block">
      <aside className="sticky top-0 flex h-dvh flex-col gap-2 px-3 pt-5 pb-3">
        <div className="mb-1.5 flex items-center gap-2.5 px-2">
          <Link to="/" className="flex" aria-label="JobStride home">
            <Logo />
          </Link>
          <PlanBadge />
        </div>
        <nav
          aria-label="Main"
          className="-mx-1 flex min-h-0 flex-1 [scrollbar-width:thin] flex-col overflow-y-auto px-1"
        >
          <NavList badges={badges} isAdmin={isAdmin} />
        </nav>
        {!bot ? <BotComingSoon /> : controls ? <Today controls={controls} /> : null}
      </aside>
    </div>
  )
}

const STATE = {
  RUNNING: { label: 'Applying is on', dot: 'bg-good' },
  PAUSED: { label: 'Applying is paused', dot: 'bg-amber' },
  STOPPED: { label: 'Applying is off', dot: 'bg-faint' },
} as const

/** The switch and today's applications at a glance; left out on short screens so every page stays in view. */
function Today({ controls: c }: { controls: Dashboard['controls'] }) {
  const s = STATE[c.state]
  const share = c.dailyLimit ? Math.min(1, c.usage.appliedToday / c.dailyLimit) : 0
  return (
    <Link
      to="/"
      className="hidden flex-col gap-2 rounded-xl border border-line bg-raised/50 px-3 py-2.5 transition-colors hover:border-line-strong [@media(min-height:860px)]:flex"
    >
      <span className="flex items-center gap-2 text-[13px] font-medium">
        <span aria-hidden className={cn('size-2 rounded-full', s.dot)} />
        {s.label}
      </span>
      <span aria-hidden className="h-1 overflow-hidden rounded-full bg-line">
        <span className="block h-full rounded-full bg-accent" style={{ width: `${share * 100}%` }} />
      </span>
      <span className="text-xs text-muted">
        {c.usage.appliedToday} of {c.dailyLimit} applications today
      </span>
    </Link>
  )
}
