import { createFileRoute } from '@tanstack/react-router'

import { SUPPORT_EMAIL } from '@/features/legal/business'
import { LegalPage } from '@/features/legal/legal-page'

export const Route = createFileRoute('/refunds')({
  component: Refunds,
})

function Refunds() {
  return (
    <LegalPage title="Refunds and cancellations" updated="29 December 2026">
      <p>
        <strong>All purchases are final.</strong> We don’t give refunds for a change of mind or for unused days or
        credits. You can try JobStride on the Free plan before you buy.
      </p>

      <section>
        <h2>When we do return your money</h2>
        <ul>
          <li>You were charged twice for the same purchase.</li>
          <li>You paid and didn’t get your plan or credits, and we can’t fix it.</li>
        </ul>
        <p className="mt-2">
          Write to <a href={`mailto:${SUPPORT_EMAIL}`}>{SUPPORT_EMAIL}</a> with your payment number. The money goes back
          the way you paid. After we send it, banks usually take 5 to 7 working days.
        </p>
      </section>

      <section>
        <h2>Payments that fail</h2>
        <p>
          If your bank took the money but the payment didn’t go through, the bank returns it by itself. You don’t need
          to do anything.
        </p>
      </section>

      <section>
        <h2>Cancelling</h2>
        <p>
          There is nothing to cancel. Pro and Pro+ last 30 days and never renew by themselves, so you’re never charged
          again unless you buy again. If you stop using a plan early, it runs to its end date.
        </p>
      </section>

      <section>
        <h2>Delivery</h2>
        <p>
          JobStride is an online service; nothing is shipped. A plan or credit pack is added to your account within
          minutes of the payment.
        </p>
      </section>
    </LegalPage>
  )
}
