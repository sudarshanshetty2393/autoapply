// Shapes of the JobStride extension API (backend/internal/application/apply/extension*.go).

export type FieldKind =
  'text' | 'textarea' | 'select' | 'combobox' | 'multiselect' | 'radio' | 'checkbox' | 'file' | 'date'

export interface ScannedField {
  ref: string
  label: string
  section: string
  kind: FieldKind
  inputType: string
  required: boolean
  options: string[]
  value: string
}

export type FieldStatus = 'FILLED' | 'CHECK' | 'NEEDS_YOU' | 'YOURS' | 'KEPT' | 'SKIPPED'

export interface ResolvedField {
  ref: string
  status: FieldStatus
  text?: string
  choices?: string[]
  alternates?: string[]
  source?: string
  note?: string
}

export interface ResolveResponse {
  fields: ResolvedField[]
  resumeName: string
  resumeUrl: string
}

export interface ManualItem {
  id: string
  status: string
  job: { id: string; title: string; company: string; applyUrl: string }
  resume: { id: string; name: string }
  matchScore: number | null
}

export interface LookupResponse {
  item: ManualItem | null
  sameSite: ManualItem[]
  /** every open item, when none is on this site */
  open?: ManualItem[]
}

export interface TypedAnswer {
  question: string
  value: string
}

export interface ResumeFile {
  name: string
  type: string
  base64: string
}

/** Messages a content script sends to the background worker, and what each answers. */
export type Request =
  | { type: 'status' }
  | { type: 'lookup'; url: string }
  | { type: 'resolve'; itemId: string; step: string; fields: ScannedField[] }
  | { type: 'resume'; itemId: string }
  | { type: 'complete'; itemId: string; answers: TypedAnswer[] }
  | { type: 'openOptions' }
  | { type: 'getTabState' }
  | { type: 'setTabState'; state: TabState | null }

export interface Status {
  server: string
  hasKey: boolean
}

/** What a tab remembers across Workday's page changes and reloads. */
export interface TabState {
  item: ManualItem
  /** the job page the user picked this item on, when the page itself isn't the item's job page */
  pageKey?: string
  answers: TypedAnswer[]
  submitClickedAt?: number
  /** the site the Submit was clicked on; a confirmation only counts there (Workday may confirm on another page) */
  submitHost?: string
  completed?: boolean
}

export type ErrorCode = 'NO_KEY' | 'BAD_KEY' | 'OFFLINE' | 'CLOSED' | 'NOT_FOUND' | 'SERVER'

export type Reply<T> = { ok: true; data: T } | { ok: false; code: ErrorCode; message: string }
