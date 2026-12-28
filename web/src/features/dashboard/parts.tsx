import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { format, parseISO } from 'date-fns'
import {
  ArrowRight,
  Check,
  Clock,
  Inbox,
  MessageCircleQuestion,
  Pause,
  Play,
  Radar,
  Square,
  X,
  Lock,
} from 'lucide-react'
import { AnimatePresence, motion, useReducedMotion } from 'motion/react'
import { useEffect, useState } from 'react'
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'

import { api, errorMessage, unwrap } from '@/api/client'
import { approveLabel, useApprovedToast, useBot } from '@/features/bot/use-bot'
import { DryRunBadge } from '@/features/controls/master-switch'
import { startBlocked } from '@/features/controls/start-gate'
import { useMasterSwitch } from '@/features/controls/use-master-switch'
import { reasonOf } from '@/features/manual/reasons'
import { lockedTitle } from '@/features/plan/text'
import { cn } from '@/lib/cn'
import { formatWhen } from '@/lib/format'
import { countdown, useNow } from '@/lib/use-now'
import { Button } from '@/ui/button'
import { EmptyState } from '@/ui/empty-state'
import { Monogram } from '@/ui/monogram'
import { Panel, PanelHeader } from '@/ui/panel'
import { Pill } from '@/ui/pill'
import { toast } from '@/ui/toaster'
import { Tooltip as Tip } from '@/ui/tooltip'
import { SetupGapState } from '@/features/onboarding/setup-gap'

import { type Dashboard, dashboardQuery } from './queries'

/** Counts up from 0 once when it first appears (skipped with reduced motion). */
export function CountUp({ value, className }: { value: number; className?: string }) {
  const reduce = useReducedMotion()
  const [shown, setShown] = useState(reduce ? value : 0)

  useEffect(() => {
    if (reduce) return
    const from = 0
    const start = performance.now()
    let raf = 0
    const tick = (now: number) => {
      const t = Math.min(1, (now - start) / 700)
      setShown(Math.round(from + (value - from) * (1 - Math.pow(1 - t, 3))))
      if (t < 1) raf = requestAnimationFrame(tick)
    }
    raf = requestAnimationFrame(tick)
    return () => cancelAnimationFrame(raf)
  }, [value, reduce])

  return <span className={cn('tabular-nums', className)}>{reduce ? value : shown}</span>
}

const minutesOf = (hhmm: string) => {
  const [h, m] = hhmm.split(':').map(Number)
  return (h ?? 0) * 60 + (m ?? 0)
}

/** A 24-hour bar: the active window highlighted, a tick at the current time in the user's timezone. */
function DayBar({ start, end, timezone }: { start: string; end: string; timezone: string }) {
  const now = useNow(60_000)
  const local = new Date(new Date(now).toLocaleString('en-US', { timeZone: timezone }))
  const nowMin = local.getHours() * 60 + local.getMinutes()
  const s = minutesOf(start)
  const e = minutesOf(end)
  const pct = (m: number) => `${(m / 1440) * 100}%`
  const segments =
    s < e
      ? [[s, e]]
      : [
          [s, 1440],
          [0, e],
        ]

  return (
    <div className="flex flex-col gap-1.5">
      <div className="relative h-2 rounded-full bg-raised" aria-hidden>
        {segments.map(([a, b]) => (
          <span
            key={a}
            className="absolute inset-y-0 rounded-full bg-good/45"
            style={{ left: pct(a!), width: pct(b! - a!) }}
          />
        ))}
        <span className="absolute -top-1 h-4 w-0.5 rounded bg-fg" style={{ left: pct(nowMin) }} />
      </div>
      <div className="flex justify-between font-mono text-[10.5px] text-faint">
        <span>00</span>
        <span>06</span>
        <span>12</span>
        <span>18</span>
        <span>24</span>
      </div>
    </div>
  )
}

function Meter({ label, used, limit }: { label: string; used: number; limit: number }) {
  const ratio = limit > 0 ? Math.min(1, used / limit) : 0
  return (
    <div className="flex flex-col gap-1.5">
      <div className="flex items-baseline justify-between text-[13px]">
        <span className="text-muted">{label}</span>
        <span className="font-mono tabular-nums">
          {used}
          <span className="text-faint"> / {limit}</span>
        </span>
      </div>
      <div className="h-1.5 overflow-hidden rounded-full bg-raised">
        <motion.span
          className={cn('block h-full rounded-full', ratio >= 1 ? 'bg-amber' : 'bg-accent')}
          initial={{ width: 0 }}
          animate={{ width: `${ratio * 100}%` }}
          transition={{ duration: 0.6, ease: [0.2, 0.8, 0.2, 1] }}
        />
      </div>
    </div>
  )
}

