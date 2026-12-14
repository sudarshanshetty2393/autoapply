import { createFileRoute } from '@tanstack/react-router'

import { LegalPage } from '@/features/legal/legal-page'

export const Route = createFileRoute('/privacy')({
  component: Privacy,
})

function Privacy() {
  return (
    <LegalPage title="Privacy policy" updated="7 November 2026">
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
            <strong>Security logs:</strong> sign-in sessions with the device's IP address and browser name.
          </li>
        </ul>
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
            <strong>Employers' job sites</strong> receive the application details for jobs you approve. While dry run is
            on (the default), nothing is submitted.
          </li>
          <li>
            <strong>AI providers</strong> (Google Gemini, Groq, Anthropic) read job descriptions and form field labels;
            Google Gemini also reads resume text to compare it with jobs. Each resume's text, with your name, email,
            phone number and links removed, is read once to describe what work it is aimed at, so the right resume is
            picked for each job. They process it for us and don't keep it to train their models under their API terms.
          </li>
          <li>
            <strong>Infrastructure:</strong> Microsoft Azure (the server), Neon (the database), Backblaze B2 (resume
            files and screenshots), Telegram (alerts, if linked) and Sentry (error reports).
          </li>
          <li>
            <strong>Google</strong> handles sign-in.
          </li>
        </ul>
      </section>

      <section>
        <h2>How long</h2>
        <p>
          Your data stays while your account exists. Ended sessions are removed after 7 days and alert logs after 90
          days. Data travels over HTTPS.
        </p>
      </section>

      <section>
        <h2>Your choices</h2>
        <ul>
          <li>Edit or delete your profile details, answers and resumes at any time in the app.</li>
          <li>Unlink Telegram from Settings, or send /stop to the bot.</li>
          <li>
            To delete your account and everything in it, ask the admin who invited you. It is removed within 30 days.
          </li>
        </ul>
      </section>
    </LegalPage>
  )
}
