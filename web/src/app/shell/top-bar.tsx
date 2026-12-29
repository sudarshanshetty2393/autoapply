import { Link } from '@tanstack/react-router'
import type { ReactNode } from 'react'

import type { Me } from '@/features/auth/queries'
import { PlanBadge } from '@/features/plan/plan-badge'

import { Logo } from './logo'
import { UserMenu } from './user-menu'

/** Sticky top bar: the master switch lives here on every page (added in F4). */
export function TopBar({ me, center }: { me: Me; center?: ReactNode }) {
  return (
    <header className="sticky top-0 z-20 flex h-16 items-center gap-3 border-b border-line bg-ink/80 px-4 backdrop-blur-xl sm:px-8">
      <div className="flex shrink-0 items-center gap-2 lg:hidden">
        <Link to="/" className="flex" aria-label="JobStride home">
          <Logo withName={false} />
        </Link>
        <PlanBadge />
      </div>
      <div className="flex min-w-0 flex-1 items-center gap-3">{center}</div>
      <UserMenu me={me} />
    </header>
  )
}
