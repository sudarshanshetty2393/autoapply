import { useMutation, useQuery } from '@tanstack/react-query'
import { createFileRoute, redirect, useNavigate } from '@tanstack/react-router'
import { ArrowRight, ChevronDown, ShieldCheck, TriangleAlert } from 'lucide-react'
import { useState } from 'react'

import { api, errorMessage, unwrap } from '@/api/client'
import { queryClient } from '@/app/query-client'
import { Logo } from '@/app/shell/logo'
import { ActivityTicker, LoginAmbient } from '@/features/auth/login-ambient'
import { PipelineScene } from '@/features/auth/pipeline-scene'
import { meQuery } from '@/features/auth/queries'
import { Button } from '@/ui/button'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'

const LOGIN_ERRORS: Record<string, string> = {
  not_invited: "This Google account isn't invited yet. Ask the admin to invite this email, then sign in again.",
  disabled: 'This account has been turned off. Contact the admin to turn it back on.',
  cancelled: 'Sign-in was cancelled. Try again when you are ready.',
  expired: 'The sign-in took too long. Start again.',
  unverified: "Google says this email isn't verified. Verify it in your Google account, then try again.",
  other_account: 'This email is linked to a different Google account. Sign in with that one.',
  failed: "Google sign-in didn't work. Try again in a moment.",
}

const safeNext = (next?: string) => (next && next.startsWith('/') && !next.startsWith('//') ? next : '/')

export const Route = createFileRoute('/login')({
  validateSearch: (s: Record<string, unknown>): { next?: string; error?: string } => ({
    next: typeof s.next === 'string' ? s.next : undefined,
    error: typeof s.error === 'string' ? s.error : undefined,
  }),
  // already signed in: go straight to the app
  beforeLoad: async ({ search }) => {
    const me = await queryClient.ensureQueryData(meQuery).catch(() => null)
    if (me) throw redirect({ to: safeNext(search.next) })
  },
  component: Login,
})

const configQuery = {
  queryKey: ['auth-config'],
  queryFn: () => unwrap(api.GET('/api/v1/auth/config')),
  staleTime: Infinity,
}

function Login() {
  const { next, error } = Route.useSearch()
  const config = useQuery(configQuery)
  const errorText = error ? (LOGIN_ERRORS[error] ?? LOGIN_ERRORS.failed) : undefined

  return (
    <div className="relative min-h-dvh overflow-hidden bg-ink">
      {/* the live pipeline: full screen on desktop, a band above the card on phones */}
      <PipelineScene className="absolute inset-0 hidden size-full lg:block" focusX={0.44} />
      <PipelineScene className="absolute inset-x-0 top-0 h-[38dvh] w-full lg:hidden" focusX={0} />
      <div
        aria-hidden
        className="pointer-events-none absolute inset-0 hidden bg-[linear-gradient(90deg,var(--ink)_0%,var(--ink)_34%,color-mix(in_srgb,var(--ink)_70%,transparent)_46%,transparent_62%)] lg:block"
      />
      <div
        aria-hidden
        className="pointer-events-none absolute inset-x-0 top-[22dvh] h-[17dvh] bg-[linear-gradient(180deg,transparent,var(--ink))] lg:hidden"
      />
      <LoginAmbient className="absolute inset-0 lg:right-auto lg:w-[60%] lg:[mask-image:linear-gradient(90deg,black_55%,transparent)]" />

      <main className="relative z-10 flex min-h-dvh flex-col px-5 pt-[calc(38dvh-24px)] pb-8 sm:px-10 lg:w-[46%] lg:max-w-[620px] lg:justify-center lg:px-16 lg:py-12">
        <div className="flex w-full max-w-[440px] flex-col gap-8">
          <Logo />

          <div className="flex flex-col gap-4">
            <p className="font-mono text-[11px] tracking-[0.16em] text-accent uppercase">Invite-only beta</p>
            <h1 className="text-[40px] leading-[1.02] font-extrabold tracking-[-0.03em] sm:text-[52px]">
              Your job search, running{' '}
              <span className="animate-sweep bg-[linear-gradient(100deg,var(--fg)_40%,var(--accent-strong)_50%,var(--fg)_60%)] [background-size:250%_100%] bg-clip-text text-transparent">
                while you sleep.
              </span>
            </h1>
            <p className="max-w-[42ch] text-[15.5px] leading-relaxed text-muted">
              AutoApply reads every new opening at the companies you pick, matches it to your best resume, and fills the
              application. You only review what needs you.
            </p>
          </div>

          {errorText ? (
            <div
              role="alert"
              className="flex gap-3 rounded-xl border border-bad/35 bg-bad-soft px-4 py-3 text-sm text-fg"
            >
              <TriangleAlert className="mt-0.5 size-4 shrink-0 text-bad" aria-hidden />
              <p>{errorText}</p>
            </div>
          ) : null}

          <div className="flex flex-col gap-3">
            {config.data?.googleEnabled === false ? (
              <p className="rounded-xl border border-line bg-surface px-4 py-3 text-sm text-muted">
                Google sign-in isn't set up on this server yet.
              </p>
            ) : (
              <Button asChild variant="primary" size="lg" className="w-full text-[15px]">
                <a href={`/api/v1/auth/login?next=${encodeURIComponent(safeNext(next))}`}>
                  <GoogleMark />
                  Continue with Google
                </a>
              </Button>
            )}
            {config.data?.devLogin ? <DevLogin next={safeNext(next)} /> : null}
          </div>

          <ActivityTicker />

          <p className="flex items-start gap-2 text-[13px] text-faint">
            <ShieldCheck className="mt-px size-4 shrink-0" aria-hidden />
            Dry run is on until you switch it off: forms are filled and checked, never submitted without you.
          </p>
        </div>
      </main>
    </div>
  )
}

