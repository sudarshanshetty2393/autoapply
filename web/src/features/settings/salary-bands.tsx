import { useQuery } from '@tanstack/react-query'
import { IndianRupee, Plus } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { CompanyPicker } from '@/features/companies/company-picker'
import { companyDirectoryQuery } from '@/features/companies/queries'
import { formatLpa } from '@/lib/format'
import { Button } from '@/ui/button'
import { Dialog, DialogContent } from '@/ui/dialog'
import { EmptyState, ErrorState } from '@/ui/empty-state'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'
import { Panel, PanelHeader } from '@/ui/panel'
import { Pill } from '@/ui/pill'
import { Segmented } from '@/ui/segmented'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

import { type SalaryBand, salaryBandsQuery, useSaveSalaryBand } from './queries'

const LEVELS = [
  { value: 'SDE-1', label: 'SDE-1' },
  { value: 'SDE-2', label: 'SDE-2' },
  { value: 'SENIOR', label: 'Senior' },
  { value: 'STAFF', label: 'Staff' },
] as const

type Level = (typeof LEVELS)[number]['value']

export function SalaryBands() {
  const bands = useQuery(salaryBandsQuery)
  const directory = useQuery(companyDirectoryQuery)
  const [editing, setEditing] = useState<Partial<SalaryBand> | null>(null)
  const name = (id: string) => directory.data?.find((c) => c.id === id)?.name ?? '…'

  return (
    <Panel>
      <PanelHeader
        title="Salary bands"
        description="When a job hides its salary, the company's usual band for the level is used instead. Add your own where you know better."
        action={
          <Button variant="secondary" size="sm" onClick={() => setEditing({})}>
            <Plus /> Add band
          </Button>
        }
      />
      <div className="p-5">
        {bands.isPending ? (
          <Skeleton className="h-40" />
        ) : bands.isError ? (
          <ErrorState message={errorMessage(bands.error)} onRetry={() => void bands.refetch()} />
        ) : bands.data.length === 0 ? (
          <EmptyState icon={IndianRupee} title="No bands yet" className="py-8" />
        ) : (
          <div className="overflow-x-auto rounded-xl border border-line">
            <table className="w-full text-sm">
              <thead className="border-b border-line text-left text-xs text-faint">
                <tr>
                  <th className="px-4 py-2.5 font-medium">Company</th>
                  <th className="px-4 py-2.5 font-medium">Level</th>
                  <th className="px-4 py-2.5 text-right font-medium">Band</th>
                  <th className="px-4 py-2.5 font-medium">
                    <span className="sr-only">Source</span>
                  </th>
                </tr>
              </thead>
              <tbody className="divide-y divide-line">
                {[...bands.data]
                  .sort((a, b) => name(a.companyId).localeCompare(name(b.companyId)) || a.level.localeCompare(b.level))
                  .map((b) => (
                    <tr key={`${b.companyId}-${b.level}-${b.source}`} className="hover:bg-raised/40">
                      <td className="px-4 py-2.5">{name(b.companyId)}</td>
                      <td className="px-4 py-2.5 text-muted">
                        {LEVELS.find((l) => l.value === b.level)?.label ?? b.level}
                      </td>
                      <td className="px-4 py-2.5 text-right tabular-nums">
                        {formatLpa(b.minLpa).replace(' LPA', '')}–{formatLpa(b.maxLpa)}
                      </td>
                      <td className="px-4 py-2.5 text-right">
                        {b.yours ? (
                          <button
                            type="button"
                            onClick={() => setEditing(b)}
                            className="text-xs text-accent hover:underline"
                          >
                            Edit
                          </button>
                        ) : (
                          <Pill>Built in</Pill>
                        )}
                      </td>
                    </tr>
                  ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
      <BandDialog band={editing} onClose={() => setEditing(null)} />
    </Panel>
  )
}

function BandDialog({ band, onClose }: { band: Partial<SalaryBand> | null; onClose: () => void }) {
  return (
    <Dialog open={!!band} onOpenChange={(o) => !o && onClose()}>
      {band ? (
        <DialogContent
          title={band.companyId ? 'Edit band' : 'Add a salary band'}
          description="In lakhs per year (LPA)."
        >
          <BandForm key={`${band.companyId}-${band.level}`} band={band} onDone={onClose} />
        </DialogContent>
      ) : null}
    </Dialog>
  )
}

function BandForm({ band, onDone }: { band: Partial<SalaryBand>; onDone: () => void }) {
  const save = useSaveSalaryBand()
  const directory = useQuery(companyDirectoryQuery)
  const [company, setCompany] = useState<string[]>(band.companyId ? [band.companyId] : [])
  const [level, setLevel] = useState<Level>((band.level as Level | undefined) ?? 'SDE-1')
  const [min, setMin] = useState(band.minLpa != null ? String(band.minLpa) : '')
  const [max, setMax] = useState(band.maxLpa != null ? String(band.maxLpa) : '')
  const lo = Number(min)
  const hi = Number(max)
  const error =
    min && max && !(lo > 0 && hi >= lo && hi <= 1000)
      ? 'Use a range like 18 to 30, the first no larger than the second'
      : undefined

  return (
    <form
      className="flex flex-col gap-5"
      onSubmit={(e) => {
        e.preventDefault()
        const companyId = company[0]
        if (!companyId) return
        save.mutate(
          { companyId, level, minLpa: lo, maxLpa: hi },
          {
            onSuccess: () => {
              toast.success('Band saved')
              onDone()
            },
            onError: (err) => toast.error(errorMessage(err)),
          },
        )
      }}
    >
      <Field id="band-co" label="Company">
        {band.companyId ? (
          <Input id="band-co" readOnly value={directory.data?.find((c) => c.id === band.companyId)?.name ?? ''} />
        ) : (
          <CompanyPicker id="band-co" value={company} onChange={(v) => setCompany(v.slice(-1))} />
        )}
      </Field>
      <Field id="band-level" label="Level">
        <Segmented
          label="Level"
          value={level}
          onChange={(v) => setLevel(v as Level)}
          options={[...LEVELS]}
          className="self-start"
        />
      </Field>
      <Field id="band-min" label="Band (LPA)" error={error}>
        <div className="flex items-center gap-2">
          <Input
            id="band-min"
            inputMode="decimal"
            aria-label="From"
            value={min}
            onChange={(e) => setMin(e.target.value)}
            placeholder="18"
          />
          <span className="text-faint">to</span>
          <Input
            inputMode="decimal"
            aria-label="To"
            value={max}
            onChange={(e) => setMax(e.target.value)}
            placeholder="30"
          />
        </div>
      </Field>
      <div className="flex justify-end gap-2">
        <Button variant="ghost" onClick={onDone}>
          Cancel
        </Button>
        <Button
          type="submit"
          variant="primary"
          disabled={!company.length || !min || !max || !!error}
          loading={save.isPending}
        >
          Save band
        </Button>
      </div>
    </form>
  )
}
