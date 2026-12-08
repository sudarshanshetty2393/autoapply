// Content script on Workday sites. Workday moves between pages without reloading, so it watches the address and
// runs the VighnaX panel only while the page is an application (".../apply/...").

import { Controller, submitPending } from './controller'
import { ask } from './messages'
import { isApplicationPage } from './workday/steps'

let controller: Controller | null = null
let checkedUrl = ''

function start(): void {
  controller = new Controller({ ask, doc: document, url: () => location.href, now: () => Date.now() })
  void controller.start()
}

async function check(): Promise<void> {
  const url = location.href
  const onApplication = isApplicationPage(url)

  if (controller) {
    // after Submit, Workday may confirm on another page (".../userHome"): keep watching until it does
    if (!onApplication && !controller.waitingForConfirmation()) {
      controller.stop()
      controller = null
    }
    return
  }

  if (onApplication) return start()

  if (url !== checkedUrl) {
    checkedUrl = url
    const state = await ask({ type: 'getTabState' })
    if (!controller && state.ok && submitPending(state.data, Date.now())) start()
  }
}

void check()
setInterval(() => void check(), 1000)
