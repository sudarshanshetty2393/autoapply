import { ArrowLeft, ArrowRight } from 'lucide-react'
import type { ReactNode } from 'react'

import { Button } from '@/ui/button'

/** Back / Continue row at the bottom of each wizard step. */
export function StepActions({
  onBack,
  continueLabel = 'Continue',
  loading,
  disabled,
  type = 'submit',
  onContinue,
  extra,
}: {
  onBack?: () => void
  continueLabel?: string
  loading?: boolean
  disabled?: boolean
  type?: 'submit' | 'button'
  onContinue?: () => void
  extra?: ReactNode
}) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-3 border-t border-line pt-6">
      {onBack ? (
        <Button type="button" variant="ghost" onClick={onBack}>
          <ArrowLeft /> Back
        </Button>
      ) : (
        <span />
      )}
      <div className="flex items-center gap-3">
        {extra}
        <Button type={type} variant="primary" size="lg" loading={loading} disabled={disabled} onClick={onContinue}>
          {continueLabel} <ArrowRight />
        </Button>
      </div>
    </div>
  )
}
