import { useMutation } from '@tanstack/react-query'
import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { useState } from 'react'

import { api, errorMessage, unwrap } from '@/api/client'
import { queryClient } from '@/app/query-client'
import { Logo } from '@/app/shell/logo'
import { Button } from '@/ui/button'
import { Field } from '@/ui/field'
import { Input } from '@/ui/input'

export const Route = createFileRoute('/login')({
  validateSearch: (s: Record<string, unknown>) => ({ next: typeof s.next === 'string' ? s.next : undefined }),
  component: Login,
})

function Login() {
  const navigate = useNavigate()
  const { next } = Route.useSearch()
  const [email, setEmail] = useState('')
  const dev = useMutation({
    mutationFn: () => unwrap(api.POST('/api/v1/auth/dev-login', { body: { email } })),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ['me'] })
      void navigate({ to: next && next.startsWith('/') ? next : '/' })
    },
  })

  return (
    <div className="grid min-h-dvh place-items-center px-4">
      <div className="flex w-full max-w-sm flex-col gap-6">
        <Logo />
        <Button asChild variant="primary" size="lg">
          <a href="/api/v1/auth/login">Continue with Google</a>
        </Button>
        <form
          className="flex flex-col gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            dev.mutate()
          }}
        >
          <Field id="dev-email" label="Dev login (local only)" error={dev.error ? errorMessage(dev.error) : undefined}>
            <Input
              id="dev-email"
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="you@gmail.com"
            />
          </Field>
          <Button type="submit" loading={dev.isPending}>
            Sign in
          </Button>
        </form>
      </div>
    </div>
  )
}