const sentence = (s: string) => (s ? s[0]!.toUpperCase() + s.slice(1) : s)

const STATE_TITLE = { RUNNING: 'Running', PAUSED: 'Paused', STOPPED: 'Stopped' } as const

// The line under the big state word. The server's reason often just repeats it ("stopped", "stopped: stopped
// by you"), so then say what to do instead.
function stateLine(state: string, reason: string) {
  const rest = reason.replace(/^(stopped|paused): /i, '').trim()
  if (rest && !/^(stopped|paused)( by you)?\.?$/i.test(rest)) return sentence(rest)
  return state === 'PAUSED'
    ? 'Matches keep coming in; nothing is applied until you start again.'
    : 'Nothing is applied until you press Start.'
}

export function SwitchPanel({ data }: { data: Dashboard }) {
  const c = data.controls
  const sw = useMasterSwitch()
  const blocked = startBlocked(c)
  const now = useNow(1000)
  const next = data.nextApplyAt ? parseISO(data.nextApplyAt).getTime() : null

  const line =
    c.state === 'RUNNING' && c.canRun.allowed
      ? next && next > now
        ? `Next application ${countdown(next, now)}`
        : 'Looking for the next application'
      : stateLine(c.state, c.canRun.reason)

  return (
    <Panel className="relative overflow-hidden">
      <div
        aria-hidden
        className={cn(
          'pointer-events-none absolute -top-24 -left-24 size-72 rounded-full blur-3xl',
          c.state === 'RUNNING' ? 'bg-good/10' : c.state === 'PAUSED' ? 'bg-amber/10' : 'bg-faint/10',
        )}
      />
      <div className="relative grid gap-6 p-6 lg:grid-cols-[minmax(0,1.3fr)_minmax(0,1fr)] lg:gap-10">
        <div className="flex flex-col gap-5">
          <div className="flex flex-wrap items-center gap-2">
            <span className="text-[11px] font-medium tracking-[0.14em] text-muted uppercase">Master switch</span>
            <DryRunBadge dryRun={c.dryRun} />
          </div>
          <div className="flex flex-col gap-2">
            <p className="flex items-center gap-3 font-display text-[40px] leading-none font-extrabold tracking-tight">
              <span
                aria-hidden
                className={cn(
                  'size-3 rounded-full',
                  c.state === 'RUNNING'
                    ? 'animate-pulse-dot bg-good text-good'
                    : c.state === 'PAUSED'
                      ? 'bg-amber'
                      : 'bg-faint',
                )}
              />
              {STATE_TITLE[c.state]}
            </p>
            <p className="text-[15px] text-muted" aria-live="polite">
              {line}
            </p>
          </div>
          {c.state !== 'RUNNING' && blocked ? (
            <div
              id="start-blocked"
              className="flex flex-wrap items-center gap-3 rounded-xl border border-amber/30 bg-amber-soft/50 px-4 py-3 text-[13.5px]"
            >
              <Clock className="size-4 shrink-0 text-amber" aria-hidden />
              <p className="min-w-0 flex-1">{blocked}</p>
              <Button asChild size="sm" variant="secondary">
                <Link to="/settings">Change active hours</Link>
              </Button>
            </div>
          ) : null}
          <div className="flex flex-wrap gap-2">
            {c.state !== 'RUNNING' ? (
              <Button
                variant="primary"
                onClick={sw.start}
                loading={sw.starting}
                disabled={!!blocked}
                aria-describedby={blocked ? 'start-blocked' : undefined}
              >
                <Play /> Start
              </Button>
            ) : null}
            {c.state === 'RUNNING' ? (
              <Button variant="secondary" onClick={sw.openPause}>
                <Pause /> Pause…
              </Button>
            ) : null}
            {c.state !== 'STOPPED' ? (
              <Button variant="ghost" onClick={sw.openStop}>
                <Square /> Stop…
              </Button>
            ) : null}
          </div>
        </div>
        <div className="flex flex-col gap-4 rounded-xl border border-line bg-raised/40 p-4">
          <Meter label="Today" used={c.usage.appliedToday} limit={c.dailyLimit} />
          <Meter label="This hour" used={c.usage.appliedThisHour} limit={c.maxPerHour} />
          <div className="flex flex-col gap-2">
            <div className="flex items-baseline justify-between text-[13px]">
              <span className="text-muted">Active hours</span>
              <span className="font-mono text-[12.5px]">
                {c.activeHoursStart}–{c.activeHoursEnd}
              </span>
            </div>
            <DayBar start={c.activeHoursStart} end={c.activeHoursEnd} timezone={c.timezone} />
          </div>
        </div>
      </div>
      {sw.dialogs}
    </Panel>
  )
}

