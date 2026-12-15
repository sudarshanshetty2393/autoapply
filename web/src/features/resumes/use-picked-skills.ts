import { useState } from 'react'

/**
 * The skills a form has picked. Until the user changes the selection it follows the saved skills, or else the
 * suggestions, which arrive while the resume is still being read; afterwards it is the user's own list.
 */
export function usePickedSkills(saved: string[], suggested: string[]) {
  const [own, setOwn] = useState<string[] | null>(null)
  return [own ?? (saved.length ? saved : suggested), setOwn] as const
}
