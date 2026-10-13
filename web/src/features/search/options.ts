// Choices shown in search-profile forms (onboarding and the search editor).

/** The job categories a search can ask for (the server accepts only these), with job titles to suggest for each. */
export const JOB_CATEGORIES = [
  {
    value: 'BACKEND',
    label: 'Backend',
    group: 'Engineering',
    titles: ['Software Engineer', 'Backend Engineer', 'SDE-1', 'SDE-2', 'Member of Technical Staff'],
  },
  {
    value: 'FRONTEND',
    label: 'Frontend',
    group: 'Engineering',
    titles: ['Frontend Engineer', 'UI Engineer', 'React Developer'],
  },
  {
    value: 'FULL_STACK',
    label: 'Full stack',
    group: 'Engineering',
    titles: ['Full Stack Engineer', 'Full Stack Developer'],
  },
  {
    value: 'MOBILE',
    label: 'Mobile',
    group: 'Engineering',
    titles: ['Android Developer', 'iOS Developer', 'Flutter Developer'],
  },
  { value: 'DATA', label: 'Data engineering', group: 'Engineering', titles: ['Data Engineer', 'Analytics Engineer'] },
  {
    value: 'DEVOPS',
    label: 'DevOps & cloud',
    group: 'Engineering',
    titles: ['DevOps Engineer', 'Site Reliability Engineer', 'Platform Engineer', 'Cloud Engineer'],
  },
  {
    value: 'ML',
    label: 'ML & AI',
    group: 'Engineering',
    titles: ['Machine Learning Engineer', 'Data Scientist', 'AI Engineer'],
  },
  {
    value: 'QA',
    label: 'QA & testing',
    group: 'Engineering',
    titles: ['QA Engineer', 'SDET', 'Automation Test Engineer'],
  },
  {
    value: 'SECURITY',
    label: 'Security',
    group: 'Engineering',
    titles: ['Security Engineer', 'Application Security Engineer', 'SOC Analyst'],
  },
  {
    value: 'PRODUCT',
    label: 'Product management',
    group: 'Business',
    titles: ['Product Manager', 'Associate Product Manager', 'Product Owner'],
  },
  {
    value: 'ANALYTICS',
    label: 'Data & business analysis',
    group: 'Business',
    titles: ['Data Analyst', 'Business Analyst', 'Product Analyst', 'BI Analyst'],
  },
  {
    value: 'DESIGN',
    label: 'Design',
    group: 'Business',
    titles: ['Product Designer', 'UX Designer', 'UI/UX Designer', 'Graphic Designer'],
  },
  {
    value: 'SALES',
    label: 'Sales & business development',
    group: 'Business',
    titles: ['Account Executive', 'Business Development Executive', 'Sales Executive', 'Inside Sales Representative'],
  },
  {
    value: 'MARKETING',
    label: 'Marketing',
    group: 'Business',
    titles: [
      'Marketing Executive',
      'Digital Marketing Specialist',
      'Content Writer',
      'SEO Specialist',
      'Growth Marketer',
    ],
  },
  {
    value: 'SUPPORT',
    label: 'Customer success & support',
    group: 'Business',
    titles: ['Customer Success Manager', 'Customer Support Executive', 'Technical Support Engineer'],
  },
  {
    value: 'OPERATIONS',
    label: 'Operations & projects',
    group: 'Business',
    titles: ['Operations Executive', 'Project Manager', 'Program Manager', 'Supply Chain Analyst'],
  },
  {
    value: 'FINANCE',
    label: 'Finance & accounting',
    group: 'Business',
    titles: ['Accountant', 'Financial Analyst', 'Finance Executive', 'Chartered Accountant'],
  },
  {
    value: 'HR',
    label: 'HR & recruiting',
    group: 'Business',
    titles: ['HR Executive', 'Recruiter', 'Talent Acquisition Specialist', 'HR Business Partner'],
  },
  {
    value: 'LEGAL',
    label: 'Legal & compliance',
    group: 'Business',
    titles: ['Legal Counsel', 'Compliance Analyst', 'Company Secretary'],
  },
] as const

export const CATEGORY_GROUPS = ['Engineering', 'Business'] as const

/** Job titles to suggest for the chosen categories, taking one from each category in turn so every category shows. */
export const titleSuggestions = (categories: string[]): string[] => {
  const lists: readonly string[][] = JOB_CATEGORIES.filter((c) => categories.includes(c.value)).map((c) => [
    ...c.titles,
  ])
  const out: string[] = []
  for (let i = 0; out.length < lists.flat().length; i++) {
    for (const l of lists) {
      const title = l[i]
      if (title !== undefined) out.push(title)
    }
  }
  return out
}

/** A job category's display name, e.g. FULL_STACK → "Full stack". */
export const categoryLabel = (value: string): string =>
  JOB_CATEGORIES.find((c) => c.value === value)?.label ?? value.toLowerCase().replace('_', ' ')

export const LOCATION_SUGGESTIONS = [
  'Bengaluru',
  'Hyderabad',
  'Pune',
  'Chennai',
  'Mumbai',
  'Gurugram',
  'Noida',
  'Remote',
]
export const WORK_MODES = [
  { value: 'ONSITE', label: 'Onsite' },
  { value: 'HYBRID', label: 'Hybrid' },
  { value: 'REMOTE', label: 'Remote' },
]
export const FRESHNESS = [
  { value: '3', label: 'Last 3 days' },
  { value: '7', label: 'Last week' },
  { value: '14', label: 'Last 2 weeks' },
  { value: '30', label: 'Last month' },
  { value: '60', label: 'Last 2 months' },
  { value: '90', label: 'Last 3 months' },
]
export const UNKNOWN_SALARY = [
  { value: 'REVIEW', label: 'Ask me', hint: 'Send these to review' },
  {
    value: 'BAND_ESTIMATE',
    label: 'Use the company estimate',
    hint: "Apply if the company's usual band meets my minimum",
  },
  { value: 'SKIP', label: 'Skip them', hint: 'Only jobs that show a salary' },
]
export const APPLY_MODES = [
  { value: 'REVIEW_FIRST', label: 'I approve each one', hint: 'Recommended to start' },
  { value: 'AUTO_ABOVE_SCORE', label: 'Auto above a score', hint: 'Strong matches go straight to the queue' },
  { value: 'FULL_AUTO', label: 'Fully automatic', hint: 'Every match that passes is applied to' },
]
