/** The plans on the landing page. Change prices and features here; the pricing section renders from this list. */
export interface PlanFeature {
  text: string
  /** on the way, not live yet: shown with a "Soon" tag */
  soon?: boolean
}

export interface Plan {
  name: string
  /** rupees per month; 0 is the free plan */
  priceInr: number
  /** shown as "launch price" next to the monthly price */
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
      { text: 'Matches from 200+ companies' },
      { text: 'AI fit reviews on your matches' },
      { text: 'Dry runs: see forms filled, nothing sent' },
      { text: '3 real applications a month' },
    ],
    cta: 'Start free',
  },
  {
    name: 'Pro',
    priceInr: 699,
    launchPrice: true,
    popular: true,
    who: 'For an active job search.',
    features: [
      { text: 'Everything in Free' },
      { text: '150 applications a month' },
      { text: 'The extension on every careers site' },
      { text: 'A resume tailored for each job', soon: true },
    ],
    cta: 'Choose Pro',
  },
  {
    name: 'Pro+',
    priceInr: 999,
    launchPrice: true,
    who: 'For applying at full speed.',
    features: [
      { text: 'Everything in Pro' },
      { text: 'Applies by itself on supported sites after you approve' },
      { text: 'AI answers and cover letters' },
      { text: 'Result tracking and a weekly report', soon: true },
      { text: 'Priority checks for new jobs' },
    ],
    cta: 'Choose Pro+',
  },
  {
    name: 'Premium',
    priceInr: 1499,
    who: 'For getting referred.',
    features: [
      { text: 'Everything in Pro+' },
      { text: 'Referral assistant: AI-written referral emails with your tailored resume', soon: true },
      { text: 'Sent from your own Gmail, only after you approve' },
    ],
    cta: 'Choose Premium',
  },
]

export const formatInr = (n: number) => `₹${n.toLocaleString('en-IN')}`

export const pricePeriod = (p: Plan) =>
  p.priceInr === 0 ? 'forever' : `/ month${p.launchPrice ? ' · launch price' : ''}`
