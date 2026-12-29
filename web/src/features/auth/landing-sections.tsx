import { Link } from '@tanstack/react-router'
import { Activity, Check, File, Globe, House, IndianRupee, List, Plus } from 'lucide-react'
import type { ReactNode } from 'react'

import { Logo, LogoMark } from '@/app/shell/logo'
import { cn } from '@/lib/cn'

import { PillArrow, PillLink } from './landing-nav'
import { MENU } from './landing-scroll'
import { BOT_LIVE, formatInr, PLANS, pricePeriod } from './plans'
import { Reveal } from './reveal'
import { useReveal } from './use-reveal'

// The sections below the hero on the public landing page. Copy is the approved design's, word for word.

function Section({
  id,
  alt,
  label,
  className,
  children,
}: {
  id?: string
  alt?: boolean
  label?: string
  className?: string
  children: ReactNode
}) {
  return (
    <section
      id={id}
      aria-labelledby={label}
      tabIndex={id ? -1 : undefined}
      className={cn(
        'relative z-[1] scroll-mt-16 border-t border-line px-6 py-24 outline-none',
        alt ? 'bg-[color-mix(in_srgb,var(--surface)_55%,var(--ink))]' : 'bg-ink',
      )}
    >
      <div className={cn('mx-auto flex max-w-[1160px] flex-col gap-10', className)}>{children}</div>
    </section>
  )
}

function Head({
  id,
  kicker,
  title,
  lede,
  center,
  children,
}: {
  id: string
  kicker?: string
  title: string
  lede?: string
  center?: boolean
  children?: ReactNode
}) {
  return (
    <Reveal className={cn('flex max-w-[760px] flex-col gap-3', center && 'mx-auto items-center text-center')}>
      {kicker ? <p className="font-mono text-[11.5px] tracking-[0.16em] text-amber uppercase">{kicker}</p> : null}
      <h2
        id={id}
        className="font-display text-[clamp(30px,3.6vw,44px)] leading-[1.08] font-bold tracking-[-0.02em] text-balance text-fg"
      >
        {title}
      </h2>
      {lede ? <p className="max-w-[60ch] text-[17px] leading-[1.6] text-pretty text-muted">{lede}</p> : null}
      {children}
    </Reveal>
  )
}

/** A list with round bronze ticks; the optional second line is quieter. */
function Ticks({ items }: { items: [string, string?][] }) {
  return (
    <ul className="mt-2 flex flex-col gap-3 text-[15.5px] leading-[1.6] text-fg">
      {items.map(([main, sub]) => (
        <li key={main} className="relative pl-[34px]">
          <span
            aria-hidden
            className="absolute top-0.5 left-0 grid size-[22px] place-items-center rounded-full bg-amber-soft text-amber"
          >
            <Check className="size-3" strokeWidth={3} />
          </span>
          {main}
          {sub ? <span className="block text-[14.5px] text-muted">{sub}</span> : null}
        </li>
      ))}
    </ul>
  )
}

const card = 'rounded-2xl border border-line bg-surface'

// ---- how it works

const STEPS = [
  {
    title: 'Tell us what you want',
    body: 'Pick the kind of work, your experience, where you can work and your minimum salary. Upload your resume.',
    meta: 'About 5 minutes',
  },
  {
    title: 'We read new openings',
    body: "JobStride checks the careers pages of 200+ companies every few minutes and reads each new job the moment it's posted.",
    meta: 'Every 10 minutes',
  },
  {
    title: 'The AI explains each match',
    body: "For every job that fits, the AI reads your resume and the job together and tells you why it fits and what's missing.",
    meta: 'Reasons and gaps',
  },
  {
    title: BOT_LIVE ? 'You approve, it applies' : 'You apply, with less typing',
    body: BOT_LIVE
      ? 'Approve the ones you like. JobStride fills the form with your best resume; on other sites the extension fills it for you.'
      : 'Pick the ones you like. Your answers and best resume are ready, and the Chrome extension helps you fill in the form.',
    meta: BOT_LIVE ? 'Nothing sent without you' : 'You click Submit',
  },
]

