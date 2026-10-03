import { createFileRoute } from '@tanstack/react-router'

import { Coming } from '@/ui/coming'

export const Route = createFileRoute('/_app/queue')({
  component: () => <Coming title="Continue later" step="F6" />,
})
