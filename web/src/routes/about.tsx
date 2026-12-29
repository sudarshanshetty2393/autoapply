import { createFileRoute } from '@tanstack/react-router'

import { ADDRESS, SUPPORT_EMAIL } from '@/features/legal/business'
import { LegalPage } from '@/features/legal/legal-page'

export const Route = createFileRoute('/about')({
  component: About,
})

function About() {
  return (
    <LegalPage title="About JobStride" updated="29 December 2026">
      <p>
        JobStride is an online tool for people looking for a job in India. It brings openings from companies’ own
        careers pages into one place and helps you apply well to the ones that fit you.
      </p>

      <section>
        <h2>What you can do with it</h2>
        <ul>
          <li>Find openings that fit your resume, with the reasons.</li>
          <li>Write a resume, check how hiring software reads it, and tailor it to a job.</li>
          <li>Write a cover letter, and find people at the company to ask for a referral.</li>
          <li>Fill in application forms faster with the browser extension. You check and send each one yourself.</li>
        </ul>
      </section>

      <section>
        <h2>What it isn’t</h2>
        <p>
          We are not a recruiter or a placement agency. We don’t charge for jobs or interviews, and we can’t promise you
          one. You pay only for using the tool.
        </p>
      </section>

      <section>
        <h2>Prices</h2>
        <ul>
          <li>Free: ₹0.</li>
          <li>Pro: ₹499 for 30 days.</li>
          <li>Pro+: ₹899 for 30 days.</li>
          <li>Credit pack, added to Pro or Pro+: ₹99.</li>
        </ul>
        <p className="mt-2">You pay once. Nothing renews by itself.</p>
      </section>

      <section>
        <h2>Who runs it</h2>
        <p>
          JobStride is run from {ADDRESS}. Write to <span className="text-fg select-all">{SUPPORT_EMAIL}</span>.
        </p>
      </section>
    </LegalPage>
  )
}
