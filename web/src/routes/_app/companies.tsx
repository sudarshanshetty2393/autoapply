import { createFileRoute } from '@tanstack/react-router'

import { Coming } from '@/ui/coming'

export const Route = createFileRoute('/_app/companies')({
  component: () => <Coming title="Companies" step="F8" />,
})
