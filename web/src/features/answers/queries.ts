import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'

import { api, type Schemas, unwrap } from '@/api/client'

export type Answer = Schemas['answer.AnswerResponse']
export type SaveAnswer = Schemas['answer.SaveAnswerRequest']
export type SkillYear = Schemas['skillyear.SkillYearItem']

export const answersQuery = queryOptions({
  queryKey: ['answers'],
  queryFn: () => unwrap(api.GET('/api/v1/answers')),
})

export const skillYearsQuery = queryOptions({
  queryKey: ['skill-years'],
  queryFn: () => unwrap(api.GET('/api/v1/skill-years')),
})

export function useSaveAnswer() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (body: SaveAnswer) => unwrap(api.POST('/api/v1/answers', { body })),
    onSuccess: (saved) =>
      qc.setQueryData(answersQuery.queryKey, (prev) =>
        prev?.some((a) => a.key === saved.key)
          ? prev.map((a) => (a.key === saved.key ? saved : a))
          : [...(prev ?? []), saved],
      ),
    onSettled: () => void qc.invalidateQueries({ queryKey: ['questions'] }),
  })
}

export function useDeleteAnswer() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (key: string) => unwrap(api.DELETE('/api/v1/answers/{key}', { params: { path: { key } } })),
    onMutate: async (key) => {
      await qc.cancelQueries({ queryKey: answersQuery.queryKey })
      const prev = qc.getQueryData(answersQuery.queryKey)
      qc.setQueryData(
        answersQuery.queryKey,
        prev?.filter((a) => a.key !== key),
      )
      return { prev }
    },
    onError: (_e, _k, ctx) => qc.setQueryData(answersQuery.queryKey, ctx?.prev),
  })
}

export function useSaveSkillYears() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (items: SkillYear[]) => unwrap(api.POST('/api/v1/skill-years', { body: { items } })),
    onSuccess: (data) => qc.setQueryData(skillYearsQuery.queryKey, data),
  })
}

/** "Notice period in days?" → "notice_period_in_days" (the key a new answer is saved under). */
export function answerKey(question: string) {
  const k = question
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '_')
    .replace(/^_+|_+$/g, '')
    .slice(0, 50)
    .replace(/_+$/, '')
  return k.length >= 2 ? k : `q_${Date.now().toString(36)}`
}
