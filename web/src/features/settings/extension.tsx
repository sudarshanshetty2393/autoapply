import { useQuery } from '@tanstack/react-query'
import { Check, Copy, KeyRound, Plus, Puzzle } from 'lucide-react'
import { useState } from 'react'

import { errorMessage } from '@/api/client'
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

  return (
    <Panel>
      <PanelHeader
        title="Browser extension"
        description="The extension fills forms the bot can't (Workday and other job boards) from your own browser. Each browser gets its own key."
        action={
          <Button variant="secondary" size="sm" onClick={() => setCreating(true)}>
            <Plus /> New key
          </Button>
        }
      />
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
