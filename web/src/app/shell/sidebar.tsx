import { Link } from '@tanstack/react-router'

import { cn } from '@/lib/cn'

import { Logo } from './logo'
import { adminNav, type BadgeKey, type NavItem, setupNav, systemNav, workNav } from './nav'

export type Badges = Partial<Record<BadgeKey, number>>

function NavLink({ item, badges }: { item: NavItem; badges: Badges }) {
  const count = item.badge ? badges[item.badge] : undefined
  const Icon = item.icon
  return (
    <Link
      to={item.to}
      activeOptions={{ exact: item.exact }}
      className="group flex h-9 items-center gap-3 rounded-[10px] px-3 text-sm text-muted transition-colors hover:bg-raised hover:text-fg data-[status=active]:bg-raised data-[status=active]:text-fg data-[status=active]:shadow-[inset_0_0_0_1px_var(--line)]"
    >
      <Icon className="size-[17px] shrink-0 transition-colors group-data-[status=active]:text-accent" aria-hidden />
      <span className="flex-1 truncate">{item.label}</span>
      {count ? (
        <span
          className={cn(
            'min-w-5 rounded-full px-1.5 py-px text-center font-mono text-[11px] tabular-nums',
            item.badge === 'review' ? 'bg-accent-soft text-accent' : 'bg-amber-soft text-amber',
          )}
          aria-label={`${count} waiting`}
        >
          {count > 99 ? '99+' : count}
        </span>
      ) : null}
    </Link>
  )
}

function Group({ title, items, badges }: { title?: string; items: NavItem[]; badges: Badges }) {
  return (
    <div className="flex flex-col gap-0.5">
      {title ? (
        <p className="px-3 pt-4 pb-1.5 text-[11px] font-medium tracking-[0.1em] text-faint uppercase">{title}</p>
      ) : null}
      {items.map((item) => (
        <NavLink key={item.to} item={item} badges={badges} />
      ))}
    </div>
  )
}

export function Sidebar({ badges, isAdmin }: { badges: Badges; isAdmin: boolean }) {
  return (
    // The column carries the background and border and stretches to the page's full height; the nav inside
    // stays put (sticky, one screen tall) while the page scrolls.
    <div className="hidden w-[248px] shrink-0 border-r border-line bg-surface/60 lg:block">
      <aside className="sticky top-0 flex h-dvh flex-col gap-2 px-3 pt-5 pb-4">
        <Link to="/" className="mb-3 px-2" aria-label="JobStride home">
          <Logo />
        </Link>
        <nav aria-label="Main" className="flex flex-1 flex-col overflow-y-auto">
          <Group items={workNav} badges={badges} />
          <Group title="Setup" items={setupNav} badges={badges} />
          <Group title="System" items={isAdmin ? [...systemNav, adminNav] : systemNav} badges={badges} />
        </nav>
      </aside>
    </div>
  )
}
