import type { Doc } from './queries'

// a section of the user's own is keyed by its place in doc.extra (resumedoc.ExtraKey)
const EXTRA = 'extra:'
export const extraKey = (i: number) => `${EXTRA}${i}`
export const extraIndex = (key: string) => (key.startsWith(EXTRA) ? Number(key.slice(EXTRA.length)) : -1)

/** The section order once the i-th extra section is gone: those after it move up a place. */
export const withoutExtra = (order: string[], i: number) =>
  order
    .filter((k) => k !== extraKey(i))
    .map((k) => {
      const at = extraIndex(k)
      return at > i ? extraKey(at - 1) : k
    })

const SECTIONS = ['summary', 'experience', 'projects', 'skills', 'education', 'certifications', 'achievements']

/** Every section in the resume's own order, those it doesn't have yet last, so they can be filled in. */
export const allSections = (doc: Doc) => {
  const all = [...SECTIONS, ...(doc.extra ?? []).map((_, i) => extraKey(i))]
  return [...new Set([...(doc.sections ?? []), ...all])].filter((s) => all.includes(s))
}
