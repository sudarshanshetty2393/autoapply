import {
  Building2,
  Compass,
  FileText,
  History,
  Hand,
  LayoutDashboard,
  type LucideIcon,
  MessageCircleQuestion,
  Radar,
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
  exact?: boolean
}

export const workNav: NavItem[] = [
  { to: '/', label: 'Dashboard', icon: LayoutDashboard, exact: true },
  { to: '/jobs', label: 'Find jobs', icon: Compass },
  { to: '/matches', label: 'Matches', icon: Radar, badge: 'review' },
  { to: '/manual', label: 'Apply by hand', icon: Hand, badge: 'queue' },
  { to: '/questions', label: 'Questions', icon: MessageCircleQuestion, badge: 'questions' },
  { to: '/history', label: 'History', icon: History },
]

export const setupNav: NavItem[] = [
  { to: '/resumes', label: 'Resumes', icon: FileText },
  { to: '/profile', label: 'Profile & answers', icon: UserRound },
  { to: '/search', label: 'Search profiles', icon: SlidersHorizontal },
  { to: '/companies', label: 'Companies', icon: Building2 },
]

export const systemNav: NavItem[] = [{ to: '/settings', label: 'Settings', icon: Settings }]

export const adminNav: NavItem = { to: '/admin', label: 'Admin', icon: ShieldCheck }

/** Phone bottom bar: the daily tasks. */
export const mobileNav: NavItem[] = [workNav[0]!, workNav[1]!, workNav[2]!, workNav[3]!, workNav[4]!]
