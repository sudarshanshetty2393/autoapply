import * as DialogPrimitive from '@radix-ui/react-dialog'
import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Command } from 'cmdk'
import { Building2, Clock, Keyboard, Moon, Pause, Play, Search, Square, Sun, Upload } from 'lucide-react'
import { type ReactNode, useState } from 'react'

import { BOT_PAGES, navGroups } from '@/app/shell/nav'
import { useBot } from '@/features/bot/use-bot'
import { companyDirectoryQuery } from '@/features/companies/queries'
import { startBlocked } from '@/features/controls/start-gate'
import { useMasterSwitch } from '@/features/controls/use-master-switch'
import { dashboardQuery } from '@/features/dashboard/queries'
import { Dialog, DialogContent } from '@/ui/dialog'
import { Kbd } from '@/ui/kbd'
import { useTheme } from '@/ui/theme'
import { Monogram } from '@/ui/monogram'

import { GO_KEYS, useGlobalKeys } from './go-keys'
import { matchWords } from './match-words'

const goKeyFor = (to: string) => Object.entries(GO_KEYS).find(([, path]) => path === to)?.[0]

/** ⌘K: jump to any page, run an action, or open a company or a match. Mounted once in the app shell. */
export function CommandPalette({ isAdmin }: { isAdmin: boolean }) {
  const navigate = useNavigate()
  const bot = useBot()
  const [open, setOpen] = useState(false)
  const [help, setHelp] = useState(false)
  const [q, setQ] = useState('')
  const sw = useMasterSwitch()
  const { choice, setChoice } = useTheme()
  const dashboard = useQuery(dashboardQuery)
  const companies = useQuery({ ...companyDirectoryQuery, enabled: open && q.trim().length > 1 })

  useGlobalKeys({
    onPalette: () => setOpen((o) => !o),
    onGo: (to) => {
      if (bot || !BOT_PAGES.includes(to)) void navigate({ to })
    },
  })

  const run = (fn: () => void) => {
    setOpen(false)
    setQ('')
    fn()
  }
  const pages = navGroups(isAdmin, bot).flatMap((g) => g.items)
  const controls = dashboard.data?.controls
  const state = bot ? controls?.state : undefined
  const dark = choice === 'dark' || (choice === 'system' && document.documentElement.dataset.theme === 'dark')
  const review = dashboard.data?.review ?? []

  return (
    <>
      <PaletteTrigger onOpen={() => setOpen(true)} />
      <DialogPrimitive.Root open={open} onOpenChange={(o) => (setOpen(o), o || setQ(''))}>
        <DialogPrimitive.Portal>
          <DialogPrimitive.Overlay className="fixed inset-0 z-50 bg-black/50 backdrop-blur-[2px] data-[state=open]:animate-fade-in" />
          <DialogPrimitive.Content
            aria-describedby={undefined}
            className="fixed top-[12vh] left-1/2 z-50 w-[calc(100%-24px)] max-w-xl -translate-x-1/2 overflow-hidden rounded-2xl border border-line bg-overlay shadow-panel data-[state=open]:animate-pop-in"
          >
            <DialogPrimitive.Title className="sr-only">Command menu</DialogPrimitive.Title>
            <Command label="Command menu" loop filter={matchWords} className="flex flex-col">
              <div className="flex items-center gap-3 border-b border-line px-4">
                <Search className="size-4 shrink-0 text-faint" aria-hidden />
                <Command.Input
                  value={q}
                  onValueChange={setQ}
                  placeholder="Go to a page, run an action, find a company…"
                  className="h-13 flex-1 bg-transparent text-[15px] text-fg outline-none placeholder:text-faint"
                />
                <Kbd>esc</Kbd>
              </div>
              <Command.List className="max-h-[min(60vh,440px)] overflow-y-auto overscroll-contain p-2">
                <Command.Empty className="px-3 py-8 text-center text-sm text-muted">
                  Nothing matches “{q}”.
                </Command.Empty>

                <Group heading="Go to">
                  {pages.map((p) => {
                    const key = p.search ? undefined : goKeyFor(p.to)
                    return (
                      <Item
                        key={p.label}
                        value={`go ${p.label}`}
                        onSelect={() => run(() => void navigate({ to: p.to, search: p.search }))}
                      >
                        <p.icon className="size-4 text-muted" aria-hidden />
                        <span className="flex-1">{p.label}</span>
                        {key ? (
                          <span className="flex gap-1">
                            <Kbd>G</Kbd>
                            <Kbd>{key.toUpperCase()}</Kbd>
                          </span>
                        ) : null}
                      </Item>
                    )
                  })}
                </Group>

                {review.length ? (
                  <Group heading="Waiting for your review">
                    {review.slice(0, 5).map((m) => (
                      <Item
                        key={m.id}
                        value={`review ${m.title} ${m.company}`}
                        onSelect={() => run(() => void navigate({ to: '/matches', search: { id: m.id } }))}
                      >
                        <Monogram name={m.company} className="size-5 rounded text-[9px]" />
                        <span className="flex-1 truncate">
                          {m.title} <span className="text-muted">· {m.company}</span>
                        </span>
                      </Item>
                    ))}
                  </Group>
                ) : null}

                <Group heading="Actions">
                  {state && state !== 'RUNNING' && controls && startBlocked(controls) ? (
                    <Item
                      value="start applying active hours"
                      onSelect={() => run(() => void navigate({ to: '/settings' }))}
                    >
                      <Clock className="size-4 text-amber" aria-hidden /> Change active hours to start
                    </Item>
                  ) : state && state !== 'RUNNING' ? (
                    <Item value="start applying" onSelect={() => run(sw.start)}>
                      <Play className="size-4 text-good" aria-hidden /> Start applying
                    </Item>
                  ) : null}
                  {state && state !== 'PAUSED' ? (
                    <Item value="pause applying" onSelect={() => run(sw.openPause)}>
                      <Pause className="size-4 text-amber" aria-hidden /> Pause applying…
                    </Item>
                  ) : null}
                  {state && state !== 'STOPPED' ? (
                    <Item value="stop applying" onSelect={() => run(sw.openStop)}>
                      <Square className="size-4 text-bad" aria-hidden /> Stop applying…
                    </Item>
                  ) : null}
                  <Item value="upload resume" onSelect={() => run(() => void navigate({ to: '/resumes' }))}>
                    <Upload className="size-4 text-muted" aria-hidden /> Upload a resume
                  </Item>
                  <Item value="add company careers" onSelect={() => run(() => void navigate({ to: '/companies' }))}>
                    <Building2 className="size-4 text-muted" aria-hidden /> Add a company
                  </Item>
                  <Item value="theme dark light switch" onSelect={() => run(() => setChoice(dark ? 'light' : 'dark'))}>
                    {dark ? (
                      <Sun className="size-4 text-muted" aria-hidden />
                    ) : (
                      <Moon className="size-4 text-muted" aria-hidden />
                    )}
                    Switch to {dark ? 'light' : 'dark'} theme
                  </Item>
                  <Item value="keyboard shortcuts help" onSelect={() => run(() => setHelp(true))}>
                    <Keyboard className="size-4 text-muted" aria-hidden /> Keyboard shortcuts
                  </Item>
                </Group>

                {q.trim().length > 1 && companies.data ? (
                  <Group heading="Companies">
                    {companies.data
                      .filter((c) => c.name.toLowerCase().includes(q.trim().toLowerCase()))
                      .slice(0, 6)
                      .map((c) => (
                        <Item
                          key={c.id}
                          value={`company ${c.name}`}
                          onSelect={() => run(() => void navigate({ to: '/companies', search: { id: c.id } }))}
                        >
                          <Monogram name={c.name} className="size-5 rounded text-[9px]" />
                          <span className="flex-1">{c.name}</span>
                          <span className="text-xs text-faint">{c.openJobs} open</span>
                        </Item>
                      ))}
                  </Group>
                ) : null}
              </Command.List>
            </Command>
          </DialogPrimitive.Content>
        </DialogPrimitive.Portal>
      </DialogPrimitive.Root>
      {sw.dialogs}
      <ShortcutsDialog open={help} onOpenChange={setHelp} />
    </>
  )
}

