import {
  Building2,
  CircleAlert,
  Hand,
  KeyRound,
  type LucideIcon,
  MailCheck,
  MessageCircleQuestion,
  ShieldAlert,
  TriangleAlert,
  Wrench,
} from 'lucide-react'

/** Why a job is in the Manual apply list, in plain words. */
export const REASONS: Record<string, { label: string; icon: LucideIcon; what: string }> = {
  APPROVED: {
    label: 'To apply',
    icon: Hand,
    what: 'You approved this job. Fill it with the extension or copy your details, then submit it yourself.',
  },
  MANUAL_COMPANY: {
    label: 'Apply by hand',
    icon: Building2,
    what: 'This company is set to apply by hand, so the bot never opens its forms.',
  },
  NO_HANDLER: {
    label: 'Not automated',
    icon: Wrench,
    what: "This job board's form isn't automated yet.",
  },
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
    what: 'Some required questions have no saved answer yet. Answer them and the bot tries again by itself.',
  },
  INTERRUPTED: {
    label: 'Interrupted',
    icon: CircleAlert,
    what: 'The worker stopped mid-form. Check the job page before applying.',
  },
  SUBMIT_REFUSED: {
    label: 'Form refused',
    icon: TriangleAlert,
    what: 'On Submit the form showed errors, so nothing was sent. Open it, fix the fields and submit yourself.',
  },
  EMAIL_CODE: {
    label: 'Email code',
    icon: MailCheck,
    what: 'On Submit the site sent a code to your email. Open the job and finish applying with the code.',
  },
}

/** Why it is here; while the bot is off that is always "you approved it", whatever stopped the bot before. */
export const reasonOf = (reason: string, bot: boolean) => (bot ? REASONS[reason] : REASONS.APPROVED)

export const MANUAL_TABS = [
  { value: 'PENDING', label: 'To apply' },
  { value: 'SNOOZED', label: 'Snoozed' },
  { value: 'APPLIED', label: 'Applied' },
  { value: 'SKIPPED', label: 'Skipped' },
  { value: 'EXPIRED,ARCHIVED,BOT_DONE', label: 'Closed' },
] as const

export type ManualTab = (typeof MANUAL_TABS)[number]['value']

/** isWorkday: Workday applications are filled with the JobStride browser extension instead of the bot. */
export function isWorkday(applyUrl: string): boolean {
  try {
    return /(^|\.)(myworkdayjobs|myworkdaysite)\.com$/i.test(new URL(applyUrl).hostname)
  } catch {
    return false
  }
}
