// What search engines and link previews show for each public page. scripts/prerender.mjs writes them into the HTML.

export const SITE = 'https://jobstride.in'

export interface PublicPage {
  /** where the page is */
  path: string
  /** the address search engines should list when it isn't this one */
  canonical?: string
  title: string
  description: string
}

const HOME = {
  title: 'JobStride: jobs in India that fit your resume',
  description:
    'JobStride reads job openings from companies’ own careers pages in India, shows which ones fit your resume and why, and helps you tailor your resume and apply.',
}

export const PUBLIC_PAGES: PublicPage[] = [
  { path: '/', ...HOME },
  { path: '/login', canonical: '/', ...HOME },
  {
    path: '/about',
    title: 'About | JobStride',
    description:
      'JobStride is an online tool for people looking for a job in India. What it does, what it isn’t, what it costs and who runs it.',
  },
  {
    path: '/contact',
    title: 'Contact | JobStride',
    description: 'How to reach JobStride by email, phone or post.',
  },
  {
    path: '/terms',
    title: 'Terms | JobStride',
    description: 'The terms for using JobStride: your account, plans and payments.',
  },
  {
    path: '/privacy',
    title: 'Privacy | JobStride',
    description:
      'What JobStride stores about you, who processes it, what is hidden from the AI, and how to download or delete your data.',
  },
  {
    path: '/refunds',
    title: 'Refunds and cancellations | JobStride',
    description: 'When JobStride gives money back, and how 30-day plans end.',
  },
  {
    path: '/bot',
    title: 'About our crawler | JobStride',
    description: 'What the JobStride crawler reads on careers sites, how often, and how to ask it to stop.',
  },
]

export const organization = {
  '@context': 'https://schema.org',
  '@graph': [
    { '@type': 'Organization', '@id': `${SITE}/#org`, name: 'JobStride', url: `${SITE}/`, logo: `${SITE}/logo.png` },
    { '@type': 'WebSite', name: 'JobStride', url: `${SITE}/`, publisher: { '@id': `${SITE}/#org` } },
  ],
}
