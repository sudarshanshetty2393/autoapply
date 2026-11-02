import { createFileRoute } from '@tanstack/react-router'

import { LegalPage } from '@/features/legal/legal-page'

export const Route = createFileRoute('/bot')({
  component: Bot,
})

function Bot() {
  return (
    <LegalPage title="About VighnaXBot" updated="3 November 2026">
      <p>
        If you saw <strong>VighnaXBot</strong> in your server logs: it is the crawler of VighnaX, a job search
        assistant. It reads public job listings on company careers pages so our users can find openings that fit them.
      </p>

      <section>
        <h2>How it behaves</h2>
        <ul>
          <li>
            It always names itself: VighnaXBot/1.0 (+https://vighnax.duckdns.org/bot). It never pretends to be a
            browser.
          </li>
          <li>It follows robots.txt, including Crawl-delay. A site that disallows it is not read.</li>
          <li>
            It asks each site at most about once a second, backs off when told it is busy (429 or 503) and honours
            Retry-After.
          </li>
          <li>It reads only public careers pages and job listings, a few times a day.</li>
        </ul>
      </section>

      <section>
        <h2>Blocking it</h2>
        <p>Add this to your robots.txt and it will stop reading your site:</p>
        <pre className="overflow-x-auto rounded-lg border border-line bg-surface px-4 py-3 font-mono text-[13px] text-fg">
          {'User-agent: VighnaXBot\nDisallow: /'}
        </pre>
      </section>
    </LegalPage>
  )
}
