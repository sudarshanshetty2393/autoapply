import { useQuery } from '@tanstack/react-query'
import { createFileRoute, useNavigate } from '@tanstack/react-router'

import { errorMessage } from '@/api/client'
import { useBot } from '@/features/bot/use-bot'
import { AnswerBank } from '@/features/answers/answer-bank'
import { SkillYears } from '@/features/answers/skill-years'
import { profileQuery } from '@/features/profile/queries'
import { SectionForm } from '@/features/profile/section-form'
import { filled, SECTIONS } from '@/features/profile/sections'
import { cn } from '@/lib/cn'
import { ErrorState } from '@/ui/empty-state'
import { Page, PageHeader } from '@/ui/page'
import { Panel } from '@/ui/panel'
import { Skeleton } from '@/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/ui/tabs'

type Tab = 'profile' | 'answers' | 'skills'
const TABS: { key: Tab; label: string }[] = [
  { key: 'profile', label: 'Profile' },
  { key: 'answers', label: 'Saved answers' },
  { key: 'skills', label: 'Skill years' },
]

export const Route = createFileRoute('/_app/profile')({
  validateSearch: (s: Record<string, unknown>): { tab?: Tab } => ({
    tab: s.tab === 'answers' || s.tab === 'skills' ? s.tab : undefined,
  }),
  component: ProfilePage,
})

function ProfilePage() {
  const bot = useBot()
  const { tab = 'profile' } = Route.useSearch()
  const navigate = useNavigate({ from: '/profile' })

  return (
    <Page>
      <PageHeader
        title="Profile & answers"
        description={
          bot
            ? 'Everything the bot types into forms. The more that is here, the fewer applications stop to ask you.'
            : 'What the extension types into forms for you. The more that is here, the less you type.'
        }
      />
      <Tabs
        className="flex flex-col gap-6"
        value={tab}
        onValueChange={(v) =>
          void navigate({ search: { tab: v === 'profile' ? undefined : (v as Tab) }, replace: true })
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
          {tab === 'profile' ? <ProfileTab /> : tab === 'answers' ? <AnswerBank /> : <SkillYears />}
        </TabsContent>
      </Tabs>
    </Page>
  )
}

function ProfileTab() {
  const profile = useQuery(profileQuery)

  if (profile.isPending)
    return (
      <div className="flex flex-col gap-4">
        {Array.from({ length: 3 }, (_, i) => (
          <Skeleton key={i} className="h-72 rounded-panel" />
        ))}
      </div>
    )
  if (profile.isError)
    return (
      <Panel>
        <ErrorState message={errorMessage(profile.error)} onRetry={() => void profile.refetch()} />
      </Panel>
    )

  return (
    <div className="grid items-start gap-6 lg:grid-cols-[200px_minmax(0,1fr)]">
      <nav aria-label="Profile sections" className="sticky top-6 hidden flex-col gap-0.5 lg:flex">
        {SECTIONS.map((s) => {
          const { n, of } = filled(s, profile.data[s.key] as Record<string, unknown>)
          return (
            <a
              key={s.key}
              href={`#${s.key}`}
              className="flex items-center justify-between gap-2 rounded-lg px-3 py-2 text-[13px] text-muted transition-colors hover:bg-raised hover:text-fg"
            >
              {s.title}
              <span
                className={cn('size-1.5 rounded-full', n === 0 ? 'bg-line-strong' : n === of ? 'bg-good' : 'bg-amber')}
                aria-label={`${n} of ${of} filled`}
              />
            </a>
          )
        })}
      </nav>
      <div className="flex flex-col gap-6">
        {SECTIONS.map((s) => (
          <SectionForm key={s.key} section={s} profile={profile.data} />
        ))}
      </div>
    </div>
  )
}
