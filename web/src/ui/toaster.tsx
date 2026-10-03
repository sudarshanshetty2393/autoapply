import { Toaster as Sonner } from 'sonner'

export { toast } from 'sonner'

export function Toaster() {
  return (
    <Sonner
      position="bottom-right"
      offset={20}
      toastOptions={{
        classNames: {
          toast: '!rounded-xl !border !border-line !bg-overlay !text-fg !shadow-panel !font-sans',
          description: '!text-muted',
          actionButton: '!bg-accent !text-accent-ink',
        },
      }}
    />
  )
}
