import { useQuery } from '@tanstack/react-query'

import { errorMessage } from '@/api/client'
import { type AlertSettings, alertSettingsQuery, useUpdateAlertSettings } from '@/features/alerts/queries'
import { TelegramLink } from '@/features/alerts/telegram-link'
import { useBot } from '@/features/bot/use-bot'
import { Panel, PanelHeader } from '@/ui/panel'
import { Select } from '@/ui/select'
import { Switch } from '@/ui/switch'
import { toast } from '@/ui/toaster'

const KINDS: {
  key: 'onFollowed' | 'onQueue' | 'onFailure' | 'onApplied'
  label: string
  hint: string
  bot?: boolean
}[] = [
  {
    key: 'onFollowed',
    label: 'New jobs at companies you follow',
    hint: 'At most one message an hour, only jobs that fit your resume.',
  },
  {
    key: 'onQueue',
    label: 'Needs you',
    hint: 'A CAPTCHA, a login or a new question stopped an application.',
    bot: true,
  },
  { key: 'onFailure', label: 'Failures', hint: 'An application failed and was not retried.', bot: true },
  {
    key: 'onApplied',
    label: 'Each application sent',
    hint: 'One message per application. Noisy on busy days.',
    bot: true,
  },
]

const HOURS = Array.from({ length: 24 }, (_, h) => ({ value: String(h), label: `${String(h).padStart(2, '0')}:00` }))

export function AlertSettingsPanel() {
  const settings = useQuery(alertSettingsQuery)
  const update = useUpdateAlertSettings()
  const s = settings.data
  const bot = useBot()

  const set = (body: Partial<AlertSettings>) =>
    update.mutate(body, {
      onSuccess: () => toast.success('Alerts updated'),
      onError: (e) => toast.error(errorMessage(e)),
    })

  return (
    <div className="flex flex-col gap-6">
      <Panel className="p-6">
        <TelegramLink allowUnlink />
      </Panel>

      {s?.telegramLinked ? (
        <Panel>
          <PanelHeader
            title="What to send"
            description={
              bot
                ? 'About your own applications and the companies you follow.'
                : 'About your own jobs and the companies you follow.'
            }
          />
          <ul className="flex flex-col divide-y divide-line px-5 pb-2">
            {KINDS.filter((k) => bot || !k.bot).map((k) => (
              <li key={k.key} className="flex items-center justify-between gap-4 py-4">
                <label htmlFor={`al-${k.key}`} className="flex flex-col">
                  <span className="text-sm font-medium">{k.label}</span>
                  <span className="text-[13px] text-muted">{k.hint}</span>
                </label>
                <Switch id={`al-${k.key}`} checked={s[k.key]} onCheckedChange={(v) => set({ [k.key]: v })} />
              </li>
            ))}
            <li className="flex flex-wrap items-center justify-between gap-4 py-4">
              <label htmlFor="al-summary" className="flex flex-col">
                <span className="text-sm font-medium">Daily summary</span>
                <span className="text-[13px] text-muted">
                  {bot
                    ? 'Matches, applications and anything waiting, once a day.'
                    : 'New matches, jobs to apply to and what you applied to, once a day.'}
                </span>
              </label>
              <div className="flex items-center gap-3">
                {s.dailySummary ? (
                  <Select
                    value={String(s.summaryHour)}
                    onChange={(v) => set({ summaryHour: Number(v) })}
                    options={HOURS}
                    className="h-9 w-24"
                    aria-label="Summary time"
                  />
                ) : null}
                <Switch id="al-summary" checked={s.dailySummary} onCheckedChange={(v) => set({ dailySummary: v })} />
              </div>
            </li>
          </ul>
        </Panel>
      ) : null}
    </div>
  )
}
