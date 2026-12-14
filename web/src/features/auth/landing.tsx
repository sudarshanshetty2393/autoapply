import { useQuery } from '@tanstack/react-query'

import { LandingHero } from './landing-hero'
import { LandingNav } from './landing-nav'
import { onAnchorClick } from './landing-scroll'
import {
  ExtensionSection,
  Faq,
  FinalCta,
  FitReview,
  Freshers,
  HowItWorks,
  Pricing,
  SiteFooter,
  Trust,
} from './landing-sections'
import { authConfigQuery, googleLoginHref, loginErrorText } from './sign-in'

/**
 * The public landing page at /login: the sign-in hero over the live pipeline, then what JobStride does, pricing,
 * privacy and questions. Every "Sign in" and "Start free" goes to Google sign-in, which returns to `next`.
 */
export function LandingPage({ next, error }: { next?: string; error?: string }) {
  const config = useQuery(authConfigQuery)
  const googleEnabled = config.data?.googleEnabled !== false
  const loginHref = googleLoginHref(next)
  // with Google sign-in off, the calls to action lead back up to the message that says so
  const signInHref = googleEnabled ? loginHref : '#top'

  return (
    // in-page links scroll smoothly from here, without the URL (and so the router) changing
    // oxlint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-static-element-interactions
    <div onClick={onAnchorClick} className="bg-ink">
      <LandingNav signInHref={signInHref} />
      <main>
        <LandingHero loginHref={loginHref} errorText={loginErrorText(error)} googleEnabled={googleEnabled} />
        <HowItWorks />
        <FitReview />
        <ExtensionSection />
        <Freshers />
        <Pricing signUpHref={signInHref} />
        <Trust />
        <Faq />
        <FinalCta signUpHref={signInHref} />
      </main>
      <SiteFooter />
    </div>
  )
}
