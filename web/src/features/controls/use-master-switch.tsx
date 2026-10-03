import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { toast } from '@/ui/toaster'

import { PauseDialog, StopDialog } from './master-switch'
import { useStart } from './queries'

/** Start, pause and stop with their dialogs. Render <SwitchDialogs> once and call open*(). */
export function useMasterSwitch() {
  const start = useStart()
  const [pauseOpen, setPauseOpen] = useState(false)
  const [stopOpen, setStopOpen] = useState(false)

  const doStart = () =>
    start.mutate(undefined, {
      onSuccess: (c) =>
        toast.success('Applying started', { description: c.dryRun ? 'Dry run: nothing is submitted.' : undefined }),
      onError: (err) => toast.error(errorMessage(err)),
    })

  const dialogs = (
    <>
      <PauseDialog open={pauseOpen} onOpenChange={setPauseOpen} />
      <StopDialog open={stopOpen} onOpenChange={setStopOpen} />
    </>
  )

  return {
    start: doStart,
    starting: start.isPending,
    openPause: () => setPauseOpen(true),
    openStop: () => setStopOpen(true),
    dialogs,
  }
}
