import type { ReactNode } from 'react'

import { cn } from '@/lib/cn'

/** Title row at the top of every page. */
export function PageHeader({
  title,
  description,
  actions,
  className,
}: {
  title: ReactNode
  description?: ReactNode
  actions?: ReactNode
  className?: string
}) {
  return (
    <div className={cn('flex flex-wrap items-end justify-between gap-4', className)}>
      <div className="flex min-w-0 flex-col gap-1.5">
        <h1 className="text-[28px] leading-tight font-bold sm:text-[32px]">{title}</h1>
        {description ? <p className="max-w-2xl text-[15px] text-muted">{description}</p> : null}
      </div>
      {actions ? <div className="flex flex-wrap items-center gap-2">{actions}</div> : null}
    </div>
  )
}

export function Page({ children, className }: { children: ReactNode; className?: string }) {
  return (
    <div className={cn('mx-auto flex w-full max-w-[1240px] flex-col gap-6 px-4 pt-6 pb-24 sm:px-8 sm:pt-8', className)}>
      {children}
    </div>
  )
}
