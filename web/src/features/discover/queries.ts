import { keepPreviousData, queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'

import { api, errorMessage, type Schemas, unwrap } from '@/api/client'
import { toast } from '@/ui/toaster'

export type JobCard = Schemas['discover.JobCard']
export type JobList = Schemas['discover.ListResponse']
export type JobDetail = Schemas['discover.DetailResponse']
export type JobCompare = Schemas['discover.CompareResponse']
export type CompareSkill = Schemas['discover.CompareSkill']
export type JobCheck = Schemas['discover.CheckResponse']
export type Draft = Schemas['discover.DraftResponse']
export type Referral = Schemas['discover.ReferralResponse']
export type ReferralPerson = Schemas['discover.ReferralPerson']
export type DraftKind = Schemas['discover.DraftRequest']['kind']

export interface JobSearch {
  q?: string
  mine?: boolean
  saved?: boolean
  followed?: boolean
  kinds?: string
  cities?: string
  modes?: string
  band?: string
  skill?: string
  companyId?: string
  abroad?: boolean
  days?: number
  sort?: string
  page?: number
}

export const jobsQuery = (p: JobSearch) =>
  queryOptions({
    queryKey: ['discover', 'list', p],
    queryFn: () => unwrap(api.GET('/api/v1/discover/jobs', { params: { query: p } })),
    placeholderData: keepPreviousData,
    staleTime: 60_000,
  })

export const jobDetailQuery = (id: string) =>
  queryOptions({
    queryKey: ['discover', 'job', id],
    queryFn: () => unwrap(api.GET('/api/v1/discover/jobs/{id}', { params: { path: { id } } })),
  })

/** A job beside one of the user's resumes; without a resume, the one in use. */
export const compareQuery = (id: string, resumeId?: string) =>
  queryOptions({
    queryKey: ['discover', 'compare', id, resumeId ?? ''],
    queryFn: () =>
      unwrap(api.GET('/api/v1/discover/jobs/{id}/compare', { params: { path: { id }, query: { resumeId } } })),
    placeholderData: keepPreviousData, // the page stays while another resume is compared
  })

/** Opens a locked job: spends one of the plan's job views, once. */
export function useOpenJob() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => unwrap(api.POST('/api/v1/discover/jobs/{id}/open', { params: { path: { id } } })),
    onSuccess: (job) => {
      qc.setQueryData(['discover', 'job', job.id], job)
      void qc.invalidateQueries({ queryKey: ['discover', 'list'] })
      void qc.invalidateQueries({ queryKey: ['plan'] })
    },
    onError: (err) => toast.error(errorMessage(err)),
  })
}

/** Save or remove a job; it shows at once everywhere and goes back if the server refuses. */
export function useSaveJob() {
  const qc = useQueryClient()
  const mark = (id: string, saved: boolean) => {
    qc.setQueriesData<JobList>({ queryKey: ['discover', 'list'] }, (l) =>
      l ? { ...l, jobs: l.jobs.map((j) => (j.id === id ? { ...j, saved } : j)) } : l,
    )
    qc.setQueryData<JobDetail>(['discover', 'job', id], (j) => (j ? { ...j, saved } : j))
  }
  return useMutation({
    mutationFn: ({ id, saved }: { id: string; saved: boolean }) =>
      unwrap(
        saved
          ? api.POST('/api/v1/discover/jobs/{id}/save', { params: { path: { id } } })
          : api.POST('/api/v1/discover/jobs/{id}/unsave', { params: { path: { id } } }),
      ),
    onMutate: ({ id, saved }) => mark(id, saved),
    onError: (err, { id, saved }) => {
      mark(id, !saved)
      toast.error(errorMessage(err))
    },
    onSettled: () => void qc.invalidateQueries({ queryKey: ['discover', 'list'] }),
  })
}

/** Puts the job in the user's matches, waiting for review, so it can be tailored for and approved. */
export function usePickJob(id: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => unwrap(api.POST('/api/v1/discover/jobs/{id}/pick', { params: { path: { id } } })),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['discover'] })
      void qc.invalidateQueries({ queryKey: ['matches'] })
      void qc.invalidateQueries({ queryKey: ['dashboard'] })
      void qc.invalidateQueries({ queryKey: ['plan'] })
    },
    onError: (err) => toast.error(errorMessage(err)),
  })
}

