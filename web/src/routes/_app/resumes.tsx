import { createFileRoute } from '@tanstack/react-router'

import { Coming } from '@/ui/coming'

export const Route = createFileRoute('/_app/resumes')({
  component: () => <Coming title="Resumes" step="F8" />,
})