export function Pipeline({ data }: { data: Dashboard }) {
  const bot = useBot()
  const stages = [
    { label: 'Matched today', value: data.today.matched, tone: 'bg-faint', to: '/matches' },
    { label: 'Waiting for review', value: data.waiting.review, tone: 'bg-accent', to: '/matches' },
    bot
      ? { label: 'In the apply queue', value: data.waiting.queued, tone: 'bg-amber', to: '/matches' }
      : { label: 'To apply by hand', value: data.waiting.queue, tone: 'bg-amber', to: '/manual' },
    {
      label: 'Applied today',
      value: data.today.applied + (bot ? data.today.dryRuns : 0),
      tone: 'bg-good',
      to: '/history',
    },
  ] as const
  const total = Math.max(
    1,
    stages.reduce((n, s) => n + s.value, 0),
  )

  return (
    <Panel className="flex flex-col gap-4 p-5">
      <div className="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
        <h2 className="text-[15px] font-semibold">Today's pipeline</h2>
        {bot && data.today.dryRuns ? (
          <span className="text-xs text-muted">{data.today.dryRuns} of today's were dry runs</span>
        ) : null}
      </div>
      <div className="flex h-2 gap-1 overflow-hidden rounded-full bg-raised" aria-hidden>
        {stages.every((s) => s.value === 0)
          ? null
          : stages.map((s) => (
              <motion.span
                key={s.label}
                className={cn('h-full rounded-full', s.tone)}
                initial={{ flexGrow: 0 }}
                animate={{ flexGrow: s.value / total || 0.0001 }}
                transition={{ duration: 0.7, ease: [0.2, 0.8, 0.2, 1] }}
              />
            ))}
      </div>
      <div className="grid grid-cols-2 gap-x-6 gap-y-4 sm:grid-cols-4">
        {stages.map((s, i) => (
          <Link key={s.label} to={s.to} className="group flex min-w-0 flex-col gap-1">
            <span className="flex items-center gap-2 text-[12.5px] text-muted group-hover:text-fg">
              <span aria-hidden className={cn('size-2 rounded-sm', s.tone)} />
              {s.label}
              {i < stages.length - 1 ? <ArrowRight className="hidden size-3 text-faint sm:inline" aria-hidden /> : null}
            </span>
            <CountUp value={s.value} className="font-display text-[30px] leading-none font-bold" />
          </Link>
        ))}
      </div>
    </Panel>
  )
}

/** Approve or reject straight from the dashboard; the row disappears at once and comes back if the server refuses. */
function useReviewDecision() {
  const qc = useQueryClient()
  const bot = useBot()
  const approved = useApprovedToast()
  return useMutation({
    mutationFn: ({ id, approve }: { id: string; approve: boolean }) =>
      approve
        ? unwrap(api.POST('/api/v1/jobs/matched/{id}/approve', { params: { path: { id } }, body: {} }))
        : unwrap(api.POST('/api/v1/jobs/matched/{id}/reject', { params: { path: { id } } })),
    onMutate: async ({ id, approve }) => {
      await qc.cancelQueries({ queryKey: dashboardQuery.queryKey })
      const before = qc.getQueryData(dashboardQuery.queryKey)
      if (before) {
        qc.setQueryData(dashboardQuery.queryKey, {
          ...before,
          review: before.review.filter((m) => m.id !== id),
          waiting: {
            ...before.waiting,
            review: Math.max(0, before.waiting.review - 1),
            [bot ? 'queued' : 'queue']: before.waiting[bot ? 'queued' : 'queue'] + (approve ? 1 : 0),
          },
        })
      }
      return { before }
    },
    onError: (err, _v, ctx) => {
      if (ctx?.before) qc.setQueryData(dashboardQuery.queryKey, ctx.before)
      toast.error(errorMessage(err))
    },
    onSuccess: (_d, { approve }) => (approve ? approved() : toast.success('Rejected')),
    onSettled: () => {
      void qc.invalidateQueries({ queryKey: ['dashboard'] })
      void qc.invalidateQueries({ queryKey: ['matches'] })
      void qc.invalidateQueries({ queryKey: ['manual'] })
    },
  })
}

