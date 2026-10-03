import type { SearchProfile } from './queries'

export type Weights = SearchProfile['weights']
export type WeightKey = keyof Weights

export const WEIGHTS: { key: WeightKey; label: string; hint: string; color: string }[] = [
  { key: 'role', label: 'Title fit', hint: 'How close the job title is to the roles you want', color: 'var(--accent)' },
  {
    key: 'mustHave',
    label: 'Must-have skills',
    hint: 'Skills the job requires that your resume has',
    color: 'var(--good)',
  },
  { key: 'niceToHave', label: 'Nice-to-have skills', hint: 'Bonus skills from the job post', color: 'var(--amber)' },
  {
    key: 'similarity',
    label: 'Overall similarity',
    hint: 'How alike the whole post and resume read',
    color: 'var(--muted)',
  },
]

/**
 * Sets one weight and spreads the difference over the others, in proportion to their size,
 * so the four always add up to 100 (whole numbers).
 */
export function rebalance(w: Weights, key: WeightKey, value: number): Weights {
  const v = Math.max(0, Math.min(100, Math.round(value)))
  const others = WEIGHTS.map((x) => x.key).filter((k) => k !== key)
  const rest = 100 - v
  const before = others.reduce((s, k) => s + w[k], 0)

  const next = { ...w, [key]: v }
  // share `rest` by the old proportions (equally if they were all 0), flooring, then hand out the remainder
  const shares = others.map((k) => {
    const exact = before > 0 ? (w[k] / before) * rest : rest / others.length
    return { k, floor: Math.floor(exact), frac: exact - Math.floor(exact) }
  })
  let left = rest - shares.reduce((s, x) => s + x.floor, 0)
  for (const s of [...shares].sort((a, b) => b.frac - a.frac)) {
    next[s.k] = s.floor + (left > 0 ? 1 : 0)
    left--
  }
  return next
}

export const total = (w: Weights) => w.role + w.mustHave + w.niceToHave + w.similarity
