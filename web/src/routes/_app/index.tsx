import { createFileRoute } from '@tanstack/react-router'

import { Coming } from '@/ui/coming'

export const Route = createFileRoute('/_app/')({
  component: () => <Coming title="Dashboard" step="F4" />,
})
