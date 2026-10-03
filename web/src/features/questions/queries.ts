import { queryOptions, useMutation, useQueryClient } from '@tanstack/react-query'

import { api, type Schemas, unwrap } from '@/api/client'

export type Question = Schemas['apply.QuestionResponse']

export const questionsQuery = (status: 'OPEN' | 'ANSWERED') =>
  queryOptions({
    queryKey: ['questions', status],
    queryFn: () => unwrap(api.GET('/api/v1/questions', { params: { query: { status } } })),
  })

/** Saving an answer takes the question off the open list at once; it comes back if the server refuses. */
export function useAnswerQuestion() {
  const qc = useQueryClient()
  const key = questionsQuery('OPEN').queryKey
  return useMutation({
    mutationFn: ({ id, value }: { id: string; value: string }) =>
      unwrap(api.POST('/api/v1/questions/{id}/answer', { params: { path: { id } }, body: { value } })),
    onMutate: async ({ id }) => {
      await qc.cancelQueries({ queryKey: key })
      const before = qc.getQueryData(key)
      if (before)
        qc.setQueryData(
          key,
          before.filter((q) => q.id !== id),
        )
      return { before }
    },
    onError: (_err, _v, ctx) => {
      if (ctx?.before) qc.setQueryData(key, ctx.before)
    },
    onSettled: () => {
      void qc.invalidateQueries({ queryKey: ['questions'] })
      void qc.invalidateQueries({ queryKey: ['queue'] })
      void qc.invalidateQueries({ queryKey: ['dashboard'] })
      void qc.invalidateQueries({ queryKey: ['matches'] })
      void qc.invalidateQueries({ queryKey: ['answers'] })
    },
  })
}
