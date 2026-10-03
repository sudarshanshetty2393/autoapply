import * as SliderPrimitive from '@radix-ui/react-slider'

import { cn } from '@/lib/cn'

/** One thumb on a track; the filled part is the accent colour. */
export function Slider({
  value,
  onChange,
  min = 0,
  max = 100,
  step = 1,
  label,
  className,
  tone = 'accent',
}: {
  value: number
  onChange: (v: number) => void
  min?: number
  max?: number
  step?: number
  label: string
  className?: string
  tone?: 'accent' | 'amber'
}) {
  return (
    <SliderPrimitive.Root
      value={[value]}
      onValueChange={(v) => v[0] !== undefined && onChange(v[0])}
      min={min}
      max={max}
      step={step}
      className={cn('relative flex h-5 w-full touch-none items-center select-none', className)}
    >
      <SliderPrimitive.Track className="relative h-1.5 grow overflow-hidden rounded-full bg-raised">
        <SliderPrimitive.Range className={cn('absolute h-full', tone === 'amber' ? 'bg-amber' : 'bg-accent')} />
      </SliderPrimitive.Track>
      <SliderPrimitive.Thumb
        aria-label={label}
        className="block size-4 rounded-full border-2 border-accent bg-surface shadow transition-transform outline-none hover:scale-110 focus-visible:ring-4 focus-visible:ring-accent/25"
      />
    </SliderPrimitive.Root>
  )
}