function Group({ heading, children }: { heading: string; children: ReactNode }) {
  return (
    <Command.Group
      heading={heading}
      className="[&_[cmdk-group-heading]]:px-2.5 [&_[cmdk-group-heading]]:pt-3 [&_[cmdk-group-heading]]:pb-1.5 [&_[cmdk-group-heading]]:text-[11px] [&_[cmdk-group-heading]]:font-medium [&_[cmdk-group-heading]]:tracking-wide [&_[cmdk-group-heading]]:text-faint [&_[cmdk-group-heading]]:uppercase"
    >
      {children}
    </Command.Group>
  )
}

function Item({ value, onSelect, children }: { value: string; onSelect: () => void; children: ReactNode }) {
  return (
    <Command.Item
      value={value}
      onSelect={onSelect}
      className="flex cursor-pointer items-center gap-3 rounded-lg px-2.5 py-2 text-sm text-fg select-none data-[selected=true]:bg-raised"
    >
      {children}
    </Command.Item>
  )
}

/** The search box in the top bar; on phones just the icon. */
function PaletteTrigger({ onOpen }: { onOpen: () => void }) {
  const mac = typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform)
  return (
    <button
      type="button"
      onClick={onOpen}
      className="flex h-9 items-center gap-2 rounded-xl border border-line bg-surface px-2.5 text-[13px] text-faint transition-colors hover:border-line-strong hover:text-muted sm:w-56 sm:px-3"
      aria-label="Open the command menu"
    >
      <Search className="size-4" aria-hidden />
      <span className="hidden flex-1 text-left sm:inline">Jump to…</span>
      <span className="hidden gap-0.5 sm:flex">
        <Kbd>{mac ? '⌘' : 'Ctrl'}</Kbd>
        <Kbd>K</Kbd>
      </span>
    </button>
  )
}

const shortcuts = (bot: boolean): [string[], string][] => [
  [['⌘', 'K'], 'Open the command menu'],
  ...Object.entries(GO_KEYS)
    .filter(([, to]) => bot || !BOT_PAGES.includes(to))
    .map(([k, to]): [string[], string] => [
      ['G', k.toUpperCase()],
      `Go to ${
        navGroups(false, bot)
          .flatMap((g) => g.items)
          .find((n) => n.to === to && !n.search)?.label ?? to
      }`,
    ]),
  [['J', 'K'], 'Move through matches'],
  [['A'], 'Approve the selected match'],
  [['R'], 'Reject the selected match'],
]

function ShortcutsDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (o: boolean) => void }) {
  const bot = useBot()
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent title="Keyboard shortcuts" description="Letters work anywhere except while typing in a field.">
        <dl className="grid grid-cols-[auto_1fr] gap-x-5 gap-y-2.5 text-sm">
          {shortcuts(bot).map(([keys, what]) => (
            <div key={what} className="contents">
              <dt className="flex gap-1">
                {keys.map((k) => (
                  <Kbd key={k}>{k}</Kbd>
                ))}
              </dt>
              <dd className="text-muted">{what}</dd>
            </div>
          ))}
        </dl>
      </DialogContent>
    </Dialog>
  )
}
