import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { PLAN_LABEL } from '@/features/plan/text'
import { formatDate } from '@/lib/format'
import { Button } from '@/ui/button'
import { Dialog, DialogContent } from '@/ui/dialog'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'
import { Segmented } from '@/ui/segmented'
import { toast } from '@/ui/toaster'

import { type AdminUser, type PlanName, userPlansQuery, useSetPlan } from './queries'

const PLANS = ['FREE', 'PRO', 'PRO_PLUS'].map((value) => ({ value, label: PLAN_LABEL[value]! }))

/** The user's plan, and a dialog to give them another one for some days. */
export function UserPlan({ user }: { user: AdminUser }) {
  const mine = useQuery(userPlansQuery).data?.find((p) => p.userId === user.id)
  const set = useSetPlan()
  const [open, setOpen] = useState(false)
  const [plan, setPlan] = useState('PRO')
  const [days, setDays] = useState('30')
  const n = Number(days)
  const valid = Number.isInteger(n) && n >= 1 && n <= 366
  if (!mine) return null

  const label = mine.everything ? 'Everything' : PLAN_LABEL[mine.plan]
  const save = (next: PlanName | undefined, forDays: number) =>
    set.mutate(
      { id: user.id, plan: next, days: forDays },
      {
        onSuccess: (r) => {
          setOpen(false)
          toast.success(
            next ? `${user.email} is on ${PLAN_LABEL[r.plan]} for ${forDays} days` : `${user.email}'s plan has ended`,
          )
        },
        onError: (e) => toast.error(errorMessage(e)),
      },
    )

  return (
    <>
      <Button size="sm" aria-label={`Plan of ${user.email}: ${label}`} onClick={() => setOpen(true)}>
        {label}
        {mine.endsAt ? <span className="text-muted">until {formatDate(mine.endsAt)}</span> : null}
      </Button>
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent
          title="Give a plan"
          description={
            user.role === 'ADMIN'
              ? 'An admin has everything open. Give one a plan to see the app as someone on that plan does.'
              : `For ${user.email}, starting now. No payment is taken.`
          }
        >
          <form
            className="flex flex-col gap-5"
            onSubmit={(e) => {
              e.preventDefault()
              save(plan as PlanName, n)
            }}
          >
            <Field id="plan-name" label="Plan">
              <Segmented label="Plan" value={plan} onChange={setPlan} options={PLANS} className="self-start" />
            </Field>
            <Field id="plan-days" label="Days" error={valid ? undefined : 'From 1 to 366 days'}>
              <Input
                id="plan-days"
                type="number"
                min={1}
                max={366}
                value={days}
                onChange={(e) => setDays(e.target.value)}
              />
            </Field>
            <div className="flex flex-wrap justify-end gap-2">
              {mine.endsAt ? (
                <Button
                  variant="danger"
                  className="mr-auto"
                  disabled={set.isPending}
                  onClick={() => save(undefined, 0)}
                >
                  End it now
                </Button>
              ) : null}
              <Button variant="ghost" onClick={() => setOpen(false)}>
                Cancel
              </Button>
              <Button type="submit" variant="primary" disabled={!valid} loading={set.isPending}>
                Give plan
              </Button>
            </div>
          </form>
        </DialogContent>
      </Dialog>
    </>
  )
}
