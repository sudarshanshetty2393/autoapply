import { useMutation, useQuery } from '@tanstack/react-query'
import { Download, Trash2 } from 'lucide-react'
import { useState } from 'react'

import { api, errorMessage, unwrap } from '@/api/client'
import { meQuery } from '@/features/auth/queries'
import { planQuery } from '@/features/plan/queries'
import { PLAN_LABEL } from '@/features/plan/text'
import { formatDate } from '@/lib/format'
import { Button } from '@/ui/button'
import { Dialog, DialogContent } from '@/ui/dialog'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'
import { Panel, PanelHeader } from '@/ui/panel'
import { toast } from '@/ui/toaster'

function useDownload() {
  return useMutation({
    mutationFn: async () => {
      const zip = (await unwrap(api.GET('/api/v1/account/export', { parseAs: 'blob' }))) as unknown as Blob
      const url = URL.createObjectURL(zip)
      const a = document.createElement('a')
      a.href = url
      a.download = 'jobstride-my-data.zip'
      a.click()
      setTimeout(() => URL.revokeObjectURL(url), 60_000)
    },
    onError: (e) => toast.error(errorMessage(e)),
  })
}

export function AccountSettings() {
  const download = useDownload()
  const [open, setOpen] = useState(false)
  return (
    <>
      <Panel className="pb-5">
        <PanelHeader
          title="Download your data"
          description="A zip with your profile, resumes, answers, matches, applications and payments."
          action={
            <Button size="sm" loading={download.isPending} onClick={() => download.mutate()}>
              {download.isPending ? null : <Download />} Download
            </Button>
          }
        />
      </Panel>
      <Panel className="pb-5">
        <PanelHeader
          title="Delete your account"
          description="Removes your account and everything in it straight away. It can’t be undone."
          action={
            <Button size="sm" variant="danger" onClick={() => setOpen(true)}>
              <Trash2 /> Delete account
            </Button>
          }
        />
      </Panel>
      <Dialog open={open} onOpenChange={setOpen}>
        {open ? <DeleteDialog onCancel={() => setOpen(false)} /> : null}
      </Dialog>
    </>
  )
}

function DeleteDialog({ onCancel }: { onCancel: () => void }) {
  const email = useQuery(meQuery).data?.email ?? ''
  const plan = useQuery(planQuery).data
  const [typed, setTyped] = useState('')
  const same = email !== '' && typed.trim().toLowerCase() === email.toLowerCase()
  const remove = useMutation({
    mutationFn: () => unwrap(api.POST('/api/v1/account/delete', { body: { email: typed.trim() } })),
    onSuccess: () => window.location.assign('/login'),
  })
  return (
    <DialogContent
      title="Delete your account?"
      description="Your profile, resumes, answers, matches and history are deleted now, for good."
    >
      <form
        className="flex flex-col gap-5"
        onSubmit={(e) => {
          e.preventDefault()
          if (same) remove.mutate()
        }}
      >
        <ul className="flex list-disc flex-col gap-1.5 pl-5 text-[13px] text-muted">
          {plan?.endsAt && plan.plan !== 'FREE' ? (
            <li className="text-amber">
              You have {PLAN_LABEL[plan.plan]} until {formatDate(plan.endsAt)}. It ends now and isn’t refunded.
            </li>
          ) : null}
          <li>We keep payment records without your name or email, for our accounts.</li>
          <li>To come back you need a new invite.</li>
        </ul>
        <Field
          id="delete-email"
          label={`Type ${email} to confirm`}
          error={remove.isError ? errorMessage(remove.error) : undefined}
        >
          <Input
            id="delete-email"
            type="email"
            autoComplete="off"
            value={typed}
            onChange={(e) => setTyped(e.target.value)}
          />
        </Field>
        <div className="flex flex-wrap justify-end gap-2">
          <Button variant="ghost" onClick={onCancel}>
            Keep my account
          </Button>
          <Button type="submit" variant="danger" disabled={!same} loading={remove.isPending || remove.isSuccess}>
            Delete everything
          </Button>
        </div>
      </form>
    </DialogContent>
  )
}
