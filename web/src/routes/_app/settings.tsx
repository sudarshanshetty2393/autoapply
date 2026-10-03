import { createFileRoute } from '@tanstack/react-router'

import { Coming } from '@/ui/coming'

export const Route = createFileRoute('/_app/settings')({
  component: () => <Coming title="Settings" step="F8" />,
})
