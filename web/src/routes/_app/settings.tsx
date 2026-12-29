import { createFileRoute, useNavigate } from '@tanstack/react-router'

import { useBot } from '@/features/bot/use-bot'
import { AccountSettings } from '@/features/settings/account'
import { AlertSettingsPanel } from '@/features/settings/alerts'
import { ApplyingSettings } from '@/features/settings/applying'
import { ExtensionSettings } from '@/features/settings/extension'
import { SalaryBands } from '@/features/settings/salary-bands'
import { Page, PageHeader } from '@/ui/page'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/ui/tabs'

const TABS = [
  { key: 'applying', label: 'Applying' },
  { key: 'alerts', label: 'Alerts' },
  { key: 'extension', label: 'Extension' },
  { key: 'salary', label: 'Salary bands' },
  { key: 'account', label: 'Account' },
] as const

type Tab = (typeof TABS)[number]['key']
const isTab = (v: unknown): v is Tab => TABS.some((t) => t.key === v)

export const Route = createFileRoute('/_app/settings')({
  validateSearch: (s: Record<string, unknown>): { tab?: Tab } => ({
    tab: isTab(s.tab) ? s.tab : undefined,
  }),
  component: SettingsPage,
})

function SettingsPage() {
  const bot = useBot()
  const tabs = TABS.filter((t) => bot || t.key !== 'applying')
  const first = tabs[0]!.key
  const search = Route.useSearch()
  const tab = tabs.find((t) => t.key === search.tab)?.key ?? first
  const navigate = useNavigate({ from: '/settings' })

  return (
    <Page className="max-w-[960px]">
      <PageHeader
        title="Settings"
        description={
          bot
            ? 'How fast and when the bot applies, where alerts go, the browser extension and your account.'
            : 'Where alerts go, the browser extension, usual salaries by company, and your account.'
        }
      />
      <Tabs
        className="flex flex-col gap-6"
        value={tab}
        onValueChange={(v) =>
          void navigate({ search: { tab: isTab(v) && v !== first ? v : undefined }, replace: true })
        }
      >
        <TabsList>
          {tabs.map((t) => (
            <TabsTrigger key={t.key} value={t.key}>
              {t.label}
            </TabsTrigger>
          ))}
        </TabsList>
        <TabsContent value={tab} className="flex flex-col gap-6 outline-none">
          {tab === 'applying' ? (
            <ApplyingSettings />
          ) : tab === 'alerts' ? (
            <AlertSettingsPanel />
          ) : tab === 'extension' ? (
            <ExtensionSettings />
          ) : tab === 'account' ? (
            <AccountSettings />
          ) : (
            <SalaryBands />
          )}
        </TabsContent>
      </Tabs>
    </Page>
  )
}
