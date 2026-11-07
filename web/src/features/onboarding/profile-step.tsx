import { zodResolver } from '@hookform/resolvers/zod'
import { useQuery } from '@tanstack/react-query'
import { useEffect } from 'react'
import { Controller, useForm } from 'react-hook-form'
import { z } from 'zod'

import { errorMessage } from '@/api/client'
import type { Me } from '@/features/auth/queries'
import { COUNTRY_CODES } from '@/features/profile/options'
import { EMPTY_PROFILE, type Profile, profileQuery, useSaveProfile } from '@/features/profile/queries'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'
import { Select } from '@/ui/select'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

import { StepActions } from './step-actions'

const optionalUrl = z.union([z.literal(''), z.url('Enter a full link, starting with https://')])
const optionalNumber = (max: number, label: string) =>
  z.union([z.literal(''), z.coerce.number().min(0, `${label} can't be negative`).max(max, `${label} looks too high`)])

const schema = z.object({
  fullName: z.string().trim().min(2, 'Enter your full name').max(120),
  email: z.email('Enter a valid email'),
  countryCode: z.string(),
  phone: z
    .string()
    .trim()
    .regex(/^\d{6,15}$/, 'Digits only, 6 to 15 of them'),
  city: z.string().trim().max(80),
  linkedin: optionalUrl,
  github: optionalUrl,
  years: optionalNumber(50, 'Years'),
  months: optionalNumber(11, 'Months'),
  currentCtc: optionalNumber(1000, 'Current CTC'),
  expectedCtc: optionalNumber(1000, 'Expected CTC'),
  noticeDays: optionalNumber(365, 'Notice period'),
  college: z.string().trim().max(150, 'Keep it under 150 characters'),
  university: z.string().trim().max(150, 'Keep it under 150 characters'),
})

type FormValues = z.input<typeof schema>
type Parsed = z.output<typeof schema>

const num = (v: number | '' | undefined) => (v === '' || v === undefined ? null : v)
const text = (v: string) => (v.trim() ? v.trim() : null)

function defaults(p: Profile | undefined, me: Me): FormValues {
  const exp = p?.employment.totalExperience
  return {
    fullName: p?.personal.fullName ?? me.name ?? '',
    email: p?.personal.email ?? me.email,
    countryCode: p?.personal.phone?.countryCode ?? '+91',
    phone: p?.personal.phone?.number ?? '',
    city: p?.location.currentCity ?? '',
    linkedin: p?.links.linkedin ?? '',
    github: p?.links.github ?? '',
    years: exp ? String(exp.years) : '',
    months: exp ? String(exp.months) : '',
    currentCtc: p?.compensation.currentCtcLpa != null ? String(p.compensation.currentCtcLpa) : '',
    expectedCtc: p?.compensation.expectedCtcLpa != null ? String(p.compensation.expectedCtcLpa) : '',
    noticeDays: p?.compensation.noticePeriodDays != null ? String(p.compensation.noticePeriodDays) : '',
    college: p?.education.college ?? '',
    university: p?.education.university ?? '',
  }
}

