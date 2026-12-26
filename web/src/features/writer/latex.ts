import { type CompletionContext, snippetCompletion } from '@codemirror/autocomplete'
import { HighlightStyle, StreamLanguage, syntaxHighlighting } from '@codemirror/language'
import { stex } from '@codemirror/legacy-modes/mode/stex'
import { EditorView } from '@codemirror/view'
import { tags as t } from '@lezer/highlight'

/** What the toolbar inserts and the editor completes; ${1:…} are the parts to fill in, in order. */
export const SNIPPETS = {
  section: { label: '\\section', detail: 'a heading', text: '\\section{${1:Section}}\n${2}' },
  ownsection: {
    label: '\\ownsection',
    detail: 'a section of your own, like Volunteer experience',
    text: '\\ownsection{${1:Section}}\n${2}',
  },
  role: {
    label: '\\role',
    detail: 'a job: title, company, city, from, to',
    text: '\\role{${1:Job title}}{${2:Company}}{${3:City}}{${4:Jun 2023}}{${5:Present}}\n\\begin{itemize}\n  \\item ${6:What you did and what came of it}\n\\end{itemize}\n',
  },
  project: {
    label: '\\project',
    detail: 'a project: name, built with, when',
    text: '\\project{${1:Project}}{${2:Go, React}}{${3:2024}}\n\\begin{itemize}\n  \\item ${4:What it does and who uses it}\n\\end{itemize}\n',
  },
  school: {
    label: '\\school',
    detail: 'a degree: degree, college, from, to, grade',
    text: '\\school{${1:Degree}}{${2:College}}{${3:2020}}{${4:2024}}{${5:CGPA 8.2}}\n',
  },
  skills: { label: '\\skills', detail: 'skills: label, list', text: '\\skills{${1:Languages}}{${2:Go, SQL}}\n' },
  item: { label: '\\item', detail: 'a bullet', text: '\\item ${}' },
  itemize: { label: '\\begin{itemize}', detail: 'bullets', text: '\\begin{itemize}\n  \\item ${}\n\\end{itemize}\n' },
  bold: { label: '\\textbf', detail: 'bold', text: '\\textbf{${}}' },
  name: { label: '\\name', detail: 'your name', text: '\\name{${}}' },
  email: { label: '\\email', detail: 'your email', text: '\\email{${}}' },
  phone: { label: '\\phone', detail: 'your phone', text: '\\phone{${}}' },
  location: { label: '\\location', detail: 'your city', text: '\\location{${}}' },
  link: { label: '\\link', detail: 'GitHub, LinkedIn, a site', text: '\\link{${}}' },
} as const

const options = Object.values(SNIPPETS).map((s) => snippetCompletion(s.text, { label: s.label, detail: s.detail }))

export function completeCommand(ctx: CompletionContext) {
  const word = ctx.matchBefore(/\\\w*/)
  return word ? { from: word.from, options, validFor: /^\\\w*$/ } : null
}

// token colours only, so both themes stay in step
const colours = HighlightStyle.define([
  { tag: [t.tagName, t.keyword], color: 'var(--mono-1)' },
  { tag: [t.comment, t.meta], color: 'var(--faint)', fontStyle: 'italic' },
  { tag: [t.atom, t.string], color: 'var(--mono-5)' },
  { tag: [t.bracket], color: 'var(--muted)' },
  { tag: [t.invalid], color: 'var(--bad)' },
])

const look = EditorView.theme({
  '&': { height: '100%', fontSize: '13px', color: 'var(--fg)', backgroundColor: 'transparent' },
  '&.cm-focused': { outline: 'none' },
  '.cm-scroller': { fontFamily: "'Geist Mono Variable', ui-monospace, Menlo, monospace", lineHeight: '1.65' },
  '.cm-content': { caretColor: 'var(--fg)', padding: '12px 0' },
  '.cm-cursor': { borderLeftColor: 'var(--fg)' },
  '.cm-gutters': { backgroundColor: 'transparent', color: 'var(--faint)', border: 'none', paddingLeft: '4px' },
  '.cm-activeLine': { backgroundColor: 'color-mix(in srgb, var(--raised) 55%, transparent)' },
  '.cm-activeLineGutter': { backgroundColor: 'transparent', color: 'var(--fg)' },
  '&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground, .cm-selectionBackground': {
    backgroundColor: 'color-mix(in srgb, var(--mono-1) 28%, transparent)',
  },
  '.cm-matchingBracket, &.cm-focused .cm-matchingBracket': {
    backgroundColor: 'color-mix(in srgb, var(--mono-5) 25%, transparent)',
  },
  '.cm-tooltip': {
    backgroundColor: 'var(--overlay)',
    border: '1px solid var(--line)',
    borderRadius: '10px',
    overflow: 'hidden',
  },
  '.cm-tooltip-autocomplete > ul > li': { padding: '4px 10px' },
  '.cm-tooltip-autocomplete > ul > li[aria-selected]': { backgroundColor: 'var(--raised)', color: 'var(--fg)' },
  '.cm-completionDetail': { color: 'var(--muted)', fontStyle: 'normal' },
  '.cm-snippetField': { backgroundColor: 'color-mix(in srgb, var(--mono-1) 14%, transparent)' },
  '.cm-placeholder': { color: 'var(--faint)' },
})

export const latex = [StreamLanguage.define(stex), syntaxHighlighting(colours), look]
