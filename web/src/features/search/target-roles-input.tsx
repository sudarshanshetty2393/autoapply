import { ChipInput } from '@/ui/chip-input'

import { blockedTitles } from './draft'
import { titleSuggestions } from './options'
import { TitleBrowser } from './title-browser'

/** Job titles to look for: typed with suggestions, or added from the title browser; warns about titles a skip word blocks. */
export function TargetRolesInput({
  id,
  value,
  onChange,
  categories,
  skipWords,
  invalid,
}: {
  id: string
  value: string[]
  onChange: (v: string[]) => void
  categories: string[]
  skipWords: string[]
  invalid?: boolean
}) {
  const blocked = blockedTitles(value, skipWords)

  return (
    <div className="flex flex-col gap-1.5">
      <ChipInput
        id={id}
        value={value}
        onChange={onChange}
        suggestions={titleSuggestions(categories)}
        invalid={invalid}
      />
      <TitleBrowser categories={categories} value={value} onChange={onChange} />
      {blocked.length ? (
        <p className="rounded-lg border border-amber/30 bg-amber-soft px-3 py-2 text-[13px] text-fg">
          {blocked.length === 1
            ? `“${blocked[0]!.title}” has your skip word “${blocked[0]!.word}”, so it can never match.`
            : `${blocked.map((b) => `“${b.title}”`).join(', ')} have your skip words (${[...new Set(blocked.map((b) => b.word))].join(', ')}), so they can never match.`}{' '}
          Remove the word from “Skip titles with these words” to search for {blocked.length === 1 ? 'it' : 'them'}.
        </p>
      ) : null}
    </div>
  )
}
