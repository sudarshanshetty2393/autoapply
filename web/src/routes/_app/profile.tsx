import { createFileRoute } from '@tanstack/react-router'

import { Coming } from '@/ui/coming'

export const Route = createFileRoute('/_app/profile')({
  component: () => <Coming title="Profile & answers" step="F8" />,
})
