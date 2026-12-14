import type { ElementType, ReactNode } from 'react'

import { cn } from '@/lib/cn'

import { useReveal } from './use-reveal'

/** A block that rises into view once, the first time it is scrolled to (see useReveal). */
export function Reveal({
  as: Tag = 'div',
  className,
  children,
  ...rest
}: {
  as?: ElementType
  className?: string
  children?: ReactNode
  'aria-label'?: string
}) {
  const { ref, className: motion, style } = useReveal<HTMLElement>()
  return (
    <Tag ref={ref} className={cn(motion, className)} style={style} {...rest}>
      {children}
    </Tag>
  )
}
