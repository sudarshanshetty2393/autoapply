import {
  autocompletion,
  closeBrackets,
  closeBracketsKeymap,
  completionKeymap,
  snippet as snippetText,
} from '@codemirror/autocomplete'
import { defaultKeymap, history, historyKeymap, redo, undo } from '@codemirror/commands'
import { bracketMatching } from '@codemirror/language'
import { lintGutter, setDiagnostics } from '@codemirror/lint'
import { EditorState } from '@codemirror/state'
import { drawSelection, EditorView, highlightActiveLine, keymap, lineNumbers, placeholder } from '@codemirror/view'
import { Bold, Redo2, Undo2 } from 'lucide-react'
import { useEffect, useRef } from 'react'

import { Button } from '@/ui/button'
import { Tooltip } from '@/ui/tooltip'

import { completeCommand, latex, SNIPPETS } from './latex'
import type { Problem } from './queries'

const INSERT = [
  { key: 'section', label: 'Heading' },
  { key: 'role', label: 'Job' },
  { key: 'project', label: 'Project' },
  { key: 'school', label: 'Degree' },
  { key: 'skills', label: 'Skills' },
  { key: 'itemize', label: 'Bullets' },
] as const

/** Wraps the selection in \textbf{…}, or opens an empty one. */
function bold(view: EditorView) {
  const { from, to } = view.state.selection.main
  const open = '\\textbf{'
  view.dispatch({
    changes: [
      { from, insert: open },
      { from: to, insert: '}' },
    ],
    selection: { anchor: from + open.length, head: to + open.length },
  })
  view.focus()
  return true
}

/** Puts a block on its own line after the current one, with its first part selected to type over. */
function insert(view: EditorView, text: string) {
  const line = view.state.doc.lineAt(view.state.selection.main.head)
  const blank = !line.text.trim()
  snippetText(blank ? text : `\n${text}`)(view, null, blank ? line.from : line.to, line.to)
  view.focus()
}

/** The LaTeX-style source: highlighting, completion after \, problems marked on their lines, undo. */
export function CodeEditor({
  value,
  onChange,
  problems,
}: {
  value: string
  onChange: (v: string) => void
  problems: Problem[]
}) {
  const host = useRef<HTMLDivElement>(null)
  const view = useRef<EditorView | null>(null)
  const change = useRef(onChange)
  const start = useRef(value)
  useEffect(() => {
    change.current = onChange
  })

  useEffect(() => {
    const v = new EditorView({
      parent: host.current!,
      state: EditorState.create({
        doc: start.current,
        extensions: [
          lineNumbers(),
          lintGutter(),
          history(),
          drawSelection(),
          highlightActiveLine(),
          bracketMatching(),
          closeBrackets(),
          autocompletion({ override: [completeCommand], icons: false }),
          EditorView.lineWrapping,
          EditorView.contentAttributes.of({ 'aria-label': 'Resume source', tabindex: '0', spellcheck: 'true' }),
          placeholder('Type \\ to see what you can add'),
          keymap.of([
            { key: 'Mod-b', run: bold },
            ...closeBracketsKeymap,
            ...completionKeymap,
            ...historyKeymap,
            ...defaultKeymap,
          ]),
          latex,
          EditorView.updateListener.of((u) => u.docChanged && change.current(u.state.doc.toString())),
        ],
      }),
    })
    view.current = v
    return () => v.destroy()
  }, [])

  // replaced from outside (an AI rewording): one step, so undo brings the old text back
  useEffect(() => {
    const v = view.current
    if (v && v.state.doc.toString() !== value) {
      v.dispatch({ changes: { from: 0, to: v.state.doc.length, insert: value } })
    }
  }, [value])

  useEffect(() => {
    const v = view.current
    if (!v) return
    const marks = problems.map((p) => {
      const line = v.state.doc.line(Math.min(Math.max(p.line, 1), v.state.doc.lines))
      const indent = line.text.length - line.text.trimStart().length
      return {
        from: line.from + indent,
        to: line.to,
        severity: p.level === 'ERROR' ? ('error' as const) : ('warning' as const),
        message: p.message,
      }
    })
    v.dispatch(setDiagnostics(v.state, marks))
  }, [problems])

  const goTo = (n: number) => {
    const v = view.current
    if (!v) return
    const line = v.state.doc.line(Math.min(Math.max(n, 1), v.state.doc.lines))
    v.dispatch({ selection: { anchor: line.from, head: line.to }, effects: EditorView.scrollIntoView(line.from) })
    v.focus()
  }

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div
        role="toolbar"
        aria-label="Insert"
        className="flex items-center gap-0.5 overflow-x-auto border-b border-line p-1.5"
      >
        {INSERT.map(({ key, label }) => (
          <Button
            key={key}
            variant="ghost"
            size="sm"
            className="px-2.5"
            onClick={() => view.current && insert(view.current, SNIPPETS[key].text)}
          >
            {label}
          </Button>
        ))}
        <Tooltip content="Bold (⌘B)">
          <Button variant="ghost" size="icon-sm" aria-label="Bold" onClick={() => view.current && bold(view.current)}>
            <Bold />
          </Button>
        </Tooltip>
        <span className="flex-1" />
        <Tooltip content="Undo">
          <Button variant="ghost" size="icon-sm" aria-label="Undo" onClick={() => view.current && undo(view.current)}>
            <Undo2 />
          </Button>
        </Tooltip>
        <Tooltip content="Redo">
          <Button variant="ghost" size="icon-sm" aria-label="Redo" onClick={() => view.current && redo(view.current)}>
            <Redo2 />
          </Button>
        </Tooltip>
      </div>
      <div ref={host} className="min-h-0 flex-1 overflow-hidden" />
      {problems.length ? (
        <ul aria-label="Problems" className="max-h-32 shrink-0 overflow-y-auto border-t border-line p-1.5 text-[13px]">
          {problems.map((p, i) => (
            <li key={i}>
              <button
                type="button"
                onClick={() => goTo(p.line)}
                className="flex w-full gap-2.5 rounded-lg px-2 py-1 text-left hover:bg-raised"
              >
                <span
                  className={`shrink-0 font-mono text-xs leading-5 ${p.level === 'ERROR' ? 'text-bad' : 'text-amber'}`}
                >
                  Line {p.line}
                </span>
                <span className="min-w-0 text-muted">{p.message}</span>
              </button>
            </li>
          ))}
        </ul>
      ) : null}
    </div>
  )
}
