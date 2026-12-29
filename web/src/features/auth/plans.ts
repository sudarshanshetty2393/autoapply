/**
 * Whether the landing page sells the bot (filling and sending by itself) as a feature that works. While false the
 * page doesn't mention it at all. The app itself follows the server's APPLY_BOTENABLED: turn both on together.
 */
export const BOT_LIVE: boolean = false

/** The plans on the landing page. Change prices and features here; the pricing section renders from this list. */
export interface PlanFeature {
  text: string
  /** on the way, not live yet: shown with a "Coming soon" tag */
  soon?: boolean
}

export interface Plan {
  name: string
  /** rupees for 30 days; 0 is the free plan */
  priceInr: number
  /** shown as "launch price" next to the price */
  launchPrice?: boolean
  popular?: boolean
  who: string
  features: PlanFeature[]
  cta: string
}

export const PLANS: Plan[] = [
  {
    name: 'Free',
    priceInr: 0,
    who: 'Try it on your own job search.',
    features: [
      { text: '50 jobs a month in Find jobs' },
      { text: '10 matches a month, with the reasons' },
      { text: '3 resumes tailored to a job a month' },
      { text: 'Write 1 resume, with ATS check and PDF' },
    ],
    cta: 'Start free',
  },
  {
    name: 'Pro',
    priceInr: 499,
    popular: true,
    who: 'For an active job search.',
    features: [
      { text: 'Every job and every match' },
      { text: 'The extension fills forms on every careers site' },
      { text: '30 tailored resumes a month' },
      { text: '11 referral requests a month: people to ask, message ready' },
      { text: '10 cover letters a month' },
      { text: 'Write 5 resumes, with AI rewording' },
      ...(BOT_LIVE ? [{ text: 'Auto-apply bot: 30 a month, after you approve' }] : []),
    ],
    cta: 'Choose Pro',
  },
  {
    name: 'Pro+',
    priceInr: 899,
    who: 'For applying to many jobs.',
    features: [
      { text: 'Everything in Pro' },
      { text: '85 tailored resumes a month' },
      { text: '25 referral requests a month' },
      { text: '30 cover letters a month' },
      { text: 'Compare your resume with a job, side by side' },
      ...(BOT_LIVE ? [{ text: 'Auto-apply bot: no monthly limit' }] : []),
    ],
    cta: 'Choose Pro+',
  },
]

export const formatInr = (n: number) => `₹${n.toLocaleString('en-IN')}`

export const pricePeriod = (p: Plan) =>
  p.priceInr === 0 ? 'forever' : `for 30 days${p.launchPrice ? ' · launch price' : ''}`
