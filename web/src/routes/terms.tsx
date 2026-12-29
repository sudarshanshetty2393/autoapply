import { createFileRoute } from '@tanstack/react-router'

import { LegalPage } from '@/features/legal/legal-page'

export const Route = createFileRoute('/terms')({
  component: Terms,
})

function Terms() {
  return (
    <LegalPage title="Terms of use" updated="29 December 2026">
      <p>
        JobStride is an invite-only beta. By signing in you agree to these terms. If you don't, please don't use it.
      </p>

      <section>
        <h2>Your account</h2>
        <ul>
          <li>Access is by invitation. Sign in only with your own Google account.</li>
          <li>We can turn an account off after misuse, for example copying our listings or sharing an account.</li>
          <li>You can delete your account in Settings at any time.</li>
        </ul>
      </section>

      <section>
        <h2>What you're responsible for</h2>
        <ul>
          <li>
            The details, resumes and answers you give must be true and yours to use. Applications go out in your name.
          </li>
          <li>Review what JobStride prepares. The extension fills forms; you check each one and submit it yourself.</li>
          <li>Follow each employer's and job site's own rules when you apply.</li>
        </ul>
      </section>

      <section>
        <h2>Plans and payments</h2>
        <ul>
          <li>
            Free costs nothing. Pro and Pro+ are paid once and last 30 days. They don’t renew by themselves. What each
            plan includes, and its price, is on the Plans page.
          </li>
          <li>
            Renewing early adds the days to the end of your plan. Moving from Pro to Pro+ costs the difference for the
            days left, and your plan keeps its end date.
          </li>
          <li>Credits left from a credit pack end when your paid plan ends.</li>
          <li>
            <strong>Purchases are final and not refunded</strong>, except when you were charged twice or didn’t get what
            you paid for. See the <a href="/refunds">refund policy</a>.
          </li>
          <li>Payments are taken by Cashfree Payments. We never see your card, UPI PIN or bank details.</li>
          <li>Prices can change. A change never affects a plan you have already bought.</li>
          <li>Plans are for one person. Don’t share or resell your account.</li>
        </ul>
      </section>

      <section>
        <h2>What we can't promise</h2>
        <ul>
          <li>
            JobStride is provided as is, during a beta. Job listings come from employers' sites and may be out of date
            or wrong.
          </li>
          <li>
            Matching and form filling use automated rules and AI, which can make mistakes. We don't promise interviews,
            offers or any result.
          </li>
          <li>
            The service may change or have interruptions. If we close JobStride, we return the money for the unused days
            of a paid plan.
          </li>
        </ul>
      </section>

      <section>
        <h2>Law and contact</h2>
        <p>
          JobStride is run from Bengaluru, India, and Indian law applies. Questions: <a href="/contact">contact us</a>.
        </p>
      </section>

      <section>
        <h2>Privacy</h2>
        <p>
          How your data is used is described in the <a href="/privacy">privacy policy</a>.
        </p>
      </section>
    </LegalPage>
  )
}
