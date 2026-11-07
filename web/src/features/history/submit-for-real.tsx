import { useQuery } from '@tanstack/react-query'
import { Send, ShieldAlert } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { controlsQuery } from '@/features/controls/queries'
import { useSubmitNow } from '@/features/matches/queries'
import { Button } from '@/ui/button'
import { Dialog, DialogContent } from '@/ui/dialog'
import { toast } from '@/ui/toaster'

import type { ApplicationDetail } from './queries'

/**
 * "Submit for real" on a dry run that filled the whole form: the bot fills the form again and submits this one
 * job, even with dry run on. Needs the server's main switch on.
 */
export function SubmitForReal({ a }: { a: ApplicationDetail }) {
  const controls = useQuery(controlsQuery)
  const submit = useSubmitNow()
  const [open, setOpen] = useState(false)
  const serverOn = !!controls.data?.submitEnabled

  if (!controls.data) return null

  // the job was applied to since this dry run (by hand, or by the bot): nothing left to submit
  if (a.matchStatus === 'APPLIED')
    return (
      <Button variant="secondary" disabled title="You already applied to this job">
        <Send /> Already applied
      </Button>
    )

  // the match moved on since this dry run (it was re-run, rejected or expired); submit from its latest dry run
  if (a.matchStatus && a.matchStatus !== 'DRY_RUN') return null

  if (!serverOn)
    return (
      <Button variant="secondary" disabled title="Real submission is switched off on this server">
        <Send /> Submit for real
      </Button>
    )

  const go = () =>
    submit.mutate(a.matchId!, {
      onSuccess: () => {
        toast.success(`Submitting to ${a.company}: the result shows here and in Matches within a minute or two`)
        setOpen(false)
      },
      onError: (e) => toast.error(errorMessage(e)),
    })

  return (
    <>
      <Button variant="primary" onClick={() => setOpen(true)}>
        <Send /> Submit for real
      </Button>
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent
          title={`Apply to ${a.company} for real?`}
          description={`${a.jobTitle}, with your ${a.resume.name} resume (version ${a.resume.versionNo}).`}
          className="max-w-xl"
        >
          <ul className="flex flex-col gap-2 text-sm text-muted">
            <li className="flex gap-2">
              <ShieldAlert className="mt-0.5 size-4 shrink-0 text-amber" aria-hidden />
              The bot opens a fresh form, fills it the same way, checks every field and presses Submit. A sent
              application can't be taken back.
            </li>
            <li className="flex gap-2">
              <ShieldAlert className="mt-0.5 size-4 shrink-0 text-amber" aria-hidden />
              If the site shows a CAPTCHA, an email code or a form error, nothing is sent and the job moves to Apply by
              hand. If there's no clear answer, it counts as sent and is never retried: check your email.
            </li>
          </ul>
          <div className="max-h-[40dvh] overflow-y-auto rounded-xl border border-line">
            <dl className="flex flex-col divide-y divide-line">
              {a.answers.map((f, i) => (
                <div
                  key={`${f.label}-${i}`}
                  className="grid grid-cols-[minmax(0,1fr)_minmax(0,1fr)] gap-3 px-3.5 py-2 text-[13px]"
                >
                  <dt className="text-muted">{f.label}</dt>
                  <dd className="break-words">{f.value || '—'}</dd>
                </div>
              ))}
            </dl>
          </div>
          <div className="flex justify-end gap-2">
            <Button variant="ghost" onClick={() => setOpen(false)}>
              Not now
            </Button>
            <Button variant="danger" loading={submit.isPending} onClick={go}>
              Submit application
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </>
  )
}
