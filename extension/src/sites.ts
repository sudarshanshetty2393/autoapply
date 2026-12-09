// Picks how a page is read: Workday's own flow, or the general filler for every other site.

import { genericSite } from './generic/site'
import { isWorkdayHost, type Site } from './site'
import { workdaySite } from './workday/site'

export function siteFor(url: string): Site {
  let host = ''
  try {
    host = new URL(url).hostname
  } catch {
    // not a web page
  }
  return isWorkdayHost(host) ? workdaySite : genericSite
}
