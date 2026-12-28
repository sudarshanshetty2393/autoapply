import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'

import { meQuery } from '@/features/auth/queries'
import { toast } from '@/ui/toaster'

/**
 * Whether JobStride's bot fills forms by itself on this server (APPLY_BOTENABLED, sent with the signed-in user). While it
 * is off, everything of the bot's is hidden and approved jobs go straight to Apply by hand. Reads what the page guard
 * already loaded; it never asks the server itself.
 */
export function useBot(): boolean {
  return useQuery({ ...meQuery, enabled: false }).data?.botEnabled ?? false
}

export const approveLabel = (bot: boolean) => (bot ? 'Approve and queue' : 'Approve')

/** Says where an approved job went, with a way there. */
export function useApprovedToast() {
  const bot = useBot()
  const navigate = useNavigate()
  return () =>
    bot
      ? toast.success('Approved and queued')
      : toast.success('Approved', {
          description: 'It’s in Apply by hand, with your resume and answers ready.',
          action: { label: 'Open', onClick: () => void navigate({ to: '/manual' }) },
        })
}
