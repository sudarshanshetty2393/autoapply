import { createFileRoute } from '@tanstack/react-router'

import { Coming } from '@/ui/coming'

export const Route = createFileRoute('/_app/history')({
  component: () => <Coming title="History" step="F7" />,
})