export function useReviewJob(id: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => unwrap(api.POST('/api/v1/discover/jobs/{id}/review', { params: { path: { id } } })),
    onSuccess: (job) => qc.setQueryData(['discover', 'job', id], job),
    onError: (err) => toast.error(errorMessage(err)),
  })
}

export function useDraft(id: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: { kind: DraftKind }) =>
      unwrap(api.POST('/api/v1/discover/jobs/{id}/draft', { params: { path: { id } }, body })),
    onSuccess: (d) => {
      qc.setQueryData<JobDetail>(['discover', 'job', id], (j) =>
        j ? { ...j, draftsLeft: d.draftsLeft, draftTries: d.draftTries } : j,
      )
      void qc.invalidateQueries({ queryKey: ['plan'] })
    },
  })
}

function useKeepReferral(id: string) {
  const qc = useQueryClient()
  return (referral: Referral) =>
    qc.setQueryData<JobDetail>(['discover', 'job', id], (j) => (j ? { ...j, referral } : j))
}

/** Finds people to ask about the job and writes the texts: one credit, when enough people are found. */
export function useAskReferral(id: string) {
  const qc = useQueryClient()
  const keep = useKeepReferral(id)
  return useMutation({
    mutationFn: () => unwrap(api.POST('/api/v1/discover/jobs/{id}/referral', { params: { path: { id } } })),
    onSuccess: keep,
    onSettled: () => void qc.invalidateQueries({ queryKey: ['plan'] }),
  })
}

export function useRewriteReferral(id: string) {
  return useMutation({
    mutationFn: () => unwrap(api.POST('/api/v1/discover/jobs/{id}/referral/rewrite', { params: { path: { id } } })),
    onSuccess: useKeepReferral(id),
    onError: (err) => toast.error(errorMessage(err)),
  })
}

export function useEditReferral(id: string) {
  return useMutation({
    mutationFn: (body: { message: string; note: string }) =>
      unwrap(api.POST('/api/v1/discover/jobs/{id}/referral/texts', { params: { path: { id } }, body })),
    onSuccess: useKeepReferral(id),
    onError: (err) => toast.error(errorMessage(err)),
  })
}

export function useMarkPerson(id: string) {
  return useMutation({
    mutationFn: (body: { personId: string; status: ReferralPerson['status'] }) =>
      unwrap(api.POST('/api/v1/discover/jobs/{id}/referral/person', { params: { path: { id } }, body })),
    onSuccess: useKeepReferral(id),
    onError: (err) => toast.error(errorMessage(err)),
  })
}

export function useCheckJob() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: { url: string; title: string; text: string }) =>
      unwrap(api.POST('/api/v1/discover/check', { body })),
    onSettled: () => void qc.invalidateQueries({ queryKey: ['plan'] }),
  })
}

export const followedQuery = queryOptions({
  queryKey: ['discover', 'followed'],
  queryFn: async () => (await unwrap(api.GET('/api/v1/discover/followed'))).companyIds,
  staleTime: 5 * 60_000,
})

/** Follow a company or stop; it shows at once and goes back if the server refuses. */
export function useFollow(companyId: string) {
  const qc = useQueryClient()
  const mark = (follow: boolean) =>
    qc.setQueryData<string[]>(followedQuery.queryKey, (ids) =>
      ids ? [...ids.filter((i) => i !== companyId), ...(follow ? [companyId] : [])] : ids,
    )
  return useMutation({
    mutationFn: (follow: boolean) =>
      unwrap(
        follow
          ? api.POST('/api/v1/discover/companies/{id}/follow', { params: { path: { id: companyId } } })
          : api.POST('/api/v1/discover/companies/{id}/unfollow', { params: { path: { id: companyId } } }),
      ),
    onMutate: mark,
    onError: (err, follow) => {
      mark(!follow)
      toast.error(errorMessage(err))
    },
    onSettled: () => void qc.invalidateQueries({ queryKey: ['discover', 'list'] }),
  })
}
