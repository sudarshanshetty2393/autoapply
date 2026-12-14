import { Menu } from 'lucide-react'
import type { ReactNode } from 'react'

import { Logo } from '@/app/shell/logo'
import { cn } from '@/lib/cn'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/ui/menu'

import { MENU, useActiveSection, useScrolled } from './landing-scroll'

const SPY_IDS = ['top', 'how', 'fit', 'extension', 'freshers', 'pricing', 'trust', 'faq'] as const

/** A rounded pill link: outline by default, navy ("ink") for the main call to action. */
export function PillLink({
  href,
  ink,
  className,
  children,
}: {
  href: string
  ink?: boolean
  className?: string
  children: ReactNode
}) {
  return (
    <a
      href={href}
      className={cn(
        'inline-flex items-center justify-center gap-2 rounded-full border px-[18px] py-[9px] text-sm font-medium whitespace-nowrap transition-[transform,box-shadow] duration-150 hover:-translate-y-px hover:shadow-panel focus-visible:outline-gold',
        ink ? 'border-accent bg-accent text-accent-ink' : 'border-line-strong bg-surface text-fg',
        className,
      )}
    >
      {children}
    </a>
  )
}

/** The arrow on the navy pill: gold on navy in light, navy on bronze in dark. */
export function PillArrow({ children = '↗' }: { children?: ReactNode }) {
  return (
    <span aria-hidden className="text-gold in-data-[theme=dark]:text-accent-ink">
      {children}
    </span>
  )
}

/** The fixed bar over the landing page: logo, section menu, sign-in. Solid and blurred once the page scrolls. */
export function LandingNav({ signInHref }: { signInHref: string }) {
  const scrolled = useScrolled()
  const active = useActiveSection(SPY_IDS)

  return (
    <header
      className={cn(
        'fixed inset-x-0 top-0 z-20 border-b pt-[env(safe-area-inset-top)] transition-[background-color,border-color,backdrop-filter] duration-300',
        scrolled ? 'border-line bg-ink/88 backdrop-blur-md' : 'border-transparent',
      )}
    >
      <div className="mx-auto flex max-w-[1240px] items-center gap-5 px-6 py-3.5">
        <a href="#top" aria-label="JobStride, back to the top" className="rounded-md focus-visible:outline-gold">
          <Logo />
        </a>

        <nav aria-label="Sections" className="hidden flex-1 justify-center gap-[26px] text-[14.5px] lg:flex">
          {MENU.map((m) => (
            <a
              key={m.id}
              href={`#${m.id}`}
              aria-current={active === m.id ? 'location' : undefined}
              className={cn(
                'relative rounded-sm text-fg after:absolute after:-bottom-[5px] after:left-0 after:h-[1.5px] after:bg-gold after:transition-[right] after:duration-250 hover:after:right-0 focus-visible:outline-gold',
                active === m.id ? 'after:right-0' : 'after:right-full',
              )}
            >
              {m.label}
            </a>
          ))}
        </nav>

        <div className="hidden gap-2.5 lg:flex">
          <PillLink href={signInHref}>Sign in</PillLink>
          <PillLink href={signInHref} ink>
            Start free <PillArrow />
          </PillLink>
        </div>

        <div className="ml-auto lg:hidden">
          <DropdownMenu modal={false}>
            <DropdownMenuTrigger
              aria-label="Menu"
              className="grid size-10 place-items-center rounded-[10px] border border-line bg-surface text-fg"
            >
              <Menu className="size-[18px]" aria-hidden />
            </DropdownMenuTrigger>
            <DropdownMenuContent className="w-[min(300px,calc(100vw-32px))] rounded-[14px] p-2.5">
              {[...MENU, { id: 'faq', label: 'FAQ' }].map((m) => (
                <DropdownMenuItem key={m.id} asChild>
                  <a href={`#${m.id}`} className="text-[15px]">
                    {m.label}
                  </a>
                </DropdownMenuItem>
              ))}
              <DropdownMenuItem asChild>
                <a href={signInHref} className="text-[15px]">
                  Sign in
                </a>
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>
    </header>
  )
}
