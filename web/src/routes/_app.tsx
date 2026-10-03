import { createFileRoute, Outlet, redirect } from '@tanstack/react-router'

import { MobileNav } from '@/app/shell/mobile-nav'
import { Sidebar } from '@/app/shell/sidebar'
import { TopBar } from '@/app/shell/top-bar'
import { requireMe } from '@/features/auth/guard'
import { onboardingQuery, onboardingSkipped } from '@/features/onboarding/queries'

// Every page inside the app needs a signed-in user; a user who hasn't finished setup goes to the
// wizard first (unless they chose "Finish later" in this session).
export const Route = createFileRoute('/_app')({
  beforeLoad: async ({ context, location }) => {
    const me = await requireMe(context.queryClient, location.href)
    const setup = await context.queryClient.ensureQueryData(onboardingQuery)
    if (!setup.complete && !onboardingSkipped()) throw redirect({ to: '/welcome' })
    return { me }
  },
  component: AppLayout,
})

function AppLayout() {
  const { me } = Route.useRouteContext()
  const badges = {}

  return (
    <div className="flex min-h-dvh">
      <Sidebar badges={badges} isAdmin={me.role === 'ADMIN'} />
      <div className="flex min-w-0 flex-1 flex-col">
        <TopBar me={me} />
        <main id="main" className="flex-1">
          <Outlet />
        </main>
      </div>
      <MobileNav badges={badges} />
    </div>
  )
}
