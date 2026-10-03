import { useQuery } from '@tanstack/react-query'
import { createFileRoute, Link, useNavigate } from '@tanstack/react-router'
import { Check } from 'lucide-react'
import { AnimatePresence, motion, useReducedMotion } from 'motion/react'

import { Logo } from '@/app/shell/logo'
import { requireMe } from '@/features/auth/guard'
import { AlertsStep } from '@/features/onboarding/alerts-step'
import { ProfileStep } from '@/features/onboarding/profile-step'
import { onboardingQuery, skipOnboarding } from '@/features/onboarding/queries'
import { ReadyStep } from '@/features/onboarding/ready-step'
import { ResumeStep } from '@/features/onboarding/resume-step'
import { SearchStep } from '@/features/onboarding/search-step'
import { firstOpenStep, STEPS, type StepKey, stepDone } from '@/features/onboarding/steps'
import { cn } from '@/lib/cn'

const isStep = (v: unknown): v is StepKey => STEPS.some((s) => s.key === v)

export const Route = createFileRoute('/welcome')({
  validateSearch: (s: Record<string, unknown>): { step?: StepKey } => ({ step: isStep(s.step) ? s.step : undefined }),
  beforeLoad: async ({ context, location }) => {
    const me = await requireMe(context.queryClient, location.href)
    return { me }
  },
  loader: ({ context }) => context.queryClient.ensureQueryData(onboardingQuery),
  component: Welcome,
})

function Welcome() {
  const { me } = Route.useRouteContext()
  const search = Route.useSearch()
  const navigate = useNavigate({ from: '/welcome' })
  const { data: status } = useQuery(onboardingQuery)
  const reduce = useReducedMotion()

  const current = search.step ?? firstOpenStep(status)
  const index = STEPS.findIndex((s) => s.key === current)
  const step = STEPS[index]!
  const go = (key: StepKey) => void navigate({ search: { step: key } })
  const next = () => go(STEPS[Math.min(index + 1, STEPS.length - 1)]!.key)
  const back = index > 0 ? () => go(STEPS[index - 1]!.key) : undefined
  const firstName = me.name?.split(' ')[0]

  return (
    <div className="min-h-dvh lg:grid lg:grid-cols-[340px_minmax(0,1fr)]">
      {/* step rail */}
      <aside className="relative hidden flex-col gap-10 border-r border-line bg-surface/50 px-8 py-8 lg:flex">
        <Logo />
        <div className="flex flex-col gap-2">
          <p className="font-mono text-[11px] tracking-[0.16em] text-accent uppercase">Setup</p>
          <h2 className="text-2xl font-bold">{firstName ? `Welcome, ${firstName}` : 'Welcome'}</h2>
          <p className="text-sm text-muted">About five minutes. You can change everything later.</p>
        </div>
        <ol className="flex flex-col">
          {STEPS.map((s, i) => {
            const done = stepDone(s.key, status)
            const active = s.key === current
            return (
              <li key={s.key} className="relative flex gap-4 pb-7 last:pb-0">
                {i < STEPS.length - 1 ? (
                  <span
                    aria-hidden
                    className={cn(
                      'absolute top-8 left-[15px] h-[calc(100%-32px)] w-px',
                      done ? 'bg-accent/60' : 'bg-line',
                    )}
                  />
                ) : null}
                <button
                  type="button"
                  onClick={() => go(s.key)}
                  className="group flex gap-4 text-left"
                  aria-current={active ? 'step' : undefined}
                >
                  <span
                    className={cn(
                      'relative grid size-8 shrink-0 place-items-center rounded-full border font-mono text-xs transition-colors',
                      done && 'border-accent bg-accent text-accent-ink',
                      !done && active && 'border-accent text-accent',
                      !done && !active && 'border-line text-faint group-hover:border-line-strong',
                    )}
                  >
                    {done ? <Check className="size-4" aria-hidden /> : i + 1}
                    {active ? (
                      <span aria-hidden className="absolute inset-[-5px] rounded-full border border-accent/30" />
                    ) : null}
                  </span>
                  <span className="flex flex-col gap-0.5 pt-1">
                    <span className={cn('text-sm font-medium', active ? 'text-fg' : 'text-muted group-hover:text-fg')}>
                      {s.title}
                      {s.optional ? <span className="ml-2 text-xs font-normal text-faint">Optional</span> : null}
                    </span>
                    <span className="text-[13px] text-faint">{s.summary}</span>
                  </span>
                </button>
              </li>
            )
          })}
        </ol>
        <Link
          to="/"
          onClick={() => skipOnboarding()}
          className="mt-auto text-[13px] text-muted underline-offset-4 hover:text-fg hover:underline"
        >
          Finish later and look around
        </Link>
      </aside>

      {/* content */}
      <div className="flex min-h-dvh flex-col">
        <header className="sticky top-0 z-10 flex flex-col gap-3 border-b border-line bg-ink/85 px-5 py-4 backdrop-blur-xl lg:hidden">
          <div className="flex items-center justify-between">
            <Logo />
            <Link to="/" onClick={() => skipOnboarding()} className="text-[13px] text-muted">
              Finish later
            </Link>
          </div>
          <div className="flex gap-1.5" aria-hidden>
            {STEPS.map((s, i) => (
              <span
                key={s.key}
                className={cn(
                  'h-1 flex-1 rounded-full',
                  i <= index || stepDone(s.key, status) ? 'bg-accent' : 'bg-line',
                )}
              />
            ))}
          </div>
        </header>

        <main className="mx-auto flex w-full max-w-[680px] flex-1 flex-col px-5 pt-8 pb-16 sm:px-8 lg:pt-16">
          <p className="mb-2 font-mono text-xs text-faint">
            Step {index + 1} of {STEPS.length}
          </p>
          <AnimatePresence mode="wait" initial={false}>
            <motion.div
              key={current}
              initial={reduce ? false : { opacity: 0, x: 16 }}
              animate={{ opacity: 1, x: 0 }}
              exit={reduce ? undefined : { opacity: 0, x: -16 }}
              transition={{ duration: 0.22, ease: [0.2, 0.8, 0.2, 1] }}
              className="flex flex-col gap-8"
            >
              <div className="flex flex-col gap-2">
                <h1 className="text-[30px] leading-tight font-bold sm:text-[36px]">{step.title}</h1>
                <p className="text-[15px] text-muted">{step.summary}</p>
              </div>
              {current === 'profile' ? <ProfileStep me={me} onDone={next} /> : null}
              {current === 'resume' ? <ResumeStep onDone={next} onBack={back} /> : null}
              {current === 'search' ? <SearchStep onDone={next} onBack={back} /> : null}
              {current === 'alerts' ? <AlertsStep onDone={next} onBack={back} /> : null}
              {current === 'ready' ? <ReadyStep status={status} onGoTo={go} /> : null}
            </motion.div>
          </AnimatePresence>
        </main>
      </div>
    </div>
  )
}
