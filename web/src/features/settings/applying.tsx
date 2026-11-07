import { useQuery } from '@tanstack/react-query'
import { FlaskConical, Rocket, ShieldAlert } from 'lucide-react'
import { useMemo, useState } from 'react'

import { errorMessage } from '@/api/client'
import { type Controls, controlsQuery, useUpdateControls } from '@/features/controls/queries'
import { cn } from '@/lib/cn'
import { Button } from '@/ui/button'
import { Dialog, DialogContent } from '@/ui/dialog'
import { ErrorState } from '@/ui/empty-state'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'
import { Panel, PanelHeader } from '@/ui/panel'
import { Select } from '@/ui/select'
import { Skeleton } from '@/ui/skeleton'
import { Switch } from '@/ui/switch'
import { toast } from '@/ui/toaster'

export function ApplyingSettings() {
  const controls = useQuery(controlsQuery)
  if (controls.isPending) return <Skeleton className="h-[520px] rounded-panel" />
  if (controls.isError)
    return (
      <Panel>
        <ErrorState message={errorMessage(controls.error)} onRetry={() => void controls.refetch()} />
      </Panel>
    )
  return (
    <div className="flex flex-col gap-6">
      <DryRunCard c={controls.data} />
      <LimitsForm key={controls.data.timezone} c={controls.data} />
    </div>
  )
}

function DryRunCard({ c }: { c: Controls }) {
  const update = useUpdateControls()
  const [confirmLive, setConfirmLive] = useState(false)
  const set = (dryRun: boolean) =>
    update.mutate(
      { dryRun },
      {
        onSuccess: () => {
          setConfirmLive(false)
          toast.success(dryRun ? 'Dry run is on' : 'Live mode is on', {
            description: dryRun ? 'Forms are filled but never submitted.' : 'Applications are submitted for real.',
          })
        },
        onError: (e) => toast.error(errorMessage(e)),
      },
    )

  return (
    <Panel className={cn('overflow-hidden', !c.dryRun && 'border-bad/40')}>
      <div className="flex flex-wrap items-center gap-5 p-5">
        <div
          className={cn(
            'grid size-12 shrink-0 place-items-center rounded-2xl',
            c.dryRun ? 'bg-accent-soft text-accent' : 'bg-bad-soft text-bad',
          )}
        >
          {c.dryRun ? <FlaskConical className="size-6" aria-hidden /> : <Rocket className="size-6" aria-hidden />}
        </div>
        <div className="flex min-w-0 flex-1 flex-col gap-1">
          <p className="font-display text-lg font-semibold">{c.dryRun ? 'Dry run' : 'Live: submitting for real'}</p>
          <p className="text-sm text-muted">
            {c.dryRun
              ? 'The bot fills every form and takes a screenshot, but never presses submit. Check the dry runs in History before going live.'
              : 'Every application that passes your filters is submitted to the company.'}
          </p>
          {!c.submitEnabled ? (
            <p className="text-[13px] text-amber">
              Real submission is switched off on this server, so nothing is sent, whatever this setting says.
            </p>
          ) : null}
        </div>
        {c.dryRun ? (
          <Button variant="secondary" onClick={() => setConfirmLive(true)}>
            Go live…
          </Button>
        ) : (
          <Button variant="primary" loading={update.isPending} onClick={() => set(true)}>
            Back to dry run
          </Button>
        )}
      </div>

      <Dialog open={confirmLive} onOpenChange={setConfirmLive}>
        <DialogContent
          title="Submit applications for real?"
          description="Live mode sends real applications to real companies."
        >
          <ul className="flex flex-col gap-2 text-sm text-muted">
            <li className="flex gap-2">
              <ShieldAlert className="mt-0.5 size-4 shrink-0 text-amber" aria-hidden />A sent application can't be taken
              back.
            </li>
            <li className="flex gap-2">
              <ShieldAlert className="mt-0.5 size-4 shrink-0 text-amber" aria-hidden />
              Limits below still apply: at most {c.dailyLimit} a day and {c.maxPerHour} an hour.
            </li>
            <li className="flex gap-2">
              <ShieldAlert className="mt-0.5 size-4 shrink-0 text-amber" aria-hidden />
              The server can still hold submissions back if live sending is turned off there.
            </li>
          </ul>
          <div className="flex justify-end gap-2">
            <Button variant="ghost" onClick={() => setConfirmLive(false)}>
              Stay in dry run
            </Button>
            <Button variant="danger" loading={update.isPending} onClick={() => set(false)}>
              Go live
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </Panel>
  )
}

interface LimitsDraft {
  dailyLimit: string
  maxPerHour: string
  perCompanyMonthlyLimit: string
  activeHoursStart: string
  activeHoursEnd: string
  timezone: string
  autoStopOnOffer: boolean
  autoStopAfterTotal: string
}

const toDraft = (c: Controls): LimitsDraft => ({
  dailyLimit: String(c.dailyLimit),
  maxPerHour: String(c.maxPerHour),
  perCompanyMonthlyLimit: String(c.perCompanyMonthlyLimit),
  activeHoursStart: c.activeHoursStart,
  activeHoursEnd: c.activeHoursEnd,
  timezone: c.timezone,
  autoStopOnOffer: c.autoStopOnOffer,
  autoStopAfterTotal: c.autoStopAfterTotal == null ? '' : String(c.autoStopAfterTotal),
})

const whole = (s: string) => /^\d+$/.test(s.trim())

