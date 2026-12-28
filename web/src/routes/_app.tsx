import { useQuery } from '@tanstack/react-query'
import { createFileRoute, Outlet, redirect } from '@tanstack/react-router'

import { MobileNav } from '@/app/shell/mobile-nav'
import { Sidebar } from '@/app/shell/sidebar'
import { TopBar } from '@/app/shell/top-bar'
import { requireMe } from '@/features/auth/guard'
import { useBot } from '@/features/bot/use-bot'
import { CommandPalette } from '@/features/command/command-palette'
import { TopBarSwitch } from '@/features/controls/master-switch'
import { dashboardQuery } from '@/features/dashboard/queries'
import { planQuery } from '@/features/plan/queries'
import { UpgradeButton } from '@/features/plan/upgrade-button'
import { onboardingQuery, onboardingSkipped } from '@/features/onboarding/queries'

// Every page inside the app needs a signed-in user; a user who hasn't finished setup goes to the
// wizard first (unless they chose "Finish later" in this session).
export const Route = createFileRoute('/_app')({
  beforeLoad: async ({ context, location }) => {
    // start everything the first screen needs at once instead of one after another
    const qc = context.queryClient
    const setupLoad = qc.ensureQueryData(onboardingQuery)
    void qc.prefetchQuery(dashboardQuery)
    void qc.prefetchQuery(planQuery)
    setupLoad.catch(() => {}) // a 401 is handled by requireMe below

    const me = await requireMe(qc, location.href)
    const setup = await setupLoad
    if (!setup.complete && !onboardingSkipped()) throw redirect({ to: '/welcome' })
    return { me }
  },
  component: AppLayout,
})

function AppLayout() {
  const { me } = Route.useRouteContext()
  const bot = useBot()
  const dashboard = useQuery(dashboardQuery)
  const w = dashboard.data?.waiting
  const badges = { review: w?.review, queue: w?.queue, questions: w?.questions }

  return (
    <div className="flex min-h-dvh">
      <Sidebar badges={badges} isAdmin={me.role === 'ADMIN'} controls={dashboard.data?.controls} />
      <div className="flex min-w-0 flex-1 flex-col">
        <TopBar
          me={me}
          center={
            <>
              {bot && dashboard.data ? <TopBarSwitch controls={dashboard.data.controls} /> : null}
              <span className="flex-1" />
              <UpgradeButton />
              <CommandPalette isAdmin={me.role === 'ADMIN'} />
            </>
          }
        />
        {/* on phones, room for the fixed bottom bar (h-16 plus the home-indicator inset) so nothing ends up under it */}
        <main id="main" className="flex-1 pb-[calc(4rem+env(safe-area-inset-bottom,0px))] lg:pb-0">
          <Outlet />
        </main>
      </div>
      <MobileNav badges={badges} isAdmin={me.role === 'ADMIN'} />
    </div>
  )
}
