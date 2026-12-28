import * as ToggleGroup from '@radix-ui/react-toggle-group'
import { useQuery } from '@tanstack/react-query'
import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { CheckCircle2, MessageCircleQuestion } from 'lucide-react'
import { AnimatePresence, motion, useReducedMotion } from 'motion/react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { useBot } from '@/features/bot/use-bot'
import { type Question, questionsQuery, useAnswerQuestion } from '@/features/questions/queries'
import { formatWhen } from '@/lib/format'
import { Button } from '@/ui/button'
import { EmptyState, ErrorState } from '@/ui/empty-state'
import { Input, Textarea } from '@/ui/input'
import { Page, PageHeader } from '@/ui/page'
import { Panel } from '@/ui/panel'
import { Select } from '@/ui/select'
import { Skeleton } from '@/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/ui/tabs'
import { toast } from '@/ui/toaster'
import { SetupGapState } from '@/features/onboarding/setup-gap'

type Tab = 'OPEN' | 'ANSWERED'

export const Route = createFileRoute('/_app/questions')({
  validateSearch: (s: Record<string, unknown>): { tab?: Tab } => ({
    tab: s.tab === 'ANSWERED' ? 'ANSWERED' : undefined,
  }),
  component: QuestionsPage,
})

function QuestionsPage() {
  const bot = useBot()
  const { tab = 'OPEN' } = Route.useSearch()
  const navigate = useNavigate({ from: '/questions' })
  const list = useQuery(questionsQuery(tab))
  const reduce = useReducedMotion()

  return (
    <Page className="max-w-[880px]">
      <PageHeader
        title="Questions"
        description={`Form questions ${bot ? "the bot couldn't answer" : 'with no answer in'} ${bot ? 'from your profile' : 'your profile yet'}. Answer once: the answer is saved and reused on every form that asks it.`}
      />
      <Tabs
        className="flex flex-col gap-6"
        value={tab}
        onValueChange={(v) =>
          void navigate({ search: { tab: v === 'ANSWERED' ? 'ANSWERED' : undefined }, replace: true })
        }
      >
        <TabsList>
          <TabsTrigger value="OPEN" count={tab === 'OPEN' ? list.data?.length : undefined}>
            To answer
          </TabsTrigger>
          <TabsTrigger value="ANSWERED">Answered</TabsTrigger>
        </TabsList>
        <TabsContent value={tab} className="flex flex-col gap-6 outline-none">
          {list.isPending ? (
            <div className="flex flex-col gap-4">
              {Array.from({ length: 3 }, (_, i) => (
                <Skeleton key={i} className="h-40 rounded-panel" />
              ))}
            </div>
          ) : list.isError ? (
            <Panel>
              <ErrorState message={errorMessage(list.error)} onRetry={() => void list.refetch()} />
            </Panel>
          ) : list.data.length === 0 ? (
            <Panel>
              {tab === 'OPEN' ? (
                <SetupGapState
                  fallback={
                    <EmptyState
                      icon={CheckCircle2}
                      title="No questions waiting"
                      description="New questions appear here when a form asks something your profile and saved answers don’t cover."
                    />
                  }
                />
              ) : (
                <EmptyState icon={MessageCircleQuestion} title="No answered questions yet" />
              )}
            </Panel>
          ) : (
            <ul className="flex flex-col gap-4">
              <AnimatePresence initial={false}>
                {list.data.map((q) => (
                  <motion.li
                    key={q.id}
                    layout={!reduce}
                    exit={reduce ? undefined : { opacity: 0, x: 40, transition: { duration: 0.22 } }}
                  >
                    {tab === 'OPEN' ? <OpenQuestion q={q} /> : <AnsweredQuestion q={q} />}
                  </motion.li>
                ))}
              </AnimatePresence>
            </ul>
          )}
        </TabsContent>
      </Tabs>
    </Page>
  )
}

const CHOICE_KINDS = new Set(['radio', 'select', 'combobox', 'checkbox'])

function OpenQuestion({ q }: { q: Question }) {
  const answer = useAnswerQuestion()
  const [value, setValue] = useState('')
  const choice = CHOICE_KINDS.has(q.fieldKind) && q.options.length > 0
  const long = !choice && (q.fieldKind === 'textarea' || q.label.length > 80)
  const inputId = `answer-${q.id}`

  const save = () => {
    if (!value.trim()) return
    answer.mutate(
      { id: q.id, value: value.trim() },
      {
        onSuccess: (r) =>
          toast.success('Answer saved', {
            description: r.requeued
              ? `${r.requeued} application${r.requeued === 1 ? '' : 's'} went back to the apply queue.`
              : 'It will be used on every form that asks this.',
          }),
        onError: (err) => toast.error(errorMessage(err)),
      },
    )
  }

  return (
    <Panel className="flex flex-col gap-4 p-5">
      <div className="flex flex-col gap-1.5">
        <label htmlFor={inputId} className="text-[15.5px] leading-snug font-medium">
          {q.label}
        </label>
        <p className="text-xs text-faint">
          Asked {q.occurrences === 1 ? 'once' : `${q.occurrences} times`}
          {q.lastCompany ? `, most recently by ${q.lastCompany}` : ''} · {formatWhen(q.updatedAt)}
        </p>
      </div>

      <form
        className="flex flex-col gap-3"
        onSubmit={(e) => {
          e.preventDefault()
          save()
        }}
      >
        {choice && q.options.length <= 6 ? (
          <ToggleGroup.Root
            type="single"
            value={value}
            onValueChange={setValue}
            aria-label={q.label}
            className="flex flex-wrap gap-2"
          >
            {q.options.map((o, i) => (
              <ToggleGroup.Item
                key={o}
                value={o}
                id={i === 0 ? inputId : undefined}
                className="rounded-xl border border-line bg-surface px-3.5 py-2 text-sm text-muted transition-colors hover:border-line-strong hover:text-fg data-[state=on]:border-accent data-[state=on]:bg-accent-soft data-[state=on]:text-fg"
              >
                {o}
              </ToggleGroup.Item>
            ))}
          </ToggleGroup.Root>
        ) : choice ? (
          <Select
            id={inputId}
            value={value || undefined}
            onChange={setValue}
            options={q.options.map((o) => ({ value: o, label: o }))}
          />
        ) : long ? (
          <Textarea id={inputId} value={value} onChange={(e) => setValue(e.target.value)} placeholder="Your answer" />
        ) : (
          <Input id={inputId} value={value} onChange={(e) => setValue(e.target.value)} placeholder="Your answer" />
        )}
        <div className="flex items-center justify-end gap-3">
          <span className="text-xs text-faint">Saved to your answers and reused everywhere</span>
          <Button type="submit" variant="primary" size="sm" disabled={!value.trim()} loading={answer.isPending}>
            Save answer
          </Button>
        </div>
      </form>
    </Panel>
  )
}

function AnsweredQuestion({ q }: { q: Question }) {
  return (
    <Panel className="flex items-start gap-4 p-5">
      <CheckCircle2 className="mt-0.5 size-5 shrink-0 text-good" aria-hidden />
      <div className="flex min-w-0 flex-col gap-1">
        <p className="text-[15px] font-medium">{q.label}</p>
        <p className="text-xs text-faint">
          Saved in your answers{q.answerKey ? ` as “${q.answerKey}”` : ''}. Change it in Profile &amp; answers.
        </p>
      </div>
    </Panel>
  )
}