function LimitsForm({ c }: { c: Controls }) {
  const update = useUpdateControls()
  const saved = useMemo(() => toDraft(c), [c])
  const [d, setD] = useState<LimitsDraft>(saved)
  const set = <K extends keyof LimitsDraft>(k: K, v: LimitsDraft[K]) => setD((p) => ({ ...p, [k]: v }))
  const dirty = JSON.stringify(d) !== JSON.stringify(saved)
  const zones = useMemo(() => {
    const all = typeof Intl.supportedValuesOf === 'function' ? Intl.supportedValuesOf('timeZone') : []
    return (all.includes(c.timezone) ? all : [c.timezone, ...all]).map((z) => ({
      value: z,
      label: z.replaceAll('_', ' '),
    }))
  }, [c.timezone])

  const errors: Partial<Record<keyof LimitsDraft, string>> = {}
  if (!whole(d.dailyLimit) || Number(d.dailyLimit) < 1) errors.dailyLimit = 'A whole number, at least 1'
  if (!whole(d.maxPerHour) || Number(d.maxPerHour) < 1) errors.maxPerHour = 'A whole number, at least 1'
  if (!whole(d.perCompanyMonthlyLimit) || Number(d.perCompanyMonthlyLimit) < 1)
    errors.perCompanyMonthlyLimit = 'A whole number, at least 1'
  if (d.activeHoursStart >= d.activeHoursEnd) errors.activeHoursEnd = 'The end must be after the start'
  if (d.autoStopAfterTotal && (!whole(d.autoStopAfterTotal) || Number(d.autoStopAfterTotal) < 1))
    errors.autoStopAfterTotal = 'A whole number, or empty for no limit'
  const invalid = Object.keys(errors).length > 0

  return (
    <form
      noValidate
      onSubmit={(e) => {
        e.preventDefault()
        if (invalid) return
        update.mutate(
          {
            dailyLimit: Number(d.dailyLimit),
            maxPerHour: Number(d.maxPerHour),
            perCompanyMonthlyLimit: Number(d.perCompanyMonthlyLimit),
            activeHoursStart: d.activeHoursStart,
            activeHoursEnd: d.activeHoursEnd,
            timezone: d.timezone,
            autoStopOnOffer: d.autoStopOnOffer,
            // 0 clears the limit
            autoStopAfterTotal: d.autoStopAfterTotal ? Number(d.autoStopAfterTotal) : 0,
          },
          {
            onSuccess: (next) => {
              setD(toDraft(next))
              toast.success('Settings saved')
            },
            onError: (err) => toast.error(errorMessage(err)),
          },
        )
      }}
      className="flex flex-col gap-6"
    >
      <Panel>
        <PanelHeader
          title="Pace"
          description="Applying slowly looks like a person and keeps you clear of spam filters."
        />
        <div className="grid gap-5 p-5 sm:grid-cols-3">
          <Field id="c-daily" label="Per day" hint={`${c.usage.appliedToday} so far today`} error={errors.dailyLimit}>
            <Input
              id="c-daily"
              inputMode="numeric"
              value={d.dailyLimit}
              onChange={(e) => set('dailyLimit', e.target.value)}
            />
          </Field>
          <Field id="c-hour" label="Per hour" hint={`${c.usage.appliedThisHour} this hour`} error={errors.maxPerHour}>
            <Input
              id="c-hour"
              inputMode="numeric"
              value={d.maxPerHour}
              onChange={(e) => set('maxPerHour', e.target.value)}
            />
          </Field>
          <Field id="c-company" label="Per company, per month" error={errors.perCompanyMonthlyLimit}>
            <Input
              id="c-company"
              inputMode="numeric"
              value={d.perCompanyMonthlyLimit}
              onChange={(e) => set('perCompanyMonthlyLimit', e.target.value)}
            />
          </Field>
        </div>
      </Panel>

      <Panel>
        <PanelHeader
          title="Active hours"
          description="Applications go out only inside this window, in your time zone."
        />
        <div className="grid gap-5 p-5 sm:grid-cols-3">
          <Field id="c-start" label="From">
            <Input
              id="c-start"
              type="time"
              value={d.activeHoursStart}
              onChange={(e) => set('activeHoursStart', e.target.value)}
            />
          </Field>
          <Field id="c-end" label="Until" error={errors.activeHoursEnd}>
            <Input
              id="c-end"
              type="time"
              value={d.activeHoursEnd}
              onChange={(e) => set('activeHoursEnd', e.target.value)}
            />
          </Field>
          <Field id="c-tz" label="Time zone">
            <Select id="c-tz" value={d.timezone} onChange={(v) => set('timezone', v)} options={zones} />
          </Field>
        </div>
      </Panel>

      <Panel>
        <PanelHeader title="Stop by itself" description="Ways the bot stops without you." />
        <div className="flex flex-col gap-5 p-5">
          <div className="flex items-center justify-between gap-4">
            <label htmlFor="c-offer" className="flex flex-col">
              <span className="text-sm font-medium">Stop on offer</span>
              <span className="text-[13px] text-muted">When you mark an application as Offer in History.</span>
            </label>
            <Switch id="c-offer" checked={d.autoStopOnOffer} onCheckedChange={(v) => set('autoStopOnOffer', v)} />
          </div>
          <Field
            id="c-total"
            label="Stop after this many applications"
            hint={`${c.usage.appliedTotal} sent so far. Empty means no limit.`}
            error={errors.autoStopAfterTotal}
            className="sm:max-w-xs"
          >
            <Input
              id="c-total"
              inputMode="numeric"
              placeholder="No limit"
              value={d.autoStopAfterTotal}
              onChange={(e) => set('autoStopAfterTotal', e.target.value)}
            />
          </Field>
        </div>
      </Panel>

      <div className="flex items-center justify-end gap-3">
        {dirty ? (
          <Button variant="ghost" onClick={() => setD(saved)}>
            Undo
          </Button>
        ) : null}
        <Button type="submit" variant="primary" disabled={!dirty || invalid} loading={update.isPending}>
          Save settings
        </Button>
      </div>
    </form>
  )
}
