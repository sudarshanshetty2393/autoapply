import { createFileRoute } from '@tanstack/react-router'

import { Coming } from '@/ui/coming'

export const Route = createFileRoute('/_app/matches')({
  component: () => <Coming title="Matches" step="F5" />,
})
