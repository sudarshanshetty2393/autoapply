import { useQuery, useQueryClient } from '@tanstack/react-query'
import { BellRing, CheckCircle2, ExternalLink, Send } from 'lucide-react'
import { useEffect, useState } from 'react'

import { errorMessage } from '@/api/client'
import { useBot } from '@/features/bot/use-bot'
import { Button } from '@/ui/button'
import { ErrorState } from '@/ui/empty-state'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

import {
  type AlertSettings,
  alertSettingsQuery,
  useSendTestAlert,
  useStartTelegramLink,
  useUnlinkTelegram,
} from './queries'

/** Telegram linking: open the bot, wait for /start, then send a test. Used in setup and in Settings. */
export function TelegramLink({
  onChange,
  allowUnlink,
}: {
  onChange?: (s: AlertSettings) => void
  allowUnlink?: boolean
}) {
  const qc = useQueryClient()
  const [waiting, setWaiting] = useState(false)
  const settings = useQuery({
    ...alertSettingsQuery,
    // after opening the link, check every few seconds until the bot sees /start
    refetchInterval: (q) => (waiting && !q.state.data?.telegramLinked ? 3000 : false),
  })
  const linked = !!settings.data?.telegramLinked

  // once the bot has linked the chat, refresh the setup progress (polling stops by itself: see refetchInterval)
  useEffect(() => {
    if (linked) void qc.invalidateQueries({ queryKey: ['onboarding'] })
  }, [linked, qc])

  useEffect(() => {
    if (settings.data) onChange?.(settings.data)
  }, [settings.data, onChange])

  const link = useStartTelegramLink()
  const bot = useBot()
  const test = useSendTestAlert()
  const unlink = useUnlinkTelegram()

  if (settings.isPending) return <Skeleton className="h-36 w-full rounded-panel" />
  if (settings.isError)
    return <ErrorState message={errorMessage(settings.error)} onRetry={() => void settings.refetch()} />

  const s = settings.data

  const openTelegram = () =>
    link.mutate(undefined, {
      onSuccess: ({ url }) => {
        window.open(url, '_blank', 'noopener')
        setWaiting(true)
      },
      onError: (err) => toast.error(errorMessage(err)),
    })

  return (
    <div className="flex flex-col gap-5">
      <div className="flex items-start gap-4">
        <div className="grid size-11 shrink-0 place-items-center rounded-xl bg-accent-soft text-accent">
          <BellRing className="size-5" aria-hidden />
        </div>
        <div className="flex flex-col gap-1">
          <p className="font-medium">Telegram alerts</p>
          <p className="text-sm text-muted">
            {bot
              ? 'A message when an application needs you (a CAPTCHA, a login, a new question) or fails, and a short summary every evening. Only about your own applications.'
              : 'A message when a company you follow posts a job that fits you, and a short summary every evening: new matches and the jobs waiting for you to apply.'}
          </p>
        </div>
      </div>

      {!s.telegramAvailable ? (
        <p className="rounded-xl bg-raised px-4 py-3 text-sm text-muted">
          Telegram isn't set up on this server yet. You can link it later in Settings.
        </p>
      ) : s.telegramLinked ? (
        <div className="flex flex-wrap items-center gap-3 rounded-xl border border-good/35 bg-good-soft px-4 py-3">
          <p className="flex flex-1 items-center gap-2 text-sm">
            <CheckCircle2 className="size-4 text-good" aria-hidden />
            Linked{s.telegramUsername ? ` to @${s.telegramUsername}` : ''}
          </p>
          <Button
            size="sm"
            variant="secondary"
            loading={test.isPending}
            onClick={() =>
              test.mutate(undefined, {
                onSuccess: () =>
                  toast.success('Test alert sent', { description: 'It should arrive in a few seconds.' }),
                onError: (err) => toast.error(errorMessage(err)),
              })
            }
          >
            <Send /> Send a test
          </Button>
          {allowUnlink ? (
            <Button
              size="sm"
              variant="ghost"
              loading={unlink.isPending}
              onClick={() =>
                unlink.mutate(undefined, {
                  onSuccess: () => toast.success('Telegram unlinked'),
                  onError: (err) => toast.error(errorMessage(err)),
                })
              }
            >
              Unlink
            </Button>
          ) : null}
        </div>
      ) : (
        <div className="flex flex-col gap-3">
          <Button variant="primary" onClick={openTelegram} loading={link.isPending} className="self-start">
            Open Telegram <ExternalLink />
          </Button>
          {waiting ? (
            <p className="flex items-center gap-2 text-sm text-muted" aria-live="polite">
              <span className="size-2 animate-pulse-dot rounded-full bg-accent text-accent" />
              Press Start in Telegram. This page updates by itself.
            </p>
          ) : (
            <p className="text-[13px] text-faint">
              Opens the JobStride bot. Press Start there to connect this account.
            </p>
          )}
        </div>
      )}
    </div>
  )
}
