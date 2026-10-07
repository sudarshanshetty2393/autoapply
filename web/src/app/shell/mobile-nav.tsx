import { Link } from '@tanstack/react-router'

import { mobileNav } from './nav'
import type { Badges } from './sidebar'

/** Bottom bar on phones: the daily tasks, with waiting counts. */
export function MobileNav({ badges }: { badges: Badges }) {
  return (
    <nav
      aria-label="Main"
      className="fixed inset-x-0 bottom-0 z-30 grid grid-cols-5 border-t border-line bg-surface/90 pb-[env(safe-area-inset-bottom,0px)] backdrop-blur-xl lg:hidden"
    >
      {mobileNav.map((item) => {
        const Icon = item.icon
        const count = item.badge ? badges[item.badge] : undefined
        return (
          <Link
            key={item.to}
            to={item.to}
            activeOptions={{ exact: item.exact }}
            className="relative flex h-16 flex-col items-center justify-center gap-1 text-[10.5px] text-muted data-[status=active]:text-accent"
          >
            <Icon className="size-5" aria-hidden />
            <span className="max-w-full truncate px-1">{item.label === 'Apply by hand' ? 'By hand' : item.label}</span>
            {count ? (
              <span className="absolute top-2 left-[calc(50%+6px)] min-w-4 rounded-full bg-amber px-1 text-center font-mono text-[10px] leading-4 text-ink">
                {count > 99 ? '99+' : count}
              </span>
            ) : null}
          </Link>
        )
      })}
    </nav>
  )
}
