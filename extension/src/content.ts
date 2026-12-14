// Content script. On Workday sites it runs by itself and shows the panel on application pages (Workday moves
// between pages without reloading, so it watches the address). On any other site it is added to the page when
// the user clicks the JobStride icon, and shows the panel at once.

import { Controller, submitPending } from './controller'
import { ask } from './messages'
import { isWorkdayHost } from './site'
import { isApplicationPage } from './workday/steps'

declare global {
  interface Window {
    __jobstride?: { controller: Controller | null; manual?: boolean }
  }
}

function start(): Controller {
  const controller = new Controller({ ask, doc: document, url: () => location.href, now: () => Date.now() })
  void controller.start()
  return controller
}

if (!window.__jobstride) {
  const state: { controller: Controller | null; manual?: boolean } = { controller: null }
  window.__jobstride = state

  if (isWorkdayHost(location.hostname)) {
    let checkedUrl = ''
    const check = async (): Promise<void> => {
      const url = location.href
      const onApplication = isApplicationPage(url)

      if (state.controller) {
        if (state.manual) return // opened with the icon: stays until the page changes
        // after Submit, Workday may confirm on another page (".../userHome"): keep watching until it does
        if (!onApplication && !state.controller.waitingForConfirmation()) {
          state.controller.stop()
          state.controller = null
        }
        return
      }

      if (onApplication) {
        state.controller = start()
        return
      }

      if (url !== checkedUrl) {
        checkedUrl = url
        const tab = await ask({ type: 'getTabState' })
        if (!state.controller && tab.ok && submitPending(tab.data, Date.now(), url)) state.controller = start()
      }
    }
    void check()
    setInterval(() => void check(), 1000)
  } else {
    state.controller = start()
  }
} else if (!window.__jobstride.controller) {
  // the icon was clicked on a Workday page that isn't an application: show the panel anyway
  window.__jobstride.manual = true
  window.__jobstride.controller = start()
}
