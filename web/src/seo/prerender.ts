import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'

import { routeTree } from '@/routeTree.gen'
import { ThemeProvider } from '@/ui/theme'
import { TooltipProvider } from '@/ui/tooltip'

import { organization, PUBLIC_PAGES, SITE } from './pages'

export { organization, PUBLIC_PAGES, SITE }

/** A public page as plain HTML: its words, headings and links, without the drawings and the styling. */
export async function render(path: string): Promise<string> {
  const queryClient = new QueryClient()
  const router = createRouter({
    routeTree,
    context: { queryClient },
    history: createMemoryHistory({ initialEntries: [path === '/' ? '/login' : path] }),
  })
  await router.load()
  const html = renderToStaticMarkup(
    createElement(
      ThemeProvider,
      null,
      createElement(
        QueryClientProvider,
        { client: queryClient },
        createElement(TooltipProvider, null, createElement(RouterProvider, { router })),
      ),
    ),
  )
  return html
    .replace(/<svg[\s\S]*?<\/svg>/g, '')
    .replace(/<(script|style|template)[\s\S]*?<\/\1>/g, '')
    .replace(/<!--.*?-->/g, '')
    .replace(/<link[^>]*>/g, '')
    .replace(/ (class|style|id|role|tabindex|data-[\w-]+|aria-[\w-]+)="[^"]*"/g, '')
}
