import { useEffect, useId, useMemo, useRef, useState } from 'react'
import type { KeyboardEvent } from 'react'
import type { TopicGroup } from '../api'
import { Icon } from './Icon'

const normalize = (value: string) => value.trim().toLocaleLowerCase('ru').replaceAll('ё', 'е')

export function TaskSearch({ catalog, onSelect }: { catalog: TopicGroup[]; onSelect: (slug: string) => void }) {
  const [query, setQuery] = useState('')
  const [open, setOpen] = useState(false)
  const [index, setIndex] = useState(0)
  const input = useRef<HTMLInputElement>(null)
  const resultsId = useId()
  const results = useMemo(() => {
    const needle = normalize(query)
    return catalog.flatMap((topic) => topic.tasks.map((task) => ({ ...task, topic: topic.title })))
      .filter((task) => !needle || normalize(`${task.title} ${task.slug} ${task.topic}`).includes(needle))
      .sort((a, b) => Number(normalize(b.title).startsWith(needle)) - Number(normalize(a.title).startsWith(needle)))
      .slice(0, 7)
  }, [catalog, query])
  const current = Math.min(index, results.length - 1)

  function select(slug: string) {
    setOpen(false)
    setQuery('')
    setIndex(0)
    onSelect(slug)
    input.current?.blur()
  }

  useEffect(() => {
    function shortcut(event: globalThis.KeyboardEvent) {
      const target = event.target
      const editing = target instanceof HTMLElement && (target.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(target.tagName))
      if ((event.key === '/' && !editing && !event.metaKey && !event.ctrlKey) ||
          ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k')) {
        event.preventDefault()
        input.current?.focus()
      }
    }
    window.addEventListener('keydown', shortcut)
    return () => window.removeEventListener('keydown', shortcut)
  }, [])

  function onKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    if (event.key === 'Escape') {
      setOpen(false)
      return
    }
    if ((event.key === 'ArrowDown' || event.key === 'ArrowUp') && results.length) {
      event.preventDefault()
      setOpen(true)
      setIndex((current + (event.key === 'ArrowDown' ? 1 : -1) + results.length) % results.length)
    }
    if (event.key === 'Enter' && open && results[current]) {
      event.preventDefault()
      select(results[current].slug)
    }
  }

  return <div className="task-search" onBlur={(event) => {
    if (!event.currentTarget.contains(event.relatedTarget)) setOpen(false)
  }}>
    <label className="search-field">
      <Icon name="search" size={19} />
      <input ref={input} value={query} onChange={(event) => { setQuery(event.target.value); setOpen(true); setIndex(0) }}
        role="combobox" aria-label="Поиск задач" aria-autocomplete="list" aria-expanded={open}
        aria-controls={resultsId} aria-activedescendant={open && current >= 0 ? `${resultsId}-${current}` : undefined}
        onFocus={() => setOpen(true)} onClick={() => setOpen(true)} onKeyDown={onKeyDown}
        placeholder="Поиск задач…" autoComplete="off" />
      <kbd aria-hidden="true">/</kbd>
    </label>
    <div className="popover search-popover" data-open={open} inert={!open}>
      <div className="popover-caption">{query.trim() ? 'Результаты поиска' : 'Задачи каталога'}</div>
      <div role="listbox" id={resultsId} aria-label="Найденные задачи">
        {results.map((task, position) => <button type="button" role="option" tabIndex={-1}
          id={`${resultsId}-${position}`} key={task.slug} aria-selected={position === current}
          onPointerDown={(event) => event.preventDefault()} onPointerMove={() => setIndex(position)} onClick={() => select(task.slug)}>
          <Icon name="file" size={17} />
          <span><strong>{task.title}</strong><small>{task.topic}</small></span>
          <Icon name="arrow" size={15} />
        </button>)}
      </div>
      {results.length === 0 && <p className="empty-search" role="status">Ничего не найдено.</p>}
    </div>
  </div>
}
