import { createFileRoute, Outlet, redirect } from '@tanstack/react-router'

import { ApiError } from '@/api/client'
import { MobileNav } from '@/app/shell/mobile-nav'
import { Sidebar } from '@/app/shell/sidebar'
import { TopBar } from '@/app/shell/top-bar'
import { meQuery } from '@/features/auth/queries'

// Every page inside the app needs a signed-in user; otherwise go to /login and come back after.
export const Route = createFileRoute('/_app')({
  beforeLoad: async ({ context, location }) => {
    try {
      const me = await context.queryClient.ensureQueryData(meQuery)
      return { me }
    } catch (err) {
      if (err instanceof ApiError && err.isUnauthorized) {
        throw redirect({ to: '/login', search: { next: location.href } })
      }
      throw err
    }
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
