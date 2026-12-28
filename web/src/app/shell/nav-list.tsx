import { useLinkProps, useLocation } from '@tanstack/react-router'
import type { CSSProperties } from 'react'

import { useBot } from '@/features/bot/use-bot'
import { cn } from '@/lib/cn'

import { type BadgeKey, isCurrent, type NavItem, navGroups } from './nav'

export type Badges = Partial<Record<BadgeKey, number>>

/** Every page as grouped links: the sidebar, and the phone's menu (`large`: easier to tap). */
export function NavList({
  badges,
  isAdmin,
  large,
  onGo,
}: {
  badges: Badges
  isAdmin: boolean
  large?: boolean
  onGo?: () => void
}) {
  const bot = useBot()
  return navGroups(isAdmin, bot).map((g) => (
    <div
      key={g.title ?? 'home'}
      className="flex flex-col gap-px"
      style={{ '--m': `var(--mono-${g.hue})` } as CSSProperties}
    >
      {g.title ? (
        <p className="px-2.5 pt-3 pb-1 text-[11px] font-medium tracking-[0.1em] text-faint uppercase">{g.title}</p>
      ) : null}
      {g.items.map((item) => (
        <NavLink key={item.label} item={item} badges={badges} large={large} onGo={onGo} />
      ))}
    </div>
  ))
}

function NavLink({ item, badges, large, onGo }: { item: NavItem; badges: Badges; large?: boolean; onGo?: () => void }) {
  const { pathname, search } = useLocation()
  const on = isCurrent(item, pathname, search as Record<string, unknown>)
  const count = item.badge ? badges[item.badge] : undefined
  const Icon = item.icon
  // the router marks every link to a page as current; of Find jobs, Saved and Following only one is
  const link = useLinkProps({ to: item.to, search: item.search ?? {}, onClick: onGo })
  return (
    <a
      {...link}
      aria-current={on ? 'page' : undefined}
      className={cn(
        'group flex items-center gap-2.5 rounded-[10px] px-2 text-sm transition-colors',
        large ? 'h-11' : 'h-[34px]',
        on
          ? 'bg-raised font-medium text-fg shadow-[inset_0_0_0_1px_var(--line)]'
          : 'text-muted hover:bg-raised/70 hover:text-fg',
      )}
    >
      <span
        aria-hidden
        className={cn(
          'grid size-6 shrink-0 place-items-center rounded-md text-(--m) transition-colors',
          on
            ? 'bg-[color-mix(in_srgb,var(--m)_20%,transparent)]'
            : 'bg-[color-mix(in_srgb,var(--m)_9%,transparent)] group-hover:bg-[color-mix(in_srgb,var(--m)_16%,transparent)]',
        )}
      >
        <Icon className="size-[15px]" />
      </span>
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
    </a>
  )
}
