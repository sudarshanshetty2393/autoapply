import * as ToggleGroup from '@radix-ui/react-toggle-group'

import { cn } from '@/lib/cn'

import type { Option } from './select'

/** Pick one (or several, with `multiple`) of a few options shown side by side. */
export function Segmented({
  value,
  onChange,
  options,
  label,
  className,
}: {
  value: string
  onChange: (v: string) => void
  options: Option[]
  label: string
  className?: string
}) {
  return (
    <ToggleGroup.Root
      type="single"
      value={value}
      onValueChange={(v) => v && onChange(v)}
      aria-label={label}
      className={cn('inline-flex flex-wrap gap-1 rounded-xl border border-line bg-surface p-1', className)}
    >
      {options.map((o) => (
        <ToggleGroup.Item
          key={o.value}
          value={o.value}
          className="h-8 rounded-lg px-3 text-[13px] font-medium text-muted transition-colors hover:text-fg data-[state=on]:bg-raised data-[state=on]:text-fg data-[state=on]:shadow-[inset_0_0_0_1px_var(--line)]"
        >
          {o.label}
        </ToggleGroup.Item>
      ))}
    </ToggleGroup.Root>
  )
}

export function MultiSegmented({
  value,
  onChange,
  options,
  label,
}: {
  value: string[]
  onChange: (v: string[]) => void
  options: Option[]
  label: string
}) {
  return (
    <ToggleGroup.Root
      type="multiple"
      value={value}
      onValueChange={onChange}
      aria-label={label}
      className="inline-flex flex-wrap gap-1 rounded-xl border border-line bg-surface p-1"
    >
      {options.map((o) => (
        <ToggleGroup.Item
          key={o.value}
          value={o.value}
          className="h-8 rounded-lg px-3 text-[13px] font-medium text-muted transition-colors hover:text-fg data-[state=on]:bg-accent-soft data-[state=on]:text-accent data-[state=on]:shadow-[inset_0_0_0_1px_color-mix(in_srgb,var(--accent)_35%,transparent)]"
        >
          {o.label}
        </ToggleGroup.Item>
      ))}
    </ToggleGroup.Root>
  )
}
