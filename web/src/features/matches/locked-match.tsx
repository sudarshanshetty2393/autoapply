import { LeftToOpen, OpenButton } from '@/features/plan/locked'
import { lockedTitle } from '@/features/plan/text'

import { type MatchDetail, useOpenMatch } from './queries'

/** A match the plan hasn't opened: what opening it gives and costs. */
export function LockedMatch({ m }: { m: MatchDetail }) {
  const open = useOpenMatch()
  return (
    <div className="flex flex-col items-start gap-5">
      <p className="text-sm text-muted">
        This job passes all your filters. Open it to see the company, why it fits, what's missing and the full posting.
        The AI reads it against your resume next, and it stays open.
      </p>
      <OpenButton
        feature="MATCH_VIEWS"
        size="md"
        what={lockedTitle(m.kind)}
        loading={open.isPending}
        onOpen={() => open.mutate(m.id)}
      />
      <LeftToOpen feature="MATCH_VIEWS" noun="matches" />
    </div>
  )
}
