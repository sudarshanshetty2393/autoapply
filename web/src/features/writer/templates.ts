import type { Template } from './queries'

export const TEMPLATES: { value: Template; label: string }[] = [
  { value: 'LATEX', label: 'LaTeX' },
  { value: 'MODERN', label: 'Modern' },
  { value: 'CLASSIC', label: 'Classic' },
]

export const templateLabel = (t: string) => TEMPLATES.find((x) => x.value === t)?.label ?? t
