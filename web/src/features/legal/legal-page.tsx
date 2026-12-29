import { Link } from '@tanstack/react-router'
import type { ReactNode } from 'react'

import { Logo } from '@/app/shell/logo'

/** A plain public page (privacy, terms, the crawler note): readable without signing in. */
export function LegalPage({ title, updated, children }: { title: string; updated: string; children: ReactNode }) {
  return (
    <div className="min-h-dvh bg-ink">
      <main className="mx-auto flex max-w-[720px] flex-col gap-8 px-5 py-10 sm:px-8 sm:py-14">
        <Link to="/login" aria-label="JobStride sign in" className="self-start">
          <Logo />
        </Link>
        <header className="flex flex-col gap-2">
          <h1 className="text-[32px] leading-tight font-extrabold tracking-[-0.02em] sm:text-[40px]">{title}</h1>
          <p className="text-sm text-faint">Last updated {updated}</p>
        </header>
        <div className="flex flex-col gap-6 text-[15px] leading-relaxed text-muted [&_a]:text-accent [&_a]:underline [&_a]:underline-offset-4 [&_h2]:mb-2 [&_h2]:text-lg [&_h2]:font-bold [&_h2]:text-fg [&_li]:ml-5 [&_li]:list-disc [&_strong]:text-fg [&_ul]:flex [&_ul]:flex-col [&_ul]:gap-1.5">
          {children}
        </div>
        <LegalLinks className="border-t border-line pt-6" />
      </main>
    </div>
  )
}

const LINKS = [
  { to: '/about', label: 'About us' },
  { to: '/contact', label: 'Contact us' },
  { to: '/terms', label: 'Terms' },
  { to: '/privacy', label: 'Privacy' },
  { to: '/refunds', label: 'Refunds and cancellations' },
  { to: '/bot', label: 'About our crawler' },
] as const

export function LegalLinks({ className }: { className?: string }) {
  return (
    <nav aria-label="Legal" className={className}>
      <ul className="flex flex-wrap gap-x-5 gap-y-2 text-[13px] text-faint">
        {LINKS.map((l) => (
          <li key={l.to}>
            <Link to={l.to} className="hover:text-fg">
              {l.label}
            </Link>
          </li>
        ))}
      </ul>
    </nav>
  )
}
