import { useQuery } from '@tanstack/react-query'
import { Check, Copy, Download, KeyRound, Plus, Puzzle } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
import { LockedNote } from '@/features/plan/locked'
import { isLocked, useFeature } from '@/features/plan/queries'
import { formatDate, formatWhen } from '@/lib/format'
import { Button } from '@/ui/button'
import { Dialog, DialogContent } from '@/ui/dialog'
import { EmptyState, ErrorState } from '@/ui/empty-state'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'
import { Panel, PanelHeader } from '@/ui/panel'
import { Skeleton } from '@/ui/skeleton'
import { toast } from '@/ui/toaster'

import { extensionTokensQuery, useCreateExtensionToken, useRevokeExtensionToken } from './queries'

export function ExtensionSettings() {
  const tokens = useQuery(extensionTokensQuery)
  const revoke = useRevokeExtensionToken()
  const [creating, setCreating] = useState(false)
  const locked = isLocked(useFeature('EXTENSION'))

  return (
    <Panel>
      <PanelHeader
        title="Browser extension"
        description="The extension fills applications from your own browser, on Workday and every other job site: you check each step and submit. Each browser gets its own key."
        action={
          <Button variant="secondary" size="sm" disabled={locked} onClick={() => setCreating(true)}>
            <Plus /> New key
          </Button>
        }
      />
      {locked ? (
        <LockedNote feature="EXTENSION" className="mx-5 mt-4">
          The extension fills in application forms for you.
        </LockedNote>
      ) : (
        <Install />
      )}
      <div className="p-5">
        {tokens.isPending ? (
          <Skeleton className="h-24" />
        ) : tokens.isError ? (
          <ErrorState message={errorMessage(tokens.error)} onRetry={() => void tokens.refetch()} />
        ) : tokens.data.length === 0 ? (
          <EmptyState
            icon={Puzzle}
            title="No keys yet"
            description="Create a key, then paste it into the extension's settings."
            className="py-8"
          />
        ) : (
          <ul className="flex flex-col divide-y divide-line rounded-xl border border-line">
            {tokens.data.map((t) => (
              <li key={t.id} className="flex flex-wrap items-center gap-3 px-4 py-3">
                <KeyRound className="size-4 text-muted" aria-hidden />
                <div className="flex min-w-0 flex-1 flex-col">
                  <span className="truncate text-sm font-medium">{t.name}</span>
                  <span className="text-xs text-faint">
                    {t.lastUsedAt ? `Used ${formatWhen(t.lastUsedAt)}` : 'Never used'} · expires{' '}
                    {formatDate(t.expiresAt)}
                  </span>
                </div>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() =>
                    revoke.mutate(t.id, {
                      onSuccess: () =>
                        toast.success(`${t.name} revoked`, { description: 'That browser is signed out.' }),
                      onError: (e) => toast.error(errorMessage(e)),
                    })
                  }
                >
                  Revoke
                </Button>
              </li>
            ))}
          </ul>
        )}
      </div>
      <CreateDialog open={creating} onOpenChange={setCreating} />
    </Panel>
  )
}

const EXTENSION_DOWNLOAD = '/downloads/jobstride-extension.zip'

/** Install: the extension isn't in the Chrome Web Store, so it is loaded once from the downloaded folder. */
function Install() {
  return (
    <section aria-labelledby="ext-install" className="flex flex-col gap-4 border-b border-line p-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h3 id="ext-install" className="text-sm font-medium">
          Install it in Chrome or Edge
        </h3>
        <Button asChild variant="primary" size="sm">
          <a href={EXTENSION_DOWNLOAD} download>
            <Download /> Download the extension
          </a>
        </Button>
      </div>
      <ol className="flex list-decimal flex-col gap-2 pl-5 text-sm text-muted marker:text-faint">
        <li>Unzip the download into a folder you will keep.</li>
        <li>
          Open{' '}
          <code className="rounded bg-raised px-1.5 py-0.5 font-mono text-[13px] text-fg">chrome://extensions</code>{' '}
          (Edge:{' '}
          <code className="rounded bg-raised px-1.5 py-0.5 font-mono text-[13px] text-fg">edge://extensions</code>),
          turn on Developer mode, click Load unpacked and choose the folder.
        </li>
        <li>Create a key below and paste it into the extension&apos;s settings page, which opens by itself.</li>
        <li>
          In Manual apply, open a job. On Workday the JobStride panel appears by itself; on other sites click the
          JobStride icon in the toolbar. Then click Fill this step.
        </li>
      </ol>
      <p className="text-[13px] text-faint">
        It never submits, never ticks terms boxes and never sees your passwords. It reads a page only when it is a
        Workday application or you click its icon.
      </p>
    </section>
  )
}

function CreateDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (o: boolean) => void }) {
  const create = useCreateExtensionToken()
  const [name, setName] = useState('')
  const [copied, setCopied] = useState(false)
  const token = create.data?.token

  const close = (o: boolean) => {
    if (!o) {
      setName('')
      setCopied(false)
      create.reset()
    }
    onOpenChange(o)
  }

  return (
    <Dialog open={open} onOpenChange={close}>
      <DialogContent
        title={token ? 'Copy your key now' : 'New extension key'}
        description={
          token
            ? 'It is shown only once. Paste it into the extension’s settings.'
            : 'Name it after the browser you will use it in.'
        }
      >
        {token ? (
          <div className="flex flex-col gap-4">
            <div className="flex items-center gap-2 rounded-xl border border-line bg-raised/50 p-2 pl-3">
              <code className="min-w-0 flex-1 truncate font-mono text-[13px]">{token}</code>
              <Button
                size="sm"
                variant={copied ? 'secondary' : 'primary'}
                onClick={() =>
                  void navigator.clipboard.writeText(token).then(
                    () => setCopied(true),
                    () => toast.error('Copy failed. Select the key and copy it by hand.'),
                  )
                }
              >
                {copied ? <Check /> : <Copy />} {copied ? 'Copied' : 'Copy'}
              </Button>
            </div>
            <div className="flex justify-end">
              <Button variant="secondary" onClick={() => close(false)}>
                Done
              </Button>
            </div>
          </div>
        ) : (
          <form
            className="flex flex-col gap-5"
            onSubmit={(e) => {
              e.preventDefault()
              create.mutate(name.trim(), { onError: (err) => toast.error(errorMessage(err)) })
            }}
          >
            <Field id="tok-name" label="Name">
              <Input
                id="tok-name"
                value={name}
                maxLength={60}
                onChange={(e) => setName(e.target.value)}
                placeholder="Chrome on my laptop"
              />
            </Field>
            <div className="flex justify-end gap-2">
              <Button variant="ghost" onClick={() => close(false)}>
                Cancel
              </Button>
              <Button type="submit" variant="primary" disabled={!name.trim()} loading={create.isPending}>
                Create key
              </Button>
            </div>
          </form>
        )}
      </DialogContent>
    </Dialog>
  )
}
