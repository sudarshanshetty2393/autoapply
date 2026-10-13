const HUES = 6

/** Up to two letters for a name: "Analog Devices" → "AD", "Zscaler" → "ZS". */
export function initials(name: string) {
  const words = name
    .replace(/[^\p{L}\p{N} ]/gu, ' ')
    .trim()
    .split(/\s+/)
    .filter(Boolean)
  if (words.length === 0) return '?'
  if (words.length === 1) return words[0]!.slice(0, 2).toUpperCase()
  return (words[0]![0]! + words[1]![0]!).toUpperCase()
}

/** The same name always gets the same of the theme's badge hues (--mono-1…6). */
export function hueOf(name: string) {
  let h = 0
  for (const ch of name.toLowerCase()) h = (h * 31 + ch.codePointAt(0)!) >>> 0
  return (h % HUES) + 1
}