export function HowItWorks() {
  return (
    <Section id="how" label="how-title">
      <Head
        id="how-title"
        kicker="How it works"
        title="From “I need a job” to applying, in four steps"
        lede="Set it up once in about five minutes. After that, JobStride keeps looking every day and shows you what fits."
      />
      <ol className="grid grid-cols-1 gap-4 min-[561px]:grid-cols-2 min-[961px]:grid-cols-4">
        {STEPS.map((s, i) => (
          <Reveal
            as="li"
            key={s.title}
            className={cn(card, 'flex flex-col gap-2.5 p-[22px] hover:-translate-y-[3px] hover:shadow-panel')}
          >
            <span className="font-mono text-[13px] font-bold text-amber">{String(i + 1).padStart(2, '0')}</span>
            <h3 className="font-sans text-[18px] leading-[1.25] font-semibold tracking-normal text-fg">{s.title}</h3>
            <p className="text-[14.5px] leading-[1.6] text-muted">{s.body}</p>
            <span className="mt-auto font-mono text-[11.5px] tracking-[0.04em] text-faint">{s.meta}</span>
          </Reveal>
        ))}
      </ol>
    </Section>
  )
}

// ---- AI fit review

export function FitReview() {
  return (
    <Section id="fit" alt label="fit-title">
      <div className="grid grid-cols-1 items-center gap-7 min-[961px]:grid-cols-[1fr_1.05fr] min-[961px]:gap-12">
        <Head
          id="fit-title"
          kicker="AI fit review"
          title="Know why a job fits before you apply"
          lede="Keyword matching misses good jobs and lets bad ones through. JobStride's AI reads your resume and the full job description together, the way a recruiter would."
        >
          <Ticks
            items={[
              ['A fit score from 0 to 100', 'Strong, Good, Stretch or Weak'],
              ['Three reasons it fits', 'with evidence from your resume'],
              ['The gaps, before the recruiter sees them', "“Asks for Kubernetes; your resume doesn't show it”"],
              ['The right resume for each job', 'when you have more than one'],
              ['Your name, email and phone are removed', 'before anything reaches the AI'],
            ]}
          />
        </Head>
        <FitCard />
      </div>
    </Section>
  )
}

const RING = 2 * Math.PI * 28

function FitCard() {
  const { ref, seen, className, style } = useReveal<HTMLDivElement>()
  const score = 86
  return (
    <div
      ref={ref}
      style={style}
      className={cn(className, card, 'flex flex-col gap-3.5 rounded-[18px] p-[22px] shadow-panel')}
    >
      <div className="flex justify-between gap-3">
        <div>
          <p className="text-[18px] font-semibold text-fg">Associate SDE</p>
          <p className="text-[13px] text-muted">Hevo Data · Bengaluru · Hybrid · 2 days ago</p>
        </div>
        <span className="sr-only">Fit score {score}</span>
        <svg viewBox="0 0 64 64" aria-hidden className="size-16 shrink-0">
          <circle cx="32" cy="32" r="28" fill="none" strokeWidth="6" className="stroke-raised" />
          <circle
            cx="32"
            cy="32"
            r="28"
            fill="none"
            strokeWidth="6"
            strokeLinecap="round"
            transform="rotate(-90 32 32)"
            strokeDasharray={RING}
            strokeDashoffset={seen ? RING * (1 - score / 100) : RING}
            className="stroke-good transition-[stroke-dashoffset] duration-[1400ms] ease-[cubic-bezier(0.2,0.7,0.2,1)]"
          />
          <text x="32" y="38" textAnchor="middle" className="fill-fg font-display text-[17px] font-bold">
            {score}
          </text>
        </svg>
      </div>
      <span className="self-start rounded-full bg-good-soft px-[11px] py-[3px] text-[12.5px] font-semibold text-good">
        Strong fit
      </span>
      <p className="font-mono text-[11px] tracking-[0.12em] text-faint uppercase">Why it fits</p>
      <ul className="flex flex-col gap-[7px] text-sm text-fg">
        {[
          'Built REST services in Java and Spring Boot for 2 years',
          'Asks for 0–2 years; you have 1.5 years full-time',
          'Your PostgreSQL project matches their data work',
        ].map((t) => (
          <li key={t} className="flex gap-2">
            <Check className="mt-0.5 size-4 shrink-0 text-good" strokeWidth={3} aria-hidden />
            {t}
          </li>
        ))}
      </ul>
      <p className="font-mono text-[11px] tracking-[0.12em] text-faint uppercase">Gaps</p>
      <ul className="flex flex-col gap-[7px] text-sm text-muted">
        <li className="flex gap-2">
          <span aria-hidden className="w-4 shrink-0 text-center text-faint">
            –
          </span>
          Asks for TypeScript; your resume doesn't show it
        </li>
      </ul>
      <div className="flex flex-wrap items-center justify-between gap-2.5 border-t border-line pt-3.5 text-[13px] text-muted">
        <span>Resume picked: Backend</span>
        <span className="font-mono text-[10.5px] tracking-[0.08em] text-faint uppercase">Sample</span>
      </div>
    </div>
  )
}