function DevLogin({ next }: { next: string }) {
  const navigate = useNavigate()
  const [open, setOpen] = useState(false)
  const [email, setEmail] = useState('')
  const login = useMutation({
    mutationFn: () => unwrap(api.POST('/api/v1/auth/dev-login', { body: { email } })),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['me'] })
      void navigate({ to: next })
    },
  })

  return (
    <div className="rounded-xl border border-dashed border-line">
      <button
        type="button"
        onClick={() => setOpen((o) => !o)}
        aria-expanded={open}
        className="flex w-full items-center justify-between px-4 py-2.5 text-[13px] text-muted hover:text-fg"
      >
        Local dev sign-in
        <ChevronDown className={`size-4 transition-transform ${open ? 'rotate-180' : ''}`} aria-hidden />
      </button>
      {open ? (
        <form
          className="flex flex-col gap-3 border-t border-dashed border-line px-4 pt-3 pb-4"
          onSubmit={(e) => {
            e.preventDefault()
            login.mutate()
          }}
        >
          <Field
            id="dev-email"
            label="Email"
            hint="Works only on a local backend with dev login on."
            error={login.error ? errorMessage(login.error) : undefined}
          >
            <Input
              id="dev-email"
              type="email"
              required
              autoComplete="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="you@gmail.com"
            />
          </Field>
          <Button type="submit" loading={login.isPending}>
            Sign in <ArrowRight />
          </Button>
        </form>
      ) : null}
    </div>
  )
}

function GoogleMark() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden className="!size-[18px]">
      <path
        fill="#4285F4"
        d="M21.6 12.2c0-.7-.1-1.4-.2-2H12v3.8h5.4a4.6 4.6 0 0 1-2 3v2.5h3.3c1.9-1.8 2.9-4.4 2.9-7.3z"
      />
      <path
        fill="#34A853"
        d="M12 22c2.7 0 5-.9 6.7-2.5l-3.3-2.5c-.9.6-2 1-3.4 1-2.6 0-4.8-1.8-5.6-4.1H3v2.6A10 10 0 0 0 12 22z"
      />
      <path fill="#FBBC05" d="M6.4 13.9a6 6 0 0 1 0-3.8V7.5H3a10 10 0 0 0 0 9z" />
      <path
        fill="#EA4335"
        d="M12 6c1.4 0 2.7.5 3.8 1.5l2.9-2.9A9.7 9.7 0 0 0 12 2 10 10 0 0 0 3 7.5l3.4 2.6C7.2 7.8 9.4 6 12 6z"
      />
    </svg>
  )
}
