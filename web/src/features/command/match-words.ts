/** Every typed word must appear in the item; words that start a word in the item rank higher. */
export function matchWords(value: string, search: string) {
  const words = search.toLowerCase().split(/\s+/).filter(Boolean)
  const v = value.toLowerCase()
  if (!words.every((w) => v.includes(w))) return 0
  return words.every((w) => new RegExp(`(^|\\W)${w.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}`).test(v)) ? 1 : 0.5
}