// ---- Chrome extension

function MockField({ label, value, kind }: { label: string; value: string; kind: 'filled' | 'yours' }) {
  return (
    <div className="flex flex-col gap-[5px] text-[12.5px] text-muted min-[561px]:max-w-[60%]">
      {label}
      <span
        className={cn(
          'flex h-[30px] items-center rounded-lg border bg-ink px-2.5 text-[13px] font-medium',
          kind === 'filled'
            ? 'border-[color-mix(in_srgb,var(--good)_45%,var(--line))] text-fg'
            : 'border-dashed border-gold text-faint',
        )}
      >
        {value}
      </span>
    </div>
  )
}

export function ExtensionSection() {
  return (
    <Section id="extension" label="extension-title">
      <div className="grid grid-cols-1 items-center gap-7 min-[961px]:grid-cols-[1.05fr_1fr] min-[961px]:gap-12">
        <Reveal
          as="figure"
          aria-label="The JobStride extension filling a Workday application"
          className={cn(card, 'overflow-hidden shadow-panel max-[960px]:order-2')}
        >
          <div className="flex items-center gap-1.5 border-b border-line bg-raised px-3.5 py-2.5 text-xs text-muted">
            <i className="size-[9px] rounded-full bg-line-strong" />
            <i className="size-[9px] rounded-full bg-line-strong" />
            <i className="size-[9px] rounded-full bg-line-strong" />
            <span className="ml-2.5 min-w-0 flex-1 truncate rounded-[7px] border border-line bg-surface px-2.5 py-0.5">
              company.wd3.myworkdayjobs.com / apply
            </span>
          </div>
          <div className="relative flex min-h-[270px] flex-col gap-3 p-[22px]">
            <MockField label="First name" value="Sudarshan" kind="filled" />
            <MockField label="Phone" value="98765 43210" kind="filled" />
            <MockField label="Notice period" value="Immediate" kind="filled" />
            <MockField label="I agree to the privacy notice" value="Yours to tick" kind="yours" />
            <div className="flex flex-col gap-2 rounded-[14px] border border-line-strong bg-surface p-3.5 text-[12.5px] shadow-panel min-[561px]:absolute min-[561px]:right-4 min-[561px]:bottom-4 min-[561px]:w-[220px]">
              <span className="flex items-center gap-[7px] text-[13px] font-semibold text-fg">
                <LogoMark className="size-[18px]" />
                JobStride
              </span>
              {[
                ['This step', '12 filled'],
                ['Check', '1'],
                ['Yours', '1'],
              ].map(([k, v]) => (
                <div key={k} className="flex justify-between text-muted">
                  <span>{k}</span>
                  <b className="font-semibold text-fg">{v}</b>
                </div>
              ))}
              <span className="rounded-[9px] bg-accent p-[7px] text-center font-semibold text-accent-ink">
                Fill this step
              </span>
            </div>
          </div>
        </Reveal>
        <Head
          id="extension-title"
          kicker="Chrome extension"
          title="Help on every careers site, even Workday"
          lede="Application forms are long, and Workday's have many steps. The JobStride extension sits on the page and fills each step for you, in your own browser."
        >
          <Ticks
            items={[
              ['Fills each step from your profile and saved answers', 'name, phone, education, notice period, salary'],
              ['Uploads the resume picked for that job'],
              ['Never submits and never ticks consent boxes', 'you check and click Submit yourself'],
              ['Remembers new answers you type', 'so the next form is faster'],
              ['Marks the job applied in JobStride when you submit'],
            ]}
          />
        </Head>
      </div>
    </Section>
  )
}

