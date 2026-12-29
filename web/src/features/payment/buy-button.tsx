import { useQuery } from '@tanstack/react-query'
import { Lock } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { formatInr } from '@/features/auth/plans'
import { profileQuery } from '@/features/profile/queries'
import { Button } from '@/ui/button'
import { Dialog, DialogContent } from '@/ui/dialog'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'

import { type Offer, type Offers, offersQuery, usePay } from './queries'
import { mobileOf, offerText, PRODUCT, whatText } from './text'

/** Buys one thing. Says "Not on sale yet" while the server doesn't sell to this user. */
export function BuyButton({ product }: { product: Offer['product'] }) {
  const offers = useQuery(offersQuery).data
  const [open, setOpen] = useState(false)
  const name = PRODUCT[product]
  const offer = offers?.offers.find((o) => o.product === product)

  if (!offers?.enabled || !offer)
    return (
      <Button disabled aria-label={`${name} is not on sale yet`}>
        {offers ? 'Not on sale yet' : name}
      </Button>
    )
  if (offer.refused) return <p className="py-2.5 text-[13px] text-muted">{offer.refused}</p>

  const label = {
    NEW: `Get ${name}`,
    RENEW: `Add ${offer.days} days`,
    UPGRADE: `Move to ${name} for ${formatInr(offer.amountInr)}`,
    CREDITS: 'Buy the pack',
  }[offer.kind]
  return (
    <>
      <Button variant={offer.kind === 'RENEW' ? 'secondary' : 'primary'} onClick={() => setOpen(true)}>
        {label}
      </Button>
      <Dialog open={open} onOpenChange={setOpen}>
        {open ? <PayDialog offer={offer} offers={offers} /> : null}
      </Dialog>
    </>
  )
}

function PayDialog({ offer, offers }: { offer: Offer; offers: Offers }) {
  const pay = usePay()
  const saved = useQuery(profileQuery).data?.personal.phone
  const [typed, setTyped] = useState<string>()
  const [tried, setTried] = useState(false)
  const phone = typed ?? (saved?.countryCode === '+91' ? saved.number : '')
  const mobile = mobileOf(phone)

  return (
    <DialogContent
      title={whatText(offer)}
      description={offerText(offer, { tailoring: offers.packTailoring, referrals: offers.packReferrals })}
    >
      <form
        className="flex flex-col gap-5"
        onSubmit={(e) => {
          e.preventDefault()
          setTried(true)
          if (mobile) pay.mutate({ product: offer.product, amountInr: offer.amountInr, phone: mobile })
        }}
      >
        <p className="flex items-baseline justify-between gap-3 border-y border-line py-4">
          <span className="text-sm text-muted">You pay once</span>
          <b className="font-display text-[28px] leading-none font-bold tabular-nums">{formatInr(offer.amountInr)}</b>
        </p>
        <Field
          id="pay-phone"
          label="Mobile number"
          hint="Cashfree, which takes the payment, needs it for UPI and your bank’s checks."
          error={tried && !mobile ? 'Enter a 10-digit Indian mobile number' : undefined}
        >
          <Input
            id="pay-phone"
            type="tel"
            inputMode="numeric"
            autoComplete="tel-national"
            aria-invalid={tried && !mobile}
            value={phone}
            onChange={(e) => setTyped(e.target.value)}
          />
        </Field>
        {offers.test ? (
          <p className="rounded-xl border border-amber/40 bg-amber-soft px-4 py-3 text-[13px]">
            Test mode: no money moves. Only admins see this.
          </p>
        ) : null}
        {pay.isError ? (
          <p role="alert" className="text-[13px] text-bad">
            {errorMessage(pay.error)}
          </p>
        ) : null}
        <div className="flex flex-col gap-2.5">
          <Button type="submit" variant="primary" size="lg" loading={pay.isPending || pay.isSuccess}>
            {pay.isPending || pay.isSuccess ? null : <Lock />} Pay {formatInr(offer.amountInr)}
          </Button>
          <p className="text-center text-[13px] text-muted">
            <b className="font-medium text-fg">Purchases are final, no refunds.</b> By paying you agree to the{' '}
            <a href="/terms" target="_blank" className="text-accent underline underline-offset-4">
              terms
            </a>{' '}
            and the{' '}
            <a href="/refunds" target="_blank" className="text-accent underline underline-offset-4">
              refund policy
            </a>
            .
          </p>
        </div>
      </form>
    </DialogContent>
  )
}
