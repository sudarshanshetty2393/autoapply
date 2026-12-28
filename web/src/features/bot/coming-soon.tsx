import { Bot } from 'lucide-react'

import { Pill } from '@/ui/pill'

/** In the sidebar while the bot is off; left out on short screens so every page stays in view. */
export function BotComingSoon() {
  return (
    <div className="hidden flex-col gap-1.5 rounded-xl border border-line bg-raised/50 px-3 py-2.5 [@media(min-height:860px)]:flex">
      <span className="flex items-center gap-2 text-[13px] font-medium">
        <Bot className="size-4 shrink-0 text-muted" aria-hidden />
        <span className="flex-1">Auto-apply bot</span>
        <Pill tone="amber">Soon</Pill>
      </span>
      <span className="text-xs text-muted">Will fill and send the jobs you approve.</span>
    </div>
  )
}