// ---- for freshers

const FRESHER_FEATURES = [
  {
    Icon: Activity,
    title: 'No senior jobs in your list',
    body: 'Pick “Fresher (0–1 yrs)” and Senior, Lead and Manager roles never show up. No skip words to set.',
  },
  {
    Icon: File,
    title: 'Projects count',
    body: 'The AI reads your college and personal projects, not just job titles, so a strong project still gets you matched.',
  },
  {
    Icon: Globe,
    title: 'Remote jobs you can really take',
    body: 'Only remote jobs that hire from India. “Remote – US only” never wastes your time.',
  },
  {
    Icon: House,
    title: 'Companies that hire freshers',
    body: 'Graduate and campus programmes at Indian product companies and global teams in India, checked every day.',
  },
  {
    Icon: IndianRupee,
    title: 'Salary in LPA',
    body: "Set a minimum in lakhs per year. Jobs that don't list a salary are estimated from the company's usual bands.",
  },
  {
    Icon: List,
    title: 'Internships when you want them',
    body: "One switch adds internships to your matches; turn it off when you're ready for full-time roles.",
  },
]

export function Freshers() {
  return (
    <Section id="freshers" alt label="freshers-title">
      <Head
        id="freshers-title"
        center
        kicker="For freshers"
        title="Built for your first job, not just your next one"
        lede="Most job tools are made for people with years of experience. JobStride makes sure a fresher sees jobs a fresher can actually get."
      />
      <div className="grid grid-cols-1 gap-4 min-[561px]:grid-cols-2 min-[961px]:grid-cols-3">
        {FRESHER_FEATURES.map(({ Icon, title, body }) => (
          <Reveal key={title} className={cn(card, 'flex flex-col gap-2 p-[22px]')}>
            <span className="grid size-[38px] place-items-center rounded-[11px] bg-amber-soft text-amber">
              <Icon className="size-[19px]" aria-hidden />
            </span>
            <h3 className="mt-1 font-sans text-[17px] font-semibold tracking-normal text-fg">{title}</h3>
            <p className="text-[14.5px] leading-[1.6] text-muted">{body}</p>
          </Reveal>
        ))}
      </div>
    </Section>
  )
}

// ---- pricing

function Soon() {
  return (
    <span className="ml-1 rounded-[5px] bg-amber-soft px-[5px] py-px font-mono text-[10px] tracking-[0.06em] whitespace-nowrap text-amber uppercase">
      Coming soon
    </span>
  )
}

