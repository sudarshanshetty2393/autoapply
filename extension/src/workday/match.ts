// Choosing the option that means a given answer, the same way the server's applier.PickOption compares text.

export function normalize(s: string): string {
  return s
    .toLowerCase()
    .replace(/[^a-z0-9+#]+/g, ' ')
    .trim()
}

/**
 * pickOption returns the option that best matches want: the same words, then an option that starts with it
 * (or the other way round), then one that contains it; null when none does.
 */
export function pickOption(options: string[], want: string): string | null {
  const w = normalize(want)
  if (!w) return null

  const norm = options.map((o) => ({ o, n: normalize(o) })).filter((x) => x.n)
  const exact = norm.find((x) => x.n === w)
  if (exact) return exact.o

  const starts = norm.filter((x) => x.n.startsWith(w + ' ') || w.startsWith(x.n + ' '))
  if (starts.length) return shortest(starts).o

  const contains = norm.filter(
    (x) => (' ' + x.n + ' ').includes(' ' + w + ' ') || (' ' + w + ' ').includes(' ' + x.n + ' '),
  )
  if (contains.length) return shortest(contains).o

  return null
}

function shortest<T extends { n: string }>(list: T[]): T {
  return list.reduce((a, b) => (b.n.length < a.n.length ? b : a))
}
