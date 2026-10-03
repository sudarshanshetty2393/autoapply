import { CircleAlert, KeyRound, type LucideIcon, MessageCircleQuestion, ShieldAlert, Wrench } from 'lucide-react'

export const REASONS: Record<string, { label: string; icon: LucideIcon; what: string }> = {
  CAPTCHA: {
    label: 'CAPTCHA',
    icon: ShieldAlert,
    what: 'The form shows a CAPTCHA. Open it, solve it and submit yourself.',
  },
  LOGIN_REQUIRED: {
    label: 'Login needed',
    icon: KeyRound,
    what: 'The site wants you to log in or create an account first.',
  },
  NEEDS_INPUT: {
    label: 'Questions',
    icon: MessageCircleQuestion,
    what: 'Some required questions have no saved answer yet.',
  },
  UNSUPPORTED: { label: 'Apply by hand', icon: Wrench, what: "This company's form isn't automated yet." },
  INTERRUPTED: {
    label: 'Interrupted',
    icon: CircleAlert,
    what: 'The worker stopped mid-form. Check the job page before applying.',
  },
}

export const QUEUE_STATUSES = [
  { value: 'OPEN', label: 'Open' },
  { value: 'DONE', label: 'Applied' },
  { value: 'REQUEUED', label: 'Back in queue' },
  { value: 'DISMISSED', label: 'Dismissed' },
  { value: 'EXPIRED', label: 'Expired' },
]
