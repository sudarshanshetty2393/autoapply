import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'

import { api, type Schemas, unwrap } from '@/api/client'

export type Company = Schemas['company.CompanyResponse']
export type CompanyDetail = Schemas['company.CompanyDetailResponse']

export interface CompanyFilters {
  q?: string
  ats?: string
  type?: string
}

export const companiesQuery = (f: CompanyFilters & { page?: number; pageSize?: number }) =>
  queryOptions({
    queryKey: ['companies', 'list', f],
    queryFn: () => unwrap(api.GET('/api/v1/companies', { params: { query: f } })),
  })

/** The whole directory (it is small), for pickers that show names for stored ids. */
export const companyDirectoryQuery = queryOptions({
  queryKey: ['companies', 'all'],
  queryFn: async () => {
    const all: Company[] = []
    for (let page = 1; page <= 20; page++) {
      const r = await unwrap(api.GET('/api/v1/companies', { params: { query: { page, pageSize: 200 } } }))
      all.push(...r.companies)
      if (all.length >= r.total || r.companies.length === 0) break
    }
    return all
  },
  staleTime: 5 * 60_000,
})

export const companyQuery = (id: string) =>
  queryOptions({
    queryKey: ['companies', 'item', id],
    queryFn: () => unwrap(api.GET('/api/v1/companies/{id}', { params: { path: { id } } })),
    // a newly added company is still being looked at: check again until its job board is known
    refetchInterval: (q) => (q.state.data?.detectStatus === 'PENDING' ? 3000 : false),
  })

export function useAddCompany() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: Schemas['company.AddCompanyRequest']) => unwrap(api.POST('/api/v1/companies', { body })),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['companies'] }),
  })
}

export function useUpdateCompany() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, ...body }: { id: string } & Schemas['company.UpdateCompanyRequest']) =>
      unwrap(api.POST('/api/v1/admin/companies/{id}', { params: { path: { id } }, body })),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['companies'] }),
  })
}

export function useCrawlCompany() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => unwrap(api.POST('/api/v1/admin/companies/{id}/crawl', { params: { path: { id } } })),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['companies'] }),
  })
}

export const COMPANY_TYPES = [
  { value: 'PRODUCT', label: 'Product' },
  { value: 'STARTUP', label: 'Startup' },
  { value: 'MNC', label: 'MNC' },
  { value: 'SERVICE', label: 'Services' },
]

export const ATS_LABEL: Record<string, string> = {
  GREENHOUSE: 'Greenhouse',
  LEVER: 'Lever',
  ASHBY: 'Ashby',
  WORKDAY: 'Workday',
  SMARTRECRUITERS: 'SmartRecruiters',
  WORKABLE: 'Workable',
  RECRUITEE: 'Recruitee',
  DARWINBOX: 'Darwinbox',
  KEKA: 'Keka',
  ZOHO_RECRUIT: 'Zoho Recruit',
  FRESHTEAM: 'Freshteam',
  AMAZON: 'Amazon Jobs',
  EIGHTFOLD: 'Eightfold',
  ORACLE_HCM: 'Oracle Recruiting',
  PHENOM: 'Phenom',
  CAREERS_SITE: 'Own careers site',
  JOB_FEED: 'Own job feed',
  UNKNOWN: 'Unknown',
}

export const CRAWL: Record<Company['crawlStatus'], { label: string; tone: 'neutral' | 'good' | 'bad' | 'amber' }> = {
  NEVER: { label: 'Not checked yet', tone: 'neutral' },
  OK: { label: 'Checked', tone: 'good' },
  FAILED: { label: 'Check failed', tone: 'bad' },
  UNSUPPORTED: { label: 'Job board not supported', tone: 'amber' },
  BLOCKED: { label: 'Site doesn’t allow job readers', tone: 'amber' },
}

/** Your own apply mode for a company; empty goes back to the company's. */
export function useSetMyApplyMode() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, applyMode }: { id: string; applyMode: '' | 'AUTO' | 'MANUAL' }) =>
      unwrap(
        api.POST('/api/v1/companies/{id}/apply-mode', {
          params: { path: { id } },
          body: { applyMode: applyMode || undefined },
        }),
      ),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['companies'] })
      void qc.invalidateQueries({ queryKey: ['manual'] })
    },
  })
}

/** Why a company is applied to by hand. */
export const APPLY_MODE_REASON: Record<string, string> = {
  NO_HANDLER: 'The bot can’t fill this job board’s forms yet.',
  LOGIN_REQUIRED: 'Its careers site asks you to sign in before applying.',
  BLOCKED_REPEATEDLY: 'Its forms hit a login wall or a CAPTCHA several times in a row.',
  SET_BY_ADMIN: 'An admin set it to apply by hand.',
}

/** Whether you apply by hand here: your own choice first, otherwise the company's. */
export const appliesByHand = (c: Pick<Company, 'applyMode' | 'myApplyMode'>) =>
  (c.myApplyMode ?? c.applyMode) === 'MANUAL'