export function Pricing({ signUpHref }: { signUpHref: string }) {
  return (
    <Section id="pricing" label="pricing-title">
      <Head
        id="pricing-title"
        center
        kicker="Pricing"
        title="Start free. Upgrade when it's working for you."
        lede="Every plan includes the AI fit review and you always choose where to apply. A paid plan lasts 30 days and never renews automatically."
      />
      <ul className="grid grid-cols-1 items-stretch gap-4 min-[961px]:grid-cols-3">
        {PLANS.map((p) => (
          <Reveal
            as="li"
            key={p.name}
            className={cn(
              card,
              'relative flex flex-col gap-3.5 rounded-[18px] p-6',
              p.popular && 'border-fg shadow-[0_0_0_1px_var(--fg),var(--shadow)]',
            )}
          >
            {p.popular ? (
              <span className="absolute -top-[11px] left-6 rounded-full bg-accent px-2.5 py-[3px] text-[11px] font-semibold text-accent-ink">
                Most popular
              </span>
            ) : null}
            <h3 className="font-sans text-[17px] font-semibold tracking-normal text-fg">{p.name}</h3>
            <p className="flex flex-wrap items-baseline gap-1.5">
              <b className="font-display text-[36px] leading-none font-bold text-fg tabular-nums">
                {formatInr(p.priceInr)}
              </b>
              <span className="text-[13.5px] text-muted">{pricePeriod(p)}</span>
            </p>
            <p className="text-sm text-muted">{p.who}</p>
            <ul className="flex flex-1 flex-col gap-[9px] border-t border-line pt-3.5 text-sm leading-[1.5] text-fg">
              {p.features.map((f) => (
                <li key={f.text} className="relative pl-6">
                  <Check className="absolute top-0.5 left-0 size-4 text-good" strokeWidth={3} aria-hidden />
                  {f.text}
                  {f.soon ? <Soon /> : null}
                </li>
              ))}
            </ul>
            <PillLink href={signUpHref} ink={p.popular}>
              {p.cta}
            </PillLink>
          </Reveal>
        ))}
      </ul>
      <p className="text-center text-[13px] text-faint">
        Prices in Indian rupees. Pay with UPI, cards or netbanking.
        {PLANS.some((p) => p.features.some((f) => f.soon))
          ? ' Features marked “Coming soon” are on the way and included when they arrive.'
          : null}
      </p>
    </Section>
  )
}

// ---- privacy and control

const TRUST = [
  BOT_LIVE
    ? ['You approve every application', 'Matches wait for you. Nothing is submitted until you say so.']
    : ['You choose every job', 'Matches wait for you. You decide which ones to apply to.'],
  BOT_LIVE
    ? [
        "Dry run until you're ready",
        'See every form filled and checked, with a screenshot, before you switch on real applying.',
      ]
    : ['You click Submit', 'The extension only fills the form. It never submits and never ticks consent boxes.'],
  ['Contact details hidden from AI', 'Your name, email and phone are removed before the AI reads your resume.'],
  ['Delete everything any time', 'Download your data or delete your account in Settings. It’s gone straight away.'],
]

export function Trust() {
  return (
    <Section id="trust" alt label="trust-title">
      <Head id="trust-title" center kicker="Privacy and control" title="Your job search stays yours" />
      <div className="grid grid-cols-1 gap-3.5 min-[561px]:grid-cols-2 min-[961px]:grid-cols-4">
        {TRUST.map(([title, body]) => (
          <Reveal key={title} className="flex flex-col gap-1.5 rounded-[14px] border border-line bg-surface p-[18px]">
            <h3 className="font-sans text-[15.5px] font-semibold tracking-normal text-fg">{title}</h3>
            <p className="text-sm leading-[1.6] text-muted">{body}</p>
          </Reveal>
        ))}
      </div>
    </Section>
  )
}

// ---- questions

const FAQ = [
  [
    BOT_LIVE ? 'Does JobStride apply to jobs on its own?' : 'How do I apply to a job?',
    BOT_LIVE
      ? "Only after you approve them. On sites JobStride can fill itself (like Greenhouse and Lever) it fills the form and, once you've switched dry run off, sends it. On other sites, like Workday, the Chrome extension fills each step and you click Submit."
      : 'Open the job from JobStride, with your resume and answers ready. On a computer, the Chrome extension can fill in the form. You check it and click Submit.',
  ],
  [
    BOT_LIVE ? "Will it apply to jobs I don't want?" : "What if I don't like a match?",
    BOT_LIVE
      ? "No. Every match shows why it fits and what's missing, and waits for your approval. You can also block companies."
      : "Reject it and it leaves your list. Every match shows why it fits and what's missing, and you can block companies you don't want to see.",
  ],
  [
    'Which companies and sites does it cover?',
    "Over 200 companies hiring in India today, on Greenhouse, Lever, Ashby, Workday, Keka and companies' own careers sites, with more added every week. You can ask for a company to be added.",
  ],
  [
    'Is my data safe?',
    'Your resume and answers are only used for your job search. Contact details are removed before anything reaches the AI, and you can edit it, download it or delete your whole account in the app.',
  ],
  [
    'Do I need the Chrome extension?',
    "No, it's optional. It saves you typing the same details into every form, even on Workday. Everything else works from the website on your phone or laptop.",
  ],
  [
    'Will my plan renew automatically?',
    "No. You pay once for 30 days. When they end you're back on Free, nothing more is charged, and your data stays until you delete it.",
  ],
  [
    'Can I get a refund?',
    'No, purchases are final, so try the Free plan first. If you were charged twice, or paid and didn’t get your plan, write to us and we’ll fix it or return your money.',
  ],
]