export function ReviewCard({ data }: { data: Dashboard }) {
  const bot = useBot()
  const decide = useReviewDecision()
  const reduce = useReducedMotion()

  return (
    <Panel className="flex flex-col">
      <PanelHeader
        title="Ready for review"
        description={data.waiting.review ? `${data.waiting.review} matches wait for your decision` : undefined}
        action={
          data.waiting.review ? (
            <Button asChild variant="ghost" size="sm">
              <Link to="/matches">
                Review all <ArrowRight />
              </Link>
            </Button>
          ) : null
        }
      />
      {data.review.length === 0 ? (
        <SetupGapState
          fallback={
            <EmptyState
              icon={Radar}
              title="Nothing to review"
              description="New matches appear here as companies post jobs that pass your filters."
            />
          }
        />
      ) : (
        <ul className="flex flex-col px-2 pt-3 pb-2">
          <AnimatePresence initial={false}>
            {data.review.map((m) => (
              <motion.li
                key={m.id}
                layout={!reduce}
                exit={reduce ? undefined : { opacity: 0, x: 24, transition: { duration: 0.18 } }}
                className="flex items-center gap-3 rounded-xl px-3 py-2.5 hover:bg-raised/60"
              >
                {m.locked ? (
                  <span className="grid size-10 shrink-0 place-items-center rounded-xl bg-raised text-muted">
                    <Lock className="size-4" aria-hidden />
                  </span>
                ) : (
                  <Monogram name={m.company} className="size-10" />
                )}
                <Link to="/matches" search={m.locked ? { id: m.id } : {}} className="min-w-0 flex-1">
                  <p className="truncate text-sm font-medium">{m.locked ? lockedTitle(m.kind) : m.title}</p>
                  <p className="truncate text-[12.5px] text-muted">
                    {m.locked
                      ? [m.cities.slice(0, 2).join(' / '), 'open to see the company'].filter(Boolean).join(' · ')
                      : `${m.company} · ${m.reason}`}
                  </p>
                </Link>
                <div className={cn('flex shrink-0 gap-1', m.locked && 'hidden')}>
                  <Tip content="Reject">
                    <Button
                      variant="ghost"
                      size="icon-sm"
                      aria-label={`Reject ${m.title} at ${m.company}`}
                      onClick={() => decide.mutate({ id: m.id, approve: false })}
                    >
                      <X />
                    </Button>
                  </Tip>
                  <Tip content={approveLabel(bot)}>
                    <Button
                      variant="good"
                      size="icon-sm"
                      aria-label={`Approve ${m.title} at ${m.company}`}
                      onClick={() => decide.mutate({ id: m.id, approve: true })}
                    >
                      <Check />
                    </Button>
                  </Tip>
                </div>
              </motion.li>
            ))}
          </AnimatePresence>
        </ul>
      )}
    </Panel>
  )
}

export function NeedsYouCard({ data }: { data: Dashboard }) {
  const bot = useBot()
  const questions = bot ? data.waiting.questions : 0
  const nothing = data.waiting.queue === 0 && questions === 0

  return (
    <Panel className="flex flex-col">
      <PanelHeader
        title={bot ? 'Needs you' : 'Apply by hand'}
        description={
          nothing
            ? undefined
            : bot
              ? 'Jobs to apply to by hand, and questions only you can answer'
              : 'Jobs you approved, with your resume and answers ready'
        }
      />
      {nothing ? (
        <EmptyState
          icon={Inbox}
          title="All clear"
          description={
            bot
              ? "Jobs the bot can't submit itself land here, along with questions it couldn't answer."
              : 'Approve a job in Matches and it lands here, ready to apply to.'
          }
        />
      ) : (
        <div className="flex flex-col gap-1 px-2 pt-3 pb-2">
          {questions ? (
            <Link to="/questions" className="flex items-center gap-3 rounded-xl px-3 py-2.5 hover:bg-raised/60">
              <span className="grid size-10 shrink-0 place-items-center rounded-xl bg-amber-soft text-amber">
                <MessageCircleQuestion className="size-[18px]" aria-hidden />
              </span>
              <span className="min-w-0 flex-1 text-sm">
                <span className="font-medium">
                  {questions} question{questions === 1 ? '' : 's'} to answer
                </span>
                <span className="block text-[12.5px] text-muted">Each answer is reused on every future form.</span>
              </span>
              <ArrowRight className="size-4 shrink-0 text-faint" aria-hidden />
            </Link>
          ) : null}
          {data.queue.map((q) => (
            <Link
              key={q.id}
              to="/manual"
              search={{ id: q.id }}
              className="flex items-center gap-3 rounded-xl px-3 py-2.5 hover:bg-raised/60"
            >
              <span className="grid size-10 shrink-0 place-items-center rounded-xl bg-raised text-muted">
                <Inbox className="size-[18px]" aria-hidden />
              </span>
              <span className="min-w-0 flex-1">
                <span className="block truncate text-sm font-medium">{q.title}</span>
                <span className="block truncate text-[12.5px] text-muted">
                  {q.company} · {formatWhen(q.at)}
                </span>
              </span>
              {bot ? <Pill tone="amber">{reasonOf(q.reason, bot)?.label ?? q.reason}</Pill> : null}
            </Link>
          ))}
        </div>
      )}
    </Panel>
  )
}

