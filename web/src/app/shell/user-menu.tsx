import * as Avatar from '@radix-ui/react-avatar'
import * as ToggleGroup from '@radix-ui/react-toggle-group'
import { Link } from '@tanstack/react-router'
import { useQuery } from '@tanstack/react-query'
import { Gem, LogOut, Monitor, Moon, Settings, Sun } from 'lucide-react'

import { type Me, useLogout } from '@/features/auth/queries'
import { planQuery } from '@/features/plan/queries'
import { PLAN_LABEL } from '@/features/plan/text'
import { cn } from '@/lib/cn'
import { formatDate } from '@/lib/format'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/ui/menu'
import { type ThemeChoice, useTheme } from '@/ui/theme'

const themes: { value: ThemeChoice; label: string; icon: typeof Sun }[] = [
  { value: 'system', label: 'System', icon: Monitor },
  { value: 'dark', label: 'Dark', icon: Moon },
  { value: 'light', label: 'Light', icon: Sun },
]

export function UserMenu({ me }: { me: Me }) {
  const logout = useLogout()
  const { choice, setChoice } = useTheme()
  const name = me.name || me.email
  const initials = name
    .split(/[\s@.]+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((p) => p[0]!.toUpperCase())
    .join('')

  return (
    <DropdownMenu>
      <DropdownMenuTrigger className="rounded-full outline-offset-4" aria-label="Account menu">
        <Avatar.Root className="grid size-9 place-items-center overflow-hidden rounded-full border border-line bg-raised text-xs font-semibold">
          {me.avatarUrl ? (
            <Avatar.Image src={me.avatarUrl} alt="" referrerPolicy="no-referrer" className="size-full object-cover" />
          ) : null}
          <Avatar.Fallback>{initials}</Avatar.Fallback>
        </Avatar.Root>
      </DropdownMenuTrigger>
      <DropdownMenuContent className="w-60">
        <DropdownMenuLabel>
          <span className="block truncate text-sm font-medium text-fg">{me.name || 'Signed in'}</span>
          <span className="block truncate">{me.email}</span>
          <PlanLine />
        </DropdownMenuLabel>
        <DropdownMenuSeparator />
        <ToggleGroup.Root
          type="single"
          value={choice}
          onValueChange={(v) => v && setChoice(v as ThemeChoice)}
          aria-label="Theme"
          className="flex gap-1 p-1"
        >
          {themes.map((t) => (
            <ToggleGroup.Item
              key={t.value}
              value={t.value}
              className={cn(
                'flex flex-1 flex-col items-center gap-1 rounded-lg py-2 text-[11px] text-muted hover:bg-raised',
                'data-[state=on]:bg-raised data-[state=on]:text-fg data-[state=on]:shadow-[inset_0_0_0_1px_var(--line)]',
              )}
            >
              <t.icon className="size-4" aria-hidden />
              {t.label}
            </ToggleGroup.Item>
          ))}
        </ToggleGroup.Root>
        <DropdownMenuSeparator />
        <Link to="/plans" className="contents">
          <DropdownMenuItem>
            <Gem /> Plans
          </DropdownMenuItem>
        </Link>
        <Link to="/settings" className="contents">
          <DropdownMenuItem>
            <Settings /> Settings
          </DropdownMenuItem>
        </Link>
        <DropdownMenuItem onSelect={() => logout.mutate()}>
          <LogOut /> Sign out
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

function PlanLine() {
  const plan = useQuery(planQuery).data
  if (!plan) return null
  return (
    <span className="block pt-1 text-fg">
      {plan.everything ? 'Admin, everything open' : `${PLAN_LABEL[plan.plan]} plan`}
      {plan.endsAt ? <span className="text-muted"> until {formatDate(plan.endsAt)}</span> : null}
    </span>
  )
}
