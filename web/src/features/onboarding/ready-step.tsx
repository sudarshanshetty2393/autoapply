import { useNavigate } from '@tanstack/react-router'
import { ArrowRight, CheckCircle2, Circle, Power, ShieldCheck } from 'lucide-react'

import type { Schemas } from '@/api/client'
import { useBot } from '@/features/bot/use-bot'
import { Button } from '@/ui/button'
import { Panel } from '@/ui/panel'

import { STEPS, type StepKey, stepDone } from './steps'

const NEXT = (bot: boolean) => [
  {
    title: 'Matching starts right away',
    body: 'Your search runs against the jobs already collected, so first matches usually show up within minutes.',
  },
  {
    title: 'New openings every few hours',
    body: 'Every company’s careers page is checked again through the day, and new jobs are matched as they appear.',
  },
  {
    title: 'You stay in control',
    body: bot
      ? 'Matches wait for your review (or go to the queue, if you chose that). Jobs the bot can’t fill go to Apply by hand.'
      : 'Matches wait for your review. The ones you approve go to Apply by hand, with your resume and answers ready to fill in.',
  },
]

export function ReadyStep({
  status,
  onGoTo,
}: {
  status: Schemas['onboarding.StatusResponse'] | undefined
  onGoTo: (k: StepKey) => void
}) {
  const navigate = useNavigate()
  const bot = useBot()
  const ready = !!status?.complete

  return (
    <div className="flex flex-col gap-6">
      <Panel className="flex flex-col divide-y divide-line">
        {STEPS.filter((s) => s.key !== 'ready').map((s) => {
          const done = stepDone(s.key, status)
          return (
            <div key={s.key} className="flex items-center gap-3 px-5 py-3.5">
              {done ? (
                <CheckCircle2 className="size-5 text-good" aria-hidden />
              ) : (
                <Circle className="size-5 text-faint" aria-hidden />
              )}
              <span className="flex-1 text-sm">
                {s.title}
                {!done && s.optional ? <span className="ml-2 text-xs text-faint">Skipped</span> : null}
              </span>
              {!done ? (
                <Button size="sm" variant="ghost" onClick={() => onGoTo(s.key)}>
                  {s.optional ? 'Set up' : 'Finish'}
                </Button>
              ) : null}
            </div>
          )
        })}
      </Panel>

      <Panel className="flex flex-col gap-4 p-5">
        <p className="text-sm font-medium">What happens next</p>
        <ol className="flex flex-col gap-3">
          {NEXT(bot).map((n, i) => (
            <li key={n.title} className="flex gap-3 text-sm">
              <span className="grid size-6 shrink-0 place-items-center rounded-full bg-accent-soft font-mono text-[11px] text-accent">
                {i + 1}
              </span>
              <span className="flex flex-col gap-0.5">
                <span className="font-medium">{n.title}</span>
                <span className="text-muted">{n.body}</span>
              </span>
            </li>
          ))}
        </ol>
      </Panel>

      {bot ? (
        <>
          <div className="flex gap-3 rounded-panel border border-accent/30 bg-accent-soft/50 p-5">
            <ShieldCheck className="mt-0.5 size-5 shrink-0 text-accent" aria-hidden />
            <div className="flex flex-col gap-1 text-sm">
              <p className="font-medium">Dry run is on</p>
              <p className="text-muted">
                JobStride fills each form, checks it and saves a screenshot, but never presses Submit. Review a few dry
                runs in History before you switch it off in Settings.
              </p>
            </div>
          </div>

          <div className="flex gap-3 rounded-panel border border-line bg-surface p-5">
            <Power className="mt-0.5 size-5 shrink-0 text-muted" aria-hidden />
            <div className="flex flex-col gap-1 text-sm">
              <p className="font-medium">Applying stays off until you turn it on</p>
              <p className="text-muted">
                Matches start coming in now. When you're ready, press Start on the dashboard; it only runs inside your
                active hours, which you can change in Settings.
              </p>
            </div>
          </div>
        </>
      ) : null}

      <div className="flex flex-wrap items-center justify-end gap-3 border-t border-line pt-6">
        <Button variant="primary" size="lg" disabled={!ready} onClick={() => void navigate({ to: '/' })}>
          Go to the dashboard <ArrowRight />
        </Button>
      </div>
      {!ready ? <p className="-mt-3 text-right text-[13px] text-faint">Finish the steps above to continue.</p> : null}
    </div>
  )
}
