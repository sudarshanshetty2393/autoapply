import { useCallback, useState } from 'react'

import type { AlertSettings } from '@/features/alerts/queries'
import { TelegramLink } from '@/features/alerts/telegram-link'
import { Panel } from '@/ui/panel'

import { StepActions } from './step-actions'

export function AlertsStep({ onDone, onBack }: { onDone: () => void; onBack?: () => void }) {
  const [linked, setLinked] = useState(false)
  const onChange = useCallback((s: AlertSettings) => setLinked(s.telegramLinked), [])

  return (
    <div className="flex flex-col gap-6">
      <Panel className="p-6">
        <TelegramLink onChange={onChange} />
      </Panel>
      <StepActions
        type="button"
        onBack={onBack}
        onContinue={onDone}
        continueLabel={linked ? 'Continue' : 'Skip for now'}
      />
    </div>
  )
}
