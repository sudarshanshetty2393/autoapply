/** "Good morning" and friends, by the hour of the day. */
export function greeting(hour: number) {
  if (hour < 5) return 'Working late'
  if (hour < 12) return 'Good morning'
  if (hour < 17) return 'Good afternoon'
  return 'Good evening'
}

const firstWord = (s: string | null | undefined) => s?.trim().split(/\s+/)[0] || undefined

/**
 * The name to greet the user by: the first word of the full name in their profile, else the first word of
 * the account name (which may be just the email handle).
 */
export function greetingName(profileFullName: string | null | undefined, accountName: string | null | undefined) {
  return firstWord(profileFullName) ?? firstWord(accountName)
}
