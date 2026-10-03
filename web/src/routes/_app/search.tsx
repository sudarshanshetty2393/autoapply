import { createFileRoute } from '@tanstack/react-router'

import { Coming } from '@/ui/coming'

export const Route = createFileRoute('/_app/search')({
  component: () => <Coming title="Search profiles" step="F8" />,
})