export function ProfileStep({ me, onDone }: { me: Me; onDone: () => void }) {
  const profile = useQuery(profileQuery)
  const save = useSaveProfile()
  const form = useForm<FormValues, unknown, Parsed>({
    resolver: zodResolver(schema),
    defaultValues: defaults(undefined, me),
  })
  const { register, handleSubmit, control, reset, formState } = form
  const e = formState.errors

  useEffect(() => {
    if (profile.data) reset(defaults(profile.data, me))
  }, [profile.data, me, reset])

  if (profile.isPending) return <FormSkeleton />

  const onSubmit = handleSubmit((v) => {
    const p = { ...EMPTY_PROFILE, ...profile.data }
    const hasExp = v.years !== '' || v.months !== ''
    save.mutate(
      {
        // each section replaces what is stored, so keep the fields this step doesn't show
        personal: {
          ...p.personal,
          fullName: v.fullName.trim(),
          email: v.email,
          phone: { countryCode: v.countryCode, number: v.phone },
        },
        location: {
          ...p.location,
          currentCity: text(v.city),
        },
        links: { ...p.links, linkedin: text(v.linkedin), github: text(v.github) },
        employment: {
          ...p.employment,
          totalExperience: hasExp ? { years: num(v.years) ?? 0, months: num(v.months) ?? 0 } : null,
        },
        compensation: {
          ...p.compensation,
          currentCtcLpa: num(v.currentCtc),
          expectedCtcLpa: num(v.expectedCtc),
          noticePeriodDays: num(v.noticeDays),
        },
        education: { ...p.education, college: text(v.college), university: text(v.university) },
      },
      {
        onSuccess: () => {
          toast.success('Profile saved')
          onDone()
        },
        onError: (err) => toast.error(errorMessage(err)),
      },
    )
  })

  return (
    <form onSubmit={onSubmit} noValidate className="flex flex-col gap-8">
      <section className="grid gap-5 sm:grid-cols-2">
        <Field id="fullName" label="Full name" error={e.fullName?.message} className="sm:col-span-2">
          <Input id="fullName" autoComplete="name" aria-invalid={!!e.fullName} {...register('fullName')} />
        </Field>
        <Field id="email" label="Email for applications" hint="Companies reply here." error={e.email?.message}>
          <Input id="email" type="email" autoComplete="email" aria-invalid={!!e.email} {...register('email')} />
        </Field>
        <Field id="phone" label="Phone" error={e.phone?.message}>
          <div className="flex gap-2">
            <Controller
              control={control}
              name="countryCode"
              render={({ field }) => (
                <Select
                  value={field.value}
                  onChange={field.onChange}
                  options={COUNTRY_CODES}
                  className="w-28 shrink-0"
                  aria-label="Country code"
                />
              )}
            />
            <Input
              id="phone"
              inputMode="numeric"
              autoComplete="tel-national"
              aria-invalid={!!e.phone}
              {...register('phone')}
            />
          </div>
        </Field>
        <Field id="city" label="Current city" optional>
          <Input id="city" autoComplete="address-level2" placeholder="Bengaluru" {...register('city')} />
        </Field>
        <Field id="linkedin" label="LinkedIn" optional error={e.linkedin?.message}>
          <Input id="linkedin" type="url" placeholder="https://www.linkedin.com/in/…" {...register('linkedin')} />
        </Field>
        <Field id="github" label="GitHub" optional error={e.github?.message} className="sm:col-span-2">
          <Input id="github" type="url" placeholder="https://github.com/…" {...register('github')} />
        </Field>
      </section>

      <section className="flex flex-col gap-5">
        <div className="flex flex-col gap-1">
          <h2 className="text-lg font-semibold">Experience and pay</h2>
          <p className="text-sm text-muted">
            Forms often ask these. Leave blank anything you'd rather answer case by case.
          </p>
        </div>
        <div className="grid gap-5 sm:grid-cols-3">
          <Field id="years" label="Total experience" error={e.years?.message ?? e.months?.message}>
            <div className="flex gap-2">
              <Input id="years" inputMode="numeric" placeholder="Years" aria-label="Years" {...register('years')} />
              <Input id="months" inputMode="numeric" placeholder="Months" aria-label="Months" {...register('months')} />
            </div>
          </Field>
          <Field id="currentCtc" label="Current CTC (LPA)" error={e.currentCtc?.message}>
            <Input id="currentCtc" inputMode="decimal" placeholder="18" {...register('currentCtc')} />
          </Field>
          <Field id="expectedCtc" label="Expected CTC (LPA)" error={e.expectedCtc?.message}>
            <Input id="expectedCtc" inputMode="decimal" placeholder="25" {...register('expectedCtc')} />
          </Field>
          <Field id="noticeDays" label="Notice period (days)" error={e.noticeDays?.message}>
            <Input id="noticeDays" inputMode="numeric" placeholder="30" {...register('noticeDays')} />
          </Field>
        </div>
      </section>

      <section className="flex flex-col gap-5">
        <div className="flex flex-col gap-1">
          <h2 className="text-lg font-semibold">Education</h2>
          <p className="text-sm text-muted">
            Forms ask for your college and often your university too. Degree, branch and scores are on the Profile page.
          </p>
        </div>
        <div className="grid gap-5 sm:grid-cols-2">
          <Field id="college" label="College" optional error={e.college?.message}>
            <Input id="college" placeholder="B.M.S. Institute of Technology" {...register('college')} />
          </Field>
          <Field
            id="university"
            label="University"
            optional
            hint="The one your college is affiliated to, if any."
            error={e.university?.message}
          >
            <Input id="university" placeholder="Visvesvaraya Technological University" {...register('university')} />
          </Field>
        </div>
      </section>

      <StepActions loading={save.isPending} continueLabel="Save and continue" />
    </form>
  )
}

function FormSkeleton() {
  return (
    <div className="grid gap-5 sm:grid-cols-2" aria-busy>
      {Array.from({ length: 6 }, (_, i) => (
        <div key={i} className="flex flex-col gap-2">
          <Skeleton className="h-4 w-24" />
          <Skeleton className="h-10 w-full" />
        </div>
      ))}
    </div>
  )
}
