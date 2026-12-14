import { createFileRoute } from '@tanstack/react-router'

import { LegalPage } from '@/features/legal/legal-page'

export const Route = createFileRoute('/terms')({
  component: Terms,
})

function Terms() {
  return (
    <LegalPage title="Terms of use" updated="3 November 2026">
      <p>
        JobStride is an invite-only beta. By signing in you agree to these terms. If you don't, please don't use it.
      </p>

      <section>
        <h2>Your account</h2>
        <ul>
          <li>Access is by invitation. Sign in only with your own Google account.</li>
          <li>The admin can turn an account off, for example after misuse.</li>
        </ul>
      </section>

      <section>
        <h2>What you're responsible for</h2>
        <ul>
          <li>
            The details, resumes and answers you give must be true and yours to use. Applications go out in your name.
          </li>
          <li>
            Review what JobStride prepares. Dry run is on by default: forms are filled and checked but never submitted
            until you switch it off.
          </li>
          <li>Follow each employer's and job site's own rules when you apply.</li>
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
          <li>The service may change, pause or stop at any time.</li>
        </ul>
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
