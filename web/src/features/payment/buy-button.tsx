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

import { type Offer, type Offers, offersQuery, usePay, useQuote } from './queries'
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
  const [code, setCode] = useState('')
  const quote = useQuote()
  const coupon = quote.data
  const price = coupon?.amountInr ?? offer.amountInr
  const apply = () => {
    pay.reset()
    if (code.trim()) quote.mutate({ product: offer.product, coupon: code.trim() })
  }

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
          // a coupon typed but not applied: show its price first instead of charging the full one
          if (code.trim() && !coupon) return apply()
          if (mobile)
            pay.mutate({ product: offer.product, amountInr: price, phone: mobile, coupon: coupon?.coupon ?? '' })
        }}
      >
        <p className="flex items-baseline justify-between gap-3 border-y border-line py-4">
          <span className="text-sm text-muted">You pay once</span>
          <span className="flex items-baseline gap-2.5">
            {coupon ? (
              <s className="text-sm text-muted tabular-nums">
                <span className="sr-only">Before the coupon: </span>
                {formatInr(coupon.fullInr)}
              </s>
            ) : null}
            <b className="font-display text-[28px] leading-none font-bold tabular-nums">{formatInr(price)}</b>
          </span>
        </p>
        {coupon ? (
          <p
            role="alert"
            className="flex items-center justify-between gap-3 rounded-xl border border-good/40 bg-good-soft px-4 py-2 text-[13px]"
          >
            <span>
              <b className="font-semibold">{coupon.coupon}</b>: {coupon.percentOff}% off
            </span>
            <Button
              type="button"
              size="sm"
              variant="ghost"
              onClick={() => {
                quote.reset()
                pay.reset()
                setCode('')
              }}
            >
              Remove
            </Button>
          </p>
        ) : (
          <Field
            id="pay-coupon"
            label="Have a coupon?"
            optional
            error={quote.isError ? errorMessage(quote.error) : undefined}
          >
            <div className="flex gap-2">
              <Input
                id="pay-coupon"
                autoComplete="off"
                autoCapitalize="characters"
                spellCheck={false}
                maxLength={40}
                className="uppercase"
                aria-invalid={quote.isError}
                value={code}
                onChange={(e) => {
                  setCode(e.target.value)
                  quote.reset()
                }}
                onKeyDown={(e) => {
                  if (e.key !== 'Enter') return
                  e.preventDefault()
                  apply()
                }}
              />
              <Button type="button" disabled={!code.trim()} loading={quote.isPending} onClick={apply}>
                Apply
              </Button>
            </div>
          </Field>
        )}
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
            {pay.isPending || pay.isSuccess ? null : <Lock />} Pay {formatInr(price)}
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
