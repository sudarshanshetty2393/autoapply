import { createFileRoute, redirect } from '@tanstack/react-router'

// The Continue-later queue became the Manual apply list; old links (Telegram alerts, bookmarks) still work.
export const Route = createFileRoute('/_app/queue')({
  beforeLoad: () => {
    throw redirect({ to: '/manual', replace: true })
  },
})
