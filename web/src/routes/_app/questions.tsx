import { createFileRoute } from '@tanstack/react-router'

import { Coming } from '@/ui/coming'

export const Route = createFileRoute('/_app/questions')({
  component: () => <Coming title="Questions" step="F6" />,
})
