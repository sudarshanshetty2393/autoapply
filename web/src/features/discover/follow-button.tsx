import { useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Bell, BellRing } from 'lucide-react'

import { alertSettingsQuery } from '@/features/alerts/queries'
import { isLocked, useFeature } from '@/features/plan/queries'
import { Button } from '@/ui/button'
import { toast } from '@/ui/toaster'

import { followedQuery, useFollow } from './queries'

export function FollowButton({ companyId, name }: { companyId: string; name: string }) {
  const followed = useQuery(followedQuery)
  const alerts = useQuery(alertSettingsQuery)
  const navigate = useNavigate()
  const follow = useFollow(companyId)
  const locked = isLocked(useFeature('FOLLOWS'))
  const on = followed.data?.includes(companyId) ?? false

  if (locked && !on) return null // Find jobs → Following says which plan has it

  return (
    <Button
      size="sm"
      variant="secondary"
      aria-pressed={on}
      aria-label={`Follow ${name}`}
      disabled={!followed.data}
      onClick={() =>
        follow.mutate(!on, {
          onSuccess: () => {
            if (on) return
            const sent = alerts.data?.telegramLinked && alerts.data.onFollowed
            toast.success(`Following ${name}`, {
              description: sent
                ? 'New jobs there that fit you are sent to your Telegram.'
                : 'New jobs there are under Following. They can also come to your Telegram.',
              action: sent
                ? undefined
                : {
                    label: 'Set up',
                    onClick: () => void navigate({ to: '/settings', search: { tab: 'alerts' } }),
                  },
            })
          },
        })
      }
    >
      {on ? <BellRing className="text-accent" /> : <Bell />} {on ? 'Following' : 'Follow'}
    </Button>
  )
}
