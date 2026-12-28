import {
  Bell,
  Bookmark,
  Building2,
  Compass,
  FileText,
  Gem,
  Hand,
  History,
  LayoutDashboard,
  type LucideIcon,
  MessageCircleQuestion,
  PenLine,
  Radar,
  ScanSearch,
  Settings,
  ShieldCheck,
  SlidersHorizontal,
  UserRound,
} from 'lucide-react'

export type BadgeKey = 'review' | 'queue' | 'questions'

export interface NavItem {
  to: string
  label: string
  icon: LucideIcon
  badge?: BadgeKey
  /** the view of a page this item opens (Saved jobs is Find jobs on its Saved tab) */
  search?: Record<string, unknown>
}

export interface NavGroup {
  title?: string
  /** one of the monogram hues, for the group's icons */
  hue: number
  items: NavItem[]
}

const dashboard: NavItem = { to: '/', label: 'Dashboard', icon: LayoutDashboard }
const findJobs: NavItem = { to: '/jobs', label: 'Find jobs', icon: Compass }
const matches: NavItem = { to: '/matches', label: 'Matches', icon: Radar, badge: 'review' }
const byHand: NavItem = { to: '/manual', label: 'Apply by hand', icon: Hand, badge: 'queue' }

const GROUPS: NavGroup[] = [
  { hue: 4, items: [dashboard] },
  {
    title: 'Jobs',
    hue: 1,
    items: [
      findJobs,
      matches,
      { to: '/jobs', label: 'Saved jobs', icon: Bookmark, search: { view: 'saved' } },
      { to: '/jobs', label: 'Following', icon: Bell, search: { view: 'following' } },
      { to: '/jobs', label: 'Check a job', icon: ScanSearch, search: { check: true } },
    ],
  },
  {
    title: 'Apply',
    hue: 5,
    items: [
      byHand,
      { to: '/questions', label: 'Questions', icon: MessageCircleQuestion, badge: 'questions' },
      { to: '/history', label: 'History', icon: History },
    ],
  },
  {
    title: 'Resume',
    hue: 2,
    items: [
      { to: '/resumes', label: 'My resumes', icon: FileText },
      { to: '/writer', label: 'Write a resume', icon: PenLine },
    ],
  },
  {
    title: 'Setup',
    hue: 6,
    items: [
      { to: '/profile', label: 'Profile & answers', icon: UserRound },
      { to: '/search', label: 'Search profiles', icon: SlidersHorizontal },
      { to: '/companies', label: 'Companies', icon: Building2 },
      { to: '/plans', label: 'Plans', icon: Gem },
      { to: '/settings', label: 'Settings', icon: Settings },
    ],
  },
]

const admin: NavItem = { to: '/admin', label: 'Admin', icon: ShieldCheck }

/** Pages only the bot fills (its unanswered form questions): not listed while it is off. */
export const BOT_PAGES = ['/questions']

/** Every page, grouped by what it is for (the sidebar, the phone's menu and the command menu). */
export const navGroups = (isAdmin: boolean, bot: boolean): NavGroup[] =>
  GROUPS.map((g) => ({
    ...g,
    items: [
      ...g.items.filter((i) => bot || !BOT_PAGES.includes(i.to)),
      ...(isAdmin && g.title === 'Setup' ? [admin] : []),
    ],
  }))

/** Phone bottom bar: the daily pages; the rest are behind Menu. */
export const mobileNav: NavItem[] = [dashboard, findJobs, matches, byHand]

/**
 * Whether item is the page being looked at. A view (Saved jobs) is on only when the address asks for it, and then
 * its page (Find jobs) is not.
 */
export function isCurrent(item: NavItem, path: string, search: Record<string, unknown>): boolean {
  if (item.to === '/' ? path !== '/' : path !== item.to && !path.startsWith(`${item.to}/`)) return false
  const onPage = path.replace(/\/$/, '') === item.to
  const has = (want: Record<string, unknown>) => onPage && Object.entries(want).every(([k, v]) => search[k] === v)
  if (item.search) return has(item.search)
  return !GROUPS.some((g) => g.items.some((i) => i.to === item.to && i.search && has(i.search)))
}
