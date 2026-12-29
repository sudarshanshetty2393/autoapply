import { createFileRoute } from '@tanstack/react-router'

import { LegalPage } from '@/features/legal/legal-page'

export const Route = createFileRoute('/privacy')({
  component: Privacy,
})

function Privacy() {
  return (
    <LegalPage title="Privacy policy" updated="29 December 2026">
      <p>
        JobStride is an invite-only job search assistant. It finds openings that fit you, fills application forms for
        you to review and keeps a record of what was sent. This page says what it stores, why, and who else sees it.
      </p>

      <section>
        <h2>What we store</h2>
        <ul>
          <li>
            <strong>Your Google account:</strong> name, email address and Google account id, used only to sign you in.
            We never see your Google password and ask for no other Google data.
          </li>
          <li>
            <strong>What you give us:</strong> your profile (contact details, links, work authorisation, notice period,
            salary expectations, optional voluntary answers), resumes and their text, your answer bank, skill years and
            search settings.
          </li>
          <li>
            <strong>What the app produces:</strong> matched and skipped jobs with reasons, filled forms, screenshots of
            them, application history and the alerts sent to you.
          </li>
          <li>
            <strong>Telegram:</strong> if you link it, your Telegram chat id, so alerts reach you.
          </li>
          <li>
            <strong>Payments:</strong> what you bought, when, the amount, the way you paid (such as UPI) and Cashfree’s
            payment number. We never see or store card numbers, UPI PINs or bank logins.
          </li>
          <li>
            <strong>Security logs:</strong> sign-in sessions with the device's IP address and browser name.
          </li>
        </ul>
      </section>

      <section>
        <h2>People we suggest for a referral</h2>
        <p>
          When a user asks for a referral, we search the web for public LinkedIn profiles of people at that company. We
          keep the name, job title and link from the search result for 14 days, and with the user’s own request for as
          long as they keep it. We don’t read LinkedIn itself, look for contact details or message anyone. If you don’t
          want to be suggested, write to <span className="text-fg select-all">support@jobstride.in</span> with your
          profile link and we will stop showing you.
        </p>
      </section>

      <section>
        <h2>Why</h2>
        <p>
          Only to run the service for you: matching jobs, filling applications, showing your history and sending your
          alerts. We don't sell your data, show ads or use it to train AI models.
        </p>
      </section>

      <section>
        <h2>Who else handles it</h2>
        <ul>
          <li>
            <strong>Employers' job sites</strong> receive the application details when you submit a form. JobStride
            itself submits nothing.
          </li>
          <li>
            <strong>AI providers</strong> (Google Gemini, Groq, Anthropic) read job descriptions and form field labels;
            Google Gemini also reads resume text to compare it with jobs. Each resume's text, with your name, email,
            phone number and links removed, is read once to describe what work it is aimed at, so the right resume is
            picked for each job. They process it for us and don't keep it to train their models under their API terms.
          </li>
          <li>
            <strong>Infrastructure:</strong> Amazon Web Services (the server and the database), Backblaze B2 (resume
            files and screenshots), Telegram (alerts, if linked) and Sentry (error reports).
          </li>
          <li>
            <strong>Cashfree Payments</strong> takes payments when you buy something. It gets your email, the mobile
            number you enter for the payment and the amount, and what you type on its own page.
          </li>
          <li>
            <strong>Google</strong> handles sign-in.
          </li>
        </ul>
      </section>

      <section>
        <h2>How long</h2>
        <p>
          Your data stays while your account exists. After you delete the account, backup copies are gone within 30
          days, and we keep payment records without your name or email. Ended sessions are removed after 7 days and
          alert logs after 90 days. Data travels over HTTPS.
        </p>
      </section>

      <section>
        <h2>Your choices</h2>
        <ul>
          <li>Edit or delete your profile details, answers and resumes at any time in the app.</li>
          <li>Unlink Telegram from Settings, or send /stop to the bot.</li>
          <li>
            In Settings, under Account, download everything we keep about you, or delete your account. It is removed
            straight away.
          </li>
        </ul>
      </section>
    </LegalPage>
  )
}
