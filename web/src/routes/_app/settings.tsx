import { createFileRoute, useNavigate } from '@tanstack/react-router'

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
] as const

type Tab = (typeof TABS)[number]['key']
const isTab = (v: unknown): v is Tab => TABS.some((t) => t.key === v)

export const Route = createFileRoute('/_app/settings')({
  validateSearch: (s: Record<string, unknown>): { tab?: Tab } => ({
    tab: isTab(s.tab) && s.tab !== 'applying' ? s.tab : undefined,
  }),
  component: SettingsPage,
})

function SettingsPage() {
  const { tab = 'applying' } = Route.useSearch()
  const navigate = useNavigate({ from: '/settings' })

  return (
    <Page className="max-w-[960px]">
      <PageHeader
        title="Settings"
        description="How fast and when the bot applies, where alerts go, and the browser extension."
      />
      <Tabs
        className="flex flex-col gap-6"
        value={tab}
        onValueChange={(v) =>
          void navigate({ search: { tab: isTab(v) && v !== 'applying' ? v : undefined }, replace: true })
        }
      >
        <TabsList>
          {TABS.map((t) => (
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
          ) : (
            <SalaryBands />
          )}
        </TabsContent>
      </Tabs>
    </Page>
  )
}
