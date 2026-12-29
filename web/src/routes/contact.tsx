import { createFileRoute } from '@tanstack/react-router'

import { ADDRESS, PHONE, SUPPORT_EMAIL } from '@/features/legal/business'
import { LegalPage } from '@/features/legal/legal-page'

export const Route = createFileRoute('/contact')({
  component: Contact,
})

function Contact() {
  return (
    <LegalPage title="Contact us" updated="29 December 2026">
      <p>Questions, problems or something about a payment: write to us and a person answers.</p>
      <section>
        <h2>Email</h2>
        <p>
          <a href={`mailto:${SUPPORT_EMAIL}`}>{SUPPORT_EMAIL}</a>
        </p>
      </section>
      {PHONE ? (
        <section>
          <h2>Phone</h2>
          <p>
            <a href={`tel:${PHONE.replaceAll(' ', '')}`}>{PHONE}</a>
          </p>
        </section>
      ) : null}
      <section>
        <h2>Address</h2>
        <p>
          JobStride
          <br />
          {ADDRESS}
        </p>
      </section>
      <section>
        <h2>About a payment</h2>
        <p>
          Send the payment number from your receipt (Plans, then Payments) or the UPI or bank reference, and the email
          you sign in with. Never send card numbers, PINs or OTPs: we don’t need them and never ask.
        </p>
      </section>
    </LegalPage>
  )
}
