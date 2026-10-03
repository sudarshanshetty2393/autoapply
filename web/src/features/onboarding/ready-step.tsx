import { useNavigate } from '@tanstack/react-router'
import { CheckCircle2, Circle, Play, ShieldCheck } from 'lucide-react'

import { errorMessage, type Schemas } from '@/api/client'
import { useStart } from '@/features/controls/queries'
import { Button } from '@/ui/button'
import { Panel } from '@/ui/panel'
import { toast } from '@/ui/toaster'

import { STEPS, type StepKey, stepDone } from './steps'

export function ReadyStep({
  status,
  onGoTo,
}: {
  status: Schemas['onboarding.StatusResponse'] | undefined
  onGoTo: (k: StepKey) => void
}) {
  const navigate = useNavigate()
  const start = useStart()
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

      <div className="flex gap-3 rounded-panel border border-accent/30 bg-accent-soft/50 p-5">
        <ShieldCheck className="mt-0.5 size-5 shrink-0 text-accent" aria-hidden />
        <div className="flex flex-col gap-1 text-sm">
          <p className="font-medium">Dry run is on</p>
          <p className="text-muted">
            AutoApply fills each form, checks it and saves a screenshot, but never presses Submit. Review a few dry runs
            in History before you switch it off in Settings.
          </p>
        </div>
      </div>

      <div className="flex flex-wrap items-center justify-end gap-3 border-t border-line pt-6">
        <Button variant="ghost" onClick={() => void navigate({ to: '/' })}>
          Go to the dashboard
        </Button>
        <Button
          variant="primary"
          size="lg"
          disabled={!ready}
          loading={start.isPending}
          onClick={() =>
            start.mutate(undefined, {
              onSuccess: () => {
                toast.success('Applying started', { description: 'Dry run: nothing is submitted.' })
                void navigate({ to: '/' })
              },
              onError: (err) => toast.error(errorMessage(err)),
            })
          }
        >
          <Play /> Start applying
        </Button>
      </div>
      {!ready ? <p className="-mt-3 text-right text-[13px] text-faint">Finish the steps above to start.</p> : null}
    </div>
  )
}
