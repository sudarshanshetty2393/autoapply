import type { QueryClient } from '@tanstack/react-query'
import { createRootRouteWithContext, type ErrorComponentProps, Link, Outlet } from '@tanstack/react-router'

import { errorMessage } from '@/api/client'

export const Route = createRootRouteWithContext<{ queryClient: QueryClient }>()({
  component: Outlet,
  notFoundComponent: NotFound,
  errorComponent: Crash,
})

function Crash({ error, reset }: ErrorComponentProps) {
  return (
    <div className="grid min-h-dvh place-items-center px-6">
      <div role="alert" className="flex max-w-md flex-col items-center gap-3 text-center">
        <p className="font-mono text-sm text-bad">Error</p>
        <h1 className="text-3xl font-bold">This page hit a problem</h1>
        <p className="text-muted">{errorMessage(error)}</p>
        <div className="flex gap-4">
          <button onClick={reset} className="text-sm font-medium text-accent hover:underline">
            Try again
          </button>
          <Link to="/" className="text-sm font-medium text-muted hover:text-fg">
            Go to the dashboard
          </Link>
        </div>
      </div>
    </div>
  )
}

function NotFound() {
  return (
    <div className="grid min-h-dvh place-items-center px-6">
      <div className="flex max-w-sm flex-col items-center gap-3 text-center">
        <p className="font-mono text-sm text-accent">404</p>
        <h1 className="text-3xl font-bold">Nothing here</h1>
        <p className="text-muted">This page doesn't exist. It may have moved.</p>
        <Link to="/" className="text-sm font-medium text-accent hover:underline">
          Go to the dashboard
        </Link>
      </div>
    </div>
  )
}
