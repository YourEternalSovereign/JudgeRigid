import { useEffect, useMemo, useRef, useState } from 'react'
import type { KeyboardEvent } from 'react'
import { cpp } from '@codemirror/lang-cpp'
import { HighlightStyle, syntaxHighlighting } from '@codemirror/language'
import { EditorView } from '@codemirror/view'
import { tags } from '@lezer/highlight'
import CodeMirror from '@uiw/react-codemirror'
import type { ReactCodeMirrorRef } from '@uiw/react-codemirror'
import { Icon } from './Icon'

const light = HighlightStyle.define([
  { tag: tags.keyword, color: '#cf222e' },
  { tag: [tags.typeName, tags.className], color: '#953800' },
  { tag: [tags.number, tags.bool, tags.null], color: '#0550ae' },
  { tag: [tags.string, tags.special(tags.string)], color: '#0a7f3f' },
  { tag: [tags.comment, tags.lineComment, tags.blockComment], color: '#6e7781' },
  { tag: [tags.operator, tags.punctuation], color: '#57606a' },
  { tag: [tags.function(tags.variableName), tags.function(tags.propertyName)], color: '#8250df' },
  { tag: tags.variableName, color: '#24292f' },
])

const cppLanguage = cpp()
const editorLabel = EditorView.contentAttributes.of({ 'aria-label': 'Код решения C++' })
const surfaceStyles = {
  '&': { backgroundColor: 'var(--editor-bg)', color: 'var(--code)' },
  '.cm-scroller': {
    fontFamily: 'var(--font-code)', lineHeight: '1.55',
    overscrollBehavior: 'contain', scrollbarWidth: 'thin', scrollbarColor: 'var(--border) transparent',
  },
  '.cm-content': { padding: '11px 0 16px', caretColor: 'var(--code)' },
  '.cm-line': { padding: '0 12px' },
  '.cm-gutters': {
    backgroundColor: 'var(--editor-gutter)', color: 'var(--editor-gutter-text)',
    borderRight: '1px solid var(--editor-border)',
  },
  '.cm-lineNumbers .cm-gutterElement': { minWidth: '38px', padding: '0 9px 0 5px' },
  '.cm-activeLineGutter': { backgroundColor: 'var(--editor-gutter-active)' },
  '.cm-activeLine': { backgroundColor: 'var(--editor-line-active)' },
  '.cm-cursor': { borderLeftColor: 'var(--accent)' },
  '&.cm-focused': { outline: 'none' },
}
const lightSurface = EditorView.theme(surfaceStyles)
const editorSetup = {
  foldGutter: false,
  highlightActiveLineGutter: true,
  highlightActiveLine: true,
  autocompletion: true,
  bracketMatching: true,
  syntaxHighlighting: false,
}

const starter = `#include <iostream>
using namespace std;

int main() {
    ios::sync_with_stdio(false);
    cin.tie(nullptr);

    int n;
    cin >> n;

    // Напишите решение здесь.

    return 0;
}`

function writeDraft(key: string, value: string) {
  try { localStorage.setItem(key, value) } catch { /* The current tab keeps the draft in memory. */ }
}

export default function CodeEditor({ slug, userID, submit, pending, blockedReason }: {
  slug: string
  userID: number
  submit: (source: string) => void; pending: boolean; blockedReason?: string
}) {
  const storageKey = `judgerigid:draft:user:${userID}:${slug}`
  const [source, setSource] = useState(() => {
    try { return localStorage.getItem(storageKey) ?? starter } catch { return starter }
  })
  const [expanded, setExpanded] = useState(false)
  const [copied, setCopied] = useState(false)
  const [message, setMessage] = useState('')
  const editor = useRef<ReactCodeMirrorRef>(null)
  const latest = useRef(source)
  const copyTimer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const extensions = useMemo(() => [
    cppLanguage, editorLabel,
    syntaxHighlighting(light),
  ], [])

  useEffect(() => {
    const timer = window.setTimeout(() => writeDraft(storageKey, source), 300)
    return () => window.clearTimeout(timer)
  }, [source, storageKey])

  useEffect(() => {
    function save() { writeDraft(storageKey, latest.current) }
    window.addEventListener('pagehide', save)
    return () => {
      window.removeEventListener('pagehide', save)
      save()
    }
  }, [storageKey])

  useEffect(() => () => {
    if (copyTimer.current) clearTimeout(copyTimer.current)
  }, [])

  useEffect(() => {
    if (!expanded) return
    function collapse(event: globalThis.KeyboardEvent) {
      if (event.key === 'Escape') setExpanded(false)
    }
    window.addEventListener('keydown', collapse)
    return () => window.removeEventListener('keydown', collapse)
  }, [expanded])

  function keyDown(event: KeyboardEvent<HTMLDivElement>) {
    if ((event.metaKey || event.ctrlKey) && event.key === 'Enter' && !blockedReason && !pending && source.trim()) {
      event.preventDefault()
      submit(source)
    }
  }

  async function copyCode() {
    try {
      await navigator.clipboard.writeText(source)
      setCopied(true)
      setMessage('')
      if (copyTimer.current) clearTimeout(copyTimer.current)
      copyTimer.current = setTimeout(() => setCopied(false), 1400)
    } catch { setMessage('Буфер обмена недоступен.') }
  }

  return <section className={`panel editor-panel${expanded ? ' is-expanded' : ''}`} aria-label="Редактор решения">
    <div className="editor-head">
      <span className="file-tab"><Icon name="file" size={15} /> Решение.cpp</span>
      <span className="language-chip"><Icon name="code" size={15} /> C++23</span>
    </div>
    <div className="code-window" onKeyDown={keyDown} onBlur={() => writeDraft(storageKey, latest.current)}>
      <CodeMirror ref={editor} className="code-editor" height="100%" value={source}
        onChange={(text) => { latest.current = text; setSource(text) }}
        theme={lightSurface} extensions={extensions} basicSetup={editorSetup} />
    </div>
    <div className="editor-toolbar">
      <button className="submit-button" type="button" onClick={() => submit(source)} disabled={pending || !!blockedReason || !source.trim()}>
        <Icon name={pending ? 'clock' : 'send'} size={19} /> {pending ? 'Отправляем…' : 'Отправить решение'}
      </button>
      <div className="editor-tools">
        <button type="button" className="icon-button" title={copied ? 'Скопировано' : 'Скопировать код'}
          aria-label={copied ? 'Скопировано' : 'Скопировать код'} onClick={() => void copyCode()}>
          <Icon name={copied ? 'check' : 'copy'} size={19} />
        </button>
        <button type="button" className="icon-button" title={expanded ? 'Свернуть редактор' : 'Развернуть редактор'}
          aria-label={expanded ? 'Свернуть редактор' : 'Развернуть редактор'} aria-pressed={expanded}
          onClick={() => { setExpanded(!expanded); editor.current?.view?.focus() }}>
          <Icon name={expanded ? 'shrink' : 'expand'} size={19} />
        </button>
      </div>
    </div>
    {blockedReason && <p className="inline-note">{blockedReason}</p>}
    {message && <p className="inline-note" role="status">{message}</p>}
  </section>
}
