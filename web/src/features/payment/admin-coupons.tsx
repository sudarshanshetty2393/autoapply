import { useQuery } from '@tanstack/react-query'
import { Plus, TicketPercent } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { cn } from '@/lib/cn'
import { formatDate } from '@/lib/format'
import { Button } from '@/ui/button'
import { Dialog, DialogContent } from '@/ui/dialog'
import { EmptyState, ErrorState } from '@/ui/empty-state'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'
import { Panel, PanelHeader } from '@/ui/panel'
import { Pill } from '@/ui/pill'
import { Skeleton } from '@/ui/skeleton'
import { Switch } from '@/ui/switch'
import { toast } from '@/ui/toaster'

import { type Coupon, couponsQuery, useSaveCoupon } from './queries'

/** Coupons: a percentage off, for a number of payments. */
export function AdminCoupons() {
  const all = useQuery(couponsQuery)
  const save = useSaveCoupon()
  const [editing, setEditing] = useState<Coupon | 'new'>()

  return (
    <Panel className="overflow-hidden">
      <PanelHeader
        title="Coupons"
        description="Each takes a percentage off any purchase. Only finished payments, test ones too, count as uses."
        action={
          <Button size="sm" onClick={() => setEditing('new')}>
            <Plus /> New coupon
          </Button>
        }
      />
      {all.isPending ? (
        <div className="p-5">
          <Skeleton className="h-28" />
        </div>
      ) : all.isError ? (
        <ErrorState message={errorMessage(all.error)} onRetry={() => void all.refetch()} />
      ) : all.data.length === 0 ? (
        <EmptyState
          icon={TicketPercent}
          title="No coupons yet"
          description="Make one with a name, a percentage and how many payments it is for."
        />
      ) : (
        <ul className="mt-4 divide-y divide-line border-t border-line">
          {all.data.map((c) => {
            const over = c.used >= c.maxUses
            return (
              <li key={c.id} className="flex flex-wrap items-center gap-x-4 gap-y-2 px-5 py-3.5">
                <div className={cn('flex min-w-0 flex-1 basis-52 flex-col', !c.active && 'opacity-70')}>
                  <span className="font-mono text-sm font-semibold">{c.code}</span>
                  <span className="text-[13px] text-muted">
                    {c.percentOff}% off · {c.used} of {c.maxUses} used
                    {c.held ? ` · ${c.held} paying now` : ''} · made {formatDate(c.createdAt)}
                  </span>
                </div>
                <Pill tone={over ? 'amber' : c.active ? 'good' : 'neutral'}>
                  {over ? 'Used up' : c.active ? 'Active' : 'Off'}
                </Pill>
                <Button size="sm" variant="ghost" aria-label={`Change ${c.code}`} onClick={() => setEditing(c)}>
                  Change
                </Button>
                <Switch
                  checked={c.active}
                  disabled={save.isPending}
                  aria-label={`${c.code} can be used`}
                  onCheckedChange={(active) =>
                    save.mutate(
                      { id: c.id, code: c.code, percentOff: c.percentOff, maxUses: c.maxUses, active },
                      {
                        onSuccess: () => toast.success(active ? `${c.code} can be used` : `${c.code} is off`),
                        onError: (e) => toast.error(errorMessage(e)),
                      },
                    )
                  }
                />
              </li>
            )
          })}
        </ul>
      )}
      <Dialog open={!!editing} onOpenChange={(o) => !o && setEditing(undefined)}>
        {editing ? (
          <CouponDialog coupon={editing === 'new' ? undefined : editing} onClose={() => setEditing(undefined)} />
        ) : null}
      </Dialog>
    </Panel>
  )
}

const whole = (s: string, max: number) => /^\d+$/.test(s) && Number(s) >= 1 && Number(s) <= max
const MAX_USES = 100_000

function CouponDialog({ coupon: c, onClose }: { coupon?: Coupon; onClose: () => void }) {
  const save = useSaveCoupon()
  const [code, setCode] = useState(c?.code ?? '')
  const [percent, setPercent] = useState(c ? String(c.percentOff) : '')
  const [uses, setUses] = useState(c ? String(c.maxUses) : '')
  const [tried, setTried] = useState(false)
  const locked = !!c && c.used + c.held > 0
  const codeOk = /^[A-Za-z0-9]{3,20}$/.test(code.trim())
  const percentOk = whole(percent, 99)
  const usesOk = whole(uses, MAX_USES)

  return (
    <DialogContent
      title={c ? `Change ${c.code}` : 'New coupon'}
      description={
        locked
          ? 'It has been used, so only the count can change.'
          : 'People type the name when they pay. It can be used right away.'
      }
    >
      <form
        className="flex flex-col gap-5"
        noValidate
        onSubmit={(e) => {
          e.preventDefault()
          setTried(true)
          if (!codeOk || !percentOk || !usesOk) return
          save.mutate(
            {
              id: c?.id,
              code: code.trim(),
              percentOff: Number(percent),
              maxUses: Number(uses),
              active: c?.active ?? true,
            },
            {
              onSuccess: (r) => {
                toast.success(`${r.code}: ${r.percentOff}% off, for ${r.maxUses} payments`)
                onClose()
              },
            },
          )
        }}
      >
        <Field
          id="coupon-code"
          label="Name"
          error={tried && !codeOk ? '3 to 20 letters and digits, no spaces' : undefined}
        >
          <Input
            id="coupon-code"
            autoComplete="off"
            spellCheck={false}
            maxLength={20}
            placeholder="FIRST10"
            className="font-mono uppercase placeholder:font-mono"
            disabled={locked}
            value={code}
            onChange={(e) => setCode(e.target.value)}
          />
        </Field>
        <div className="grid grid-cols-2 gap-4">
          <Field id="coupon-percent" label="Percent off" error={tried && !percentOk ? 'From 1 to 99' : undefined}>
            <Input
              id="coupon-percent"
              inputMode="numeric"
              placeholder="20"
              disabled={locked}
              value={percent}
              onChange={(e) => setPercent(e.target.value.trim())}
            />
          </Field>
          <Field id="coupon-uses" label="Count" error={tried && !usesOk ? 'From 1 to 1,00,000' : undefined}>
            <Input
              id="coupon-uses"
              inputMode="numeric"
              placeholder="10"
              value={uses}
              onChange={(e) => setUses(e.target.value.trim())}
            />
          </Field>
        </div>
        {save.isError ? (
          <p role="alert" className="text-[13px] text-bad">
            {errorMessage(save.error)}
          </p>
        ) : null}
        <div className="flex justify-end gap-2">
          <Button variant="ghost" type="button" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" variant="primary" loading={save.isPending}>
            {c ? 'Save' : 'Make coupon'}
          </Button>
        </div>
      </form>
    </DialogContent>
  )
}
