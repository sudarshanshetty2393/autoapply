import { useNavigate } from '@tanstack/react-router'

import { type JobDetail, usePickJob } from './queries'

/** Tailoring for a job starts on its match, so a job that isn't one yet is put into the matches first. */
export function useTailor(j: JobDetail) {
  const navigate = useNavigate()
  const pick = usePickJob(j.id)
  const inReview = j.matchStatus === 'REVIEW'
  const canPick = !j.matchId || ['REJECTED', 'CANCELLED', 'EXPIRED'].includes(j.matchStatus)
  const tailor = async () => {
    const id = inReview ? j.matchId : (await pick.mutateAsync().catch(() => null))?.matchId
    if (id) void navigate({ to: '/matches/$id/tailor', params: { id }, search: { start: true } })
  }
  return { pick, canPick, canTailor: j.open && !!j.resumeName && (canPick || inReview), tailor: () => void tailor() }
}
