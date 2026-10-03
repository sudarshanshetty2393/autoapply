import { Hammer } from 'lucide-react'

import { EmptyState } from './empty-state'
import { Page, PageHeader } from './page'
import { Panel } from './panel'

/** Temporary page for screens built in a later step. Removed as each step lands. */
export function Coming({ title, step }: { title: string; step: string }) {
  return (
    <Page>
      <PageHeader title={title} />
      <Panel>
        <EmptyState icon={Hammer} title="Being built" description={`This screen arrives in step ${step}.`} />
      </Panel>
    </Page>
  )
}