export function Faq() {
  return (
    <Section id="faq" label="faq-title">
      <Head id="faq-title" center kicker="Questions" title="Good to know" />
      <div className="mx-auto flex w-full max-w-[820px] flex-col gap-2.5">
        {FAQ.map(([q, a]) => (
          <Reveal as="details" key={q} className="group rounded-[14px] border border-line bg-surface px-5 py-1">
            <summary className="flex cursor-pointer list-none justify-between gap-4 rounded-md py-4 text-base font-semibold text-fg focus-visible:outline-gold [&::-webkit-details-marker]:hidden">
              {q}
              <Plus
                aria-hidden
                className="mt-0.5 size-5 shrink-0 text-amber transition-transform duration-200 group-open:rotate-45"
                strokeWidth={1.75}
              />
            </summary>
            <p className="mb-[18px] max-w-[68ch] text-[15px] leading-[1.6] text-muted">{a}</p>
          </Reveal>
        ))}
      </div>
    </Section>
  )
}

// ---- the last call to action and the footer

export function FinalCta({ signUpHref }: { signUpHref: string }) {
  return (
    <Section alt label="final-title" className="items-center text-center">
      <Head
        id="final-title"
        center
        title="Your next job is already posted somewhere."
        lede="Let JobStride find it, explain it and help you fill it in. Free to start, no card needed."
      />
      <Reveal className="flex flex-wrap justify-center gap-3">
        <PillLink href={signUpHref} ink className="px-[26px] py-[13px] text-base">
          Start free <PillArrow>→</PillArrow>
        </PillLink>
        <PillLink href="#how" className="px-[26px] py-[13px] text-base">
          See how it works
        </PillLink>
      </Reveal>
    </Section>
  )
}

const colTitle = 'font-mono text-[11px] tracking-[0.12em] text-faint uppercase'
const colLink = 'text-muted hover:text-fg'

export function SiteFooter() {
  return (
    <footer className="relative z-[1] border-t border-line bg-ink px-6 py-10">
      <div className="mx-auto flex max-w-[1160px] flex-wrap items-start justify-between gap-7">
        <div className="flex flex-col gap-2.5">
          <Logo />
          <p className="max-w-[34ch] text-[13px] leading-[1.6] text-faint">
            Your job search, in strides. Made in India for job seekers in India.
          </p>
        </div>
        <nav aria-label="Footer" className="flex flex-wrap gap-12 text-sm">
          <div className="flex flex-col gap-2">
            <p className={colTitle}>Product</p>
            {MENU.filter((m) => m.id !== 'freshers').map((m) => (
              <a key={m.id} href={`#${m.id}`} className={colLink}>
                {m.label}
              </a>
            ))}
          </div>
          <div className="flex flex-col gap-2">
            <p className={colTitle}>Help</p>
            {/* a page of the backend's, not of this app */}
            <a href="/job-openings" className={colLink}>
              Jobs in India
            </a>
            <a href="#faq" className={colLink}>
              FAQ
            </a>
            <Link to="/about" className={colLink}>
              About us
            </Link>
            <Link to="/contact" className={colLink}>
              Contact us
            </Link>
            <span className="text-fg select-all">support@jobstride.in</span>
          </div>
          <div className="flex flex-col gap-2">
            <p className={colTitle}>Legal</p>
            <Link to="/privacy" className={colLink}>
              Privacy
            </Link>
            <Link to="/terms" className={colLink}>
              Terms
            </Link>
            <Link to="/refunds" className={colLink}>
              Refunds and cancellations
            </Link>
            <Link to="/bot" className={colLink}>
              About our crawler
            </Link>
          </div>
        </nav>
      </div>
    </footer>
  )
}
