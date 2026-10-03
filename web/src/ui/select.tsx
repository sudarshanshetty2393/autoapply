import * as SelectPrimitive from '@radix-ui/react-select'
import { Check, ChevronDown } from 'lucide-react'

import { cn } from '@/lib/cn'

export interface Option {
  value: string
  label: string
  hint?: string
}

export function Select({
  id,
  value,
  onChange,
  options,
  placeholder = 'Choose…',
  className,
  'aria-label': ariaLabel,
}: {
  id?: string
  value: string | undefined
  onChange: (v: string) => void
  options: Option[]
  placeholder?: string
  className?: string
  /** needed when no <label> points at the select */
  'aria-label'?: string
}) {
  return (
    <SelectPrimitive.Root value={value} onValueChange={onChange}>
      <SelectPrimitive.Trigger
        id={id}
        aria-label={ariaLabel}
        className={cn(
          'inline-flex h-10 w-full items-center justify-between gap-2 rounded-[10px] border border-line bg-surface px-3 text-left text-sm text-fg outline-none hover:border-line-strong focus-visible:border-accent focus-visible:ring-3 focus-visible:ring-accent/20 data-[placeholder]:text-faint',
          className,
        )}
      >
        <SelectPrimitive.Value placeholder={placeholder} />
        <SelectPrimitive.Icon>
          <ChevronDown className="size-4 text-muted" />
        </SelectPrimitive.Icon>
      </SelectPrimitive.Trigger>
      <SelectPrimitive.Portal>
        <SelectPrimitive.Content
          position="popper"
          sideOffset={6}
          className="z-50 max-h-80 min-w-[var(--radix-select-trigger-width)] overflow-hidden rounded-xl border border-line bg-overlay p-1 shadow-panel data-[state=open]:animate-pop-in"
        >
          <SelectPrimitive.Viewport>
            {options.map((o) => (
              <SelectPrimitive.Item
                key={o.value}
                value={o.value}
                className="relative flex cursor-pointer flex-col rounded-lg py-2 pr-8 pl-2.5 text-sm text-fg outline-none select-none data-[highlighted]:bg-raised"
              >
                <SelectPrimitive.ItemText>{o.label}</SelectPrimitive.ItemText>
                {o.hint ? <span className="text-xs text-muted">{o.hint}</span> : null}
                <SelectPrimitive.ItemIndicator className="absolute top-2.5 right-2.5 text-accent">
                  <Check className="size-4" />
                </SelectPrimitive.ItemIndicator>
              </SelectPrimitive.Item>
            ))}
          </SelectPrimitive.Viewport>
        </SelectPrimitive.Content>
      </SelectPrimitive.Portal>
    </SelectPrimitive.Root>
  )
}
