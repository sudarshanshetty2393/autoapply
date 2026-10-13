import { addDays, addHours, format, setHours, startOfDay } from 'date-fns'
import { useNavigate } from '@tanstack/react-router'
import { ChevronDown, Clock, Pause, Play, Square } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { Button } from '@/ui/button'
import { Dialog, DialogContent } from '@/ui/dialog'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/ui/menu'
import { Pill } from '@/ui/pill'
import { toast } from '@/ui/toaster'

import { type Controls, usePause, useStop } from './queries'
import { startBlocked } from './start-gate'
import { useMasterSwitch } from './use-master-switch'

export function StateBadge({ controls }: { controls: Pick<Controls, 'state' | 'pauseUntil'> }) {
  if (controls.state === 'RUNNING')
    return (
      <Pill tone="good" live>
        Running
      </Pill>
    )
  if (controls.state === 'PAUSED')
    return (
      <Pill tone="amber" dot>
        Paused{controls.pauseUntil ? ` until ${format(new Date(controls.pauseUntil), 'd MMM, HH:mm')}` : ''}
      </Pill>
    )
  return <Pill dot>Stopped</Pill>
}

export function DryRunBadge({ dryRun }: { dryRun: boolean }) {
  return dryRun ? <Pill tone="accent">Dry run</Pill> : <Pill tone="bad">Live: submits for real</Pill>
}

/** The compact switch in the top bar: state, dry run, and a menu of actions. */
export function TopBarSwitch({ controls }: { controls: Controls }) {
  const sw = useMasterSwitch()
  const navigate = useNavigate()
  const blocked = startBlocked(controls)

  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger className="group flex items-center gap-2 rounded-xl border border-line bg-surface py-1.5 pr-2 pl-2.5 hover:border-line-strong">
          <StateBadge controls={controls} />
          <span className="hidden sm:inline">
            <DryRunBadge dryRun={controls.dryRun} />
          </span>
          <ChevronDown
            className="size-4 text-muted transition-transform group-data-[state=open]:rotate-180"
            aria-hidden
          />
          <span className="sr-only">Master switch</span>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="start" className="w-72">
          <DropdownMenuLabel>
            <span className="block text-[13px] text-fg">
              {controls.canRun.allowed ? 'Applying now' : 'Not applying right now'}
            </span>
            <span className="block first-letter:uppercase">{controls.canRun.reason}</span>
          </DropdownMenuLabel>
          <DropdownMenuSeparator />
          {controls.state !== 'RUNNING' && blocked ? (
            <DropdownMenuItem onSelect={() => void navigate({ to: '/settings' })}>
              <Clock /> Change active hours to start
            </DropdownMenuItem>
          ) : controls.state !== 'RUNNING' ? (
            <DropdownMenuItem onSelect={sw.start}>
              <Play /> Start applying
            </DropdownMenuItem>
          ) : null}
          {controls.state === 'RUNNING' ? (
            <DropdownMenuItem onSelect={sw.openPause}>
              <Pause /> Pause…
            </DropdownMenuItem>
          ) : null}
          {controls.state !== 'STOPPED' ? (
            <DropdownMenuItem onSelect={sw.openStop} tone="bad">
              <Square /> Stop…
            </DropdownMenuItem>
          ) : null}
        </DropdownMenuContent>
      </DropdownMenu>
      {sw.dialogs}
    </>
  )
}

const PAUSE_OPTIONS = [
  { key: 'hour', label: 'For 1 hour', until: () => addHours(new Date(), 1) },
  { key: 'tomorrow', label: 'Until tomorrow 9:00', until: () => setHours(startOfDay(addDays(new Date(), 1)), 9) },
  { key: 'week', label: 'For a week', until: () => addDays(new Date(), 7) },
  { key: 'resume', label: 'Until I start again', until: () => undefined },
] as const

export function PauseDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (o: boolean) => void }) {
  const pause = usePause()
  const [custom, setCustom] = useState('')

  const submit = (until: Date | undefined) =>
    pause.mutate(until?.toISOString(), {
      onSuccess: () => {
        toast.success(until ? `Paused until ${format(until, 'd MMM, HH:mm')}` : 'Paused')
        onOpenChange(false)
      },
      onError: (err) => toast.error(errorMessage(err)),
    })

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        title="Pause applying"
        description="Matches keep coming in and stay in your queue. Nothing is applied to until the pause ends."
      >
        <div className="grid gap-2 sm:grid-cols-2">
          {PAUSE_OPTIONS.map((o) => (
            <Button
              key={o.key}
              variant="secondary"
              className="justify-start"
              disabled={pause.isPending}
              onClick={() => submit(o.until())}
            >
              {o.label}
            </Button>
          ))}
        </div>
        <form
          className="flex items-end gap-2"
          onSubmit={(e) => {
            e.preventDefault()
            if (custom) submit(new Date(custom))
          }}
        >
          <Field id="pause-until" label="Or until a date" className="flex-1">
            <Input id="pause-until" type="datetime-local" value={custom} onChange={(e) => setCustom(e.target.value)} />
          </Field>
          <Button type="submit" variant="primary" disabled={!custom} loading={pause.isPending}>
            Pause
          </Button>
        </form>
      </DialogContent>
    </Dialog>
  )
}

export function StopDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (o: boolean) => void }) {
  const stop = useStop()
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        title="Stop applying?"
        description="Stopping also clears the apply queue: matches waiting to be applied to are cancelled. Use Pause to keep them."
      >
        <div className="flex justify-end gap-2">
          <Button variant="ghost" onClick={() => onOpenChange(false)}>
            Keep running
          </Button>
          <Button
            variant="danger"
            loading={stop.isPending}
            onClick={() =>
              stop.mutate(undefined, {
                onSuccess: () => {
                  toast.success('Stopped', { description: 'The apply queue was cleared.' })
                  onOpenChange(false)
                },
                onError: (err) => toast.error(errorMessage(err)),
              })
            }
          >
            <Square /> Stop and clear queue
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  )
}
