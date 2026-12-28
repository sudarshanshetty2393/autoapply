import { Bot, ShieldCheck, TriangleAlert } from 'lucide-react'

import { ActivityTicker, LoginAmbient } from './login-ambient'
import { PipelineScene } from './pipeline-scene'
import { BOT_LIVE } from './plans'

/**
 * The first screen: the sign-in column on the left over the live pipeline (full screen on desktop, a band above the
 * column on phones).
 */
export function LandingHero({
  loginHref,
  errorText,
  googleEnabled,
}: {
  loginHref: string
  errorText?: string
  googleEnabled: boolean
}) {
  return (
    <div id="top" tabIndex={-1} className="relative min-h-dvh overflow-hidden bg-ink outline-none">
      <PipelineScene className="absolute inset-0 hidden size-full lg:block" focusX={0.44} />
      <PipelineScene className="absolute inset-x-0 top-0 h-[38dvh] w-full lg:hidden" focusX={0} />
      <div
        aria-hidden
        className="pointer-events-none absolute inset-0 hidden bg-[linear-gradient(90deg,var(--ink)_0%,var(--ink)_34%,color-mix(in_srgb,var(--ink)_72%,transparent)_46%,transparent_62%)] lg:block"
      />
      <div
        aria-hidden
        className="pointer-events-none absolute inset-x-0 top-[22dvh] h-[17dvh] bg-[linear-gradient(180deg,transparent,var(--ink))] lg:hidden"
      />
      <LoginAmbient className="absolute inset-0 lg:right-auto lg:w-[60%] lg:[mask-image:linear-gradient(90deg,black_55%,transparent)]" />

      <div className="relative z-10 flex min-h-dvh flex-col px-5 pt-[calc(38dvh-4px)] pb-8 sm:px-10 lg:w-[46%] lg:max-w-[620px] lg:justify-center lg:px-16 lg:pt-[84px] lg:pb-12">
        <div className="flex w-full max-w-[440px] flex-col gap-[30px]">
          <div className="flex flex-col gap-4">
            <p className="font-mono text-[11px] tracking-[0.16em] text-amber uppercase">
              Built for job seekers in India
            </p>
            <h1 className="font-display text-[clamp(40px,4.4vw,56px)] leading-[1.02] font-bold tracking-[-0.025em] text-fg">
              Your job search, running{' '}
              <span className="animate-sweep bg-[linear-gradient(100deg,var(--fg)_40%,var(--gold)_50%,var(--fg)_60%)] [background-size:250%_100%] bg-clip-text text-transparent">
                while you sleep.
              </span>
            </h1>
            <p className="max-w-[42ch] text-[15.5px] leading-[1.65] text-muted">
              JobStride reads every new opening at the companies you pick, matches it to your best resume, and fills the
              application form for you. You check it and send it.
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

          {googleEnabled ? (
            <a
              href={loginHref}
              className="flex h-[50px] w-full items-center justify-center gap-2.5 rounded-xl bg-accent text-[15px] font-semibold text-accent-ink shadow-[0_10px_24px_-12px_color-mix(in_srgb,var(--accent)_70%,transparent)] transition-[transform,box-shadow] duration-150 hover:-translate-y-px hover:shadow-[0_14px_30px_-12px_color-mix(in_srgb,var(--accent)_75%,transparent)] focus-visible:outline-gold active:translate-y-px"
            >
              {/* Google's mark sits on white, as its brand rules ask, in both themes */}
              <span className="grid size-[22px] place-items-center rounded-md bg-white">
                <GoogleMark />
              </span>
              Start free with Google
            </a>
          ) : (
            <p className="rounded-xl border border-line bg-surface px-4 py-3 text-sm text-muted">
              Google sign-in isn't set up on this server yet.
            </p>
          )}

          <ActivityTicker />

          <p className="flex items-start gap-2 text-[13px] leading-relaxed text-faint">
            <ShieldCheck className="mt-0.5 size-4 shrink-0" aria-hidden />
            {BOT_LIVE
              ? 'Dry run is on until you switch it off: forms are filled and checked, never submitted without you.'
              : 'Nothing is sent without you: you check every form and click Submit yourself.'}
          </p>
          {BOT_LIVE ? null : (
            <p className="-mt-4 flex items-start gap-2 text-[13px] leading-relaxed text-faint">
              <Bot className="mt-0.5 size-4 shrink-0" aria-hidden />
              Coming soon: a bot that fills and sends the jobs you approve.
            </p>
          )}
        </div>
      </div>
    </div>
  )
}

function GoogleMark() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden className="size-4">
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
