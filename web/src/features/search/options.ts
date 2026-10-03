// Choices shown in search-profile forms (onboarding and the search editor).

export const ROLE_SUGGESTIONS = [
  'Software Engineer',
  'Backend Engineer',
  'Full Stack Engineer',
  'Frontend Engineer',
  'SDE-1',
  'SDE-2',
  'Platform Engineer',
  'Member of Technical Staff',
  'Data Engineer',
]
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
export const SOURCES = [
  { value: 'GREENHOUSE', label: 'Greenhouse' },
  { value: 'LEVER', label: 'Lever' },
  { value: 'ASHBY', label: 'Ashby' },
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
