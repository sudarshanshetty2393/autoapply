import { Button } from './button'

/** "Page 2 of 5 · 112 in total" with Previous / Next. */
export function Pager({
  page,
  pages,
  total,
  onPage,
}: {
  page: number
  pages: number
  total: number
  onPage: (p: number) => void
}) {
  if (pages <= 1) return <p className="text-right text-[13px] text-faint">{total} in total</p>
  return (
    <div className="flex items-center justify-between gap-3 text-[13px] text-muted">
      <span>
        Page {page} of {pages} · {total} in total
      </span>
      <div className="flex gap-2">
        <Button size="sm" variant="secondary" disabled={page <= 1} onClick={() => onPage(page - 1)}>
          Previous
        </Button>
        <Button size="sm" variant="secondary" disabled={page >= pages} onClick={() => onPage(page + 1)}>
          Next
        </Button>
      </div>
    </div>
  )
}
