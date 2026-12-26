import { ClipboardPaste, FileText, type LucideIcon, PenLine } from 'lucide-react'

export type Start = 'RESUME' | 'BLANK' | 'PASTE'

export const STARTS: { value: Start; label: string; hint: string; icon: LucideIcon }[] = [
  { value: 'RESUME', label: 'From my resume', hint: 'One you uploaded, ready to edit', icon: FileText },
  { value: 'BLANK', label: 'From an example', hint: 'Write over a filled-in page', icon: PenLine },
  { value: 'PASTE', label: 'Paste LaTeX', hint: 'Your Overleaf .tex file', icon: ClipboardPaste },
]
