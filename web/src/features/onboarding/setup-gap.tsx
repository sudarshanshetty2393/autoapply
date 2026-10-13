import { Link } from '@tanstack/react-router'
import { ArrowRight } from 'lucide-react'
import type { ReactNode } from 'react'

import { Button } from '@/ui/button'
import { EmptyState } from '@/ui/empty-state'

import { useSetupGap } from './use-setup-gap'

/** The empty state for lists that stay empty until setup is done; `fallback` (the list's usual empty state) once it is. */
export function SetupGapState({ className, fallback = null }: { className?: string; fallback?: ReactNode }) {
  const gap = useSetupGap()
  if (!gap) return fallback
  return (
    <EmptyState
      className={className}
      icon={gap.icon}
      title={gap.title}
      description={gap.description}
      action={
        <Button asChild variant="primary" size="sm">
          <Link to="/welcome">
            {gap.action} <ArrowRight />
          </Link>
        </Button>
      }
    />
  )
}
