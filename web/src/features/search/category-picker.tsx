import { MultiSegmented } from '@/ui/segmented'

import { CATEGORY_GROUPS, JOB_CATEGORIES } from './options'

/** Pick job categories from the fixed list, shown in two groups. */
export function CategoryPicker({ value, onChange }: { value: string[]; onChange: (v: string[]) => void }) {
  return (
    <div className="flex flex-col gap-3">
      {CATEGORY_GROUPS.map((group) => {
        const options = JOB_CATEGORIES.filter((c) => c.group === group)
        const inGroup = (v: string) => options.some((o) => o.value === v)
        return (
          <div key={group} className="flex flex-col gap-1.5">
            <span className="text-xs font-medium text-muted">{group}</span>
            <MultiSegmented
              label={`${group} categories`}
              value={value.filter(inGroup)}
              // keep the other group's picks; list order follows JOB_CATEGORIES
              onChange={(picked) => {
                const next = new Set([...value.filter((v) => !inGroup(v)), ...picked])
                onChange(JOB_CATEGORIES.map((c) => c.value as string).filter((v) => next.has(v)))
              }}
              options={options.map((o) => ({ value: o.value, label: o.label }))}
            />
          </div>
        )
      })}
    </div>
  )
}