export function ActivityChart({ data }: { data: Dashboard }) {
  const bot = useBot()
  const rows = data.days.map((d) => ({ ...d, dryRuns: bot ? d.dryRuns : 0, label: format(parseISO(d.date), 'd MMM') }))
  const total = rows.reduce((n, d) => n + d.applied + d.dryRuns, 0)

  return (
    <Panel className="flex flex-col gap-2 pb-3">
      <PanelHeader title="Applications" description={`Last ${rows.length} days · ${total} in total`} />
      <figure className="m-0 h-[220px] px-2">
        <figcaption className="sr-only">{`Applications per day for the last ${rows.length} days, ${total} in total`}</figcaption>
        <ResponsiveContainer width="100%" height="100%">
          <BarChart data={rows} margin={{ top: 12, right: 12, bottom: 0, left: -18 }} barCategoryGap="28%">
            <CartesianGrid vertical={false} stroke="var(--line)" strokeDasharray="2 6" />
            <XAxis
              dataKey="label"
              tickLine={false}
              axisLine={false}
              tick={{ fill: 'var(--faint)', fontSize: 11 }}
              interval="preserveStartEnd"
              minTickGap={18}
            />
            <YAxis
              allowDecimals={false}
              tickLine={false}
              axisLine={false}
              tick={{ fill: 'var(--faint)', fontSize: 11 }}
              width={44}
            />
            <Tooltip
              cursor={{ fill: 'var(--raised)', opacity: 0.6 }}
              contentStyle={{
                background: 'var(--overlay)',
                border: '1px solid var(--line)',
                borderRadius: 10,
                fontSize: 12,
                color: 'var(--fg)',
              }}
              labelStyle={{ color: 'var(--muted)' }}
            />
            {bot ? (
              <Bar
                dataKey="dryRuns"
                name="Dry runs"
                stackId="a"
                fill="var(--accent-soft)"
                stroke="var(--accent)"
                strokeOpacity={0.5}
                radius={[0, 0, 3, 3]}
              />
            ) : null}
            <Bar dataKey="applied" name="Applied" stackId="a" fill="var(--accent)" radius={[3, 3, 0, 0]} />
          </BarChart>
        </ResponsiveContainer>
      </figure>
      {bot ? (
        <div className="flex gap-4 px-5 text-xs text-muted">
          <span className="flex items-center gap-1.5">
            <span aria-hidden className="size-2.5 rounded-sm bg-accent" /> Applied
          </span>
          <span className="flex items-center gap-1.5">
            <span aria-hidden className="size-2.5 rounded-sm border border-accent/50 bg-accent-soft" /> Dry runs
          </span>
        </div>
      ) : null}
    </Panel>
  )
}

export function RecentCard({ data }: { data: Dashboard }) {
  const bot = useBot()
  const recent = data.recent.filter((a) => bot || !a.isDryRun)
  return (
    <Panel className="flex flex-col">
      <PanelHeader
        title="Recent applications"
        action={
          recent.length ? (
            <Button asChild variant="ghost" size="sm">
              <Link to="/history">
                History <ArrowRight />
              </Link>
            </Button>
          ) : null
        }
      />
      {recent.length === 0 ? (
        <EmptyState
          icon={Check}
          title="No applications yet"
          description={
            bot
              ? 'Dry runs and real applications show up here with their screenshots and answers.'
              : 'Jobs you apply to show up here, with the resume and answers you used.'
          }
        />
      ) : (
        <ul className="flex flex-col px-2 pt-3 pb-2">
          {recent.map((a) => (
            <li key={a.id}>
              <Link to="/history" className="flex items-center gap-3 rounded-xl px-3 py-2.5 hover:bg-raised/60">
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-sm font-medium">{a.title}</span>
                  <span className="block truncate text-[12.5px] text-muted">
                    {a.company} · {formatWhen(a.appliedAt)}
                  </span>
                </span>
                {a.isDryRun ? (
                  <Pill tone="accent">Dry run</Pill>
                ) : (
                  <Pill tone="good">{a.status.replace('_', ' ').toLowerCase()}</Pill>
                )}
              </Link>
            </li>
          ))}
        </ul>
      )}
    </Panel>
  )
}
