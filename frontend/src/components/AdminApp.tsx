import { useCallback, useEffect, useId, useRef, useState } from 'react'
import type { FormEvent, ReactNode } from 'react'
import { APIError, api, errorText, loadCatalog, submissionLabel, verdictLabels } from '../api'
import type { AcademicGroup, SubmissionResult, SubmissionStatus, TaskSummary, TopicGroup } from '../api'
import { Icon } from './Icon'
import { PasswordInput } from './PasswordInput'
import { ShaderSurface } from './ShaderSurface'
import './WorkspaceForms.css'
import './AdminDesign.css'

type Group = AcademicGroup & { reviewer: string; reviewer_email?: string }
type Access = { admin: boolean }
type Entry = Pick<SubmissionStatus, 'status' | 'phase' | 'verdict'> & {
  id: string
  username: string
  email: string
  group: string
  course: number
  task_title: string
  created_at: string
}
type Example = { input: string; expected_output: string }
type Test = { input: string; expected_outputs: string[]; comparison: string }
type Task = {
  slug: string
  topic: string
  title: string
  statement: string
  version: number
  time_limit_ms: number
  memory_limit_bytes: number
  output_limit_bytes: number
  examples: Example[]
  tests: Test[]
}

function emptyTask(topic: string): Task {
  return {
    slug: '', topic, title: '', statement: '', version: 0, time_limit_ms: 1000,
    memory_limit_bytes: 64 * 1024 * 1024, output_limit_bytes: 64 * 1024, examples: [], tests: [],
  }
}

function adminError(problem: unknown) {
  if (problem instanceof APIError && problem.status === 403) return 'Сертификат или права доступа не подходят для этого аккаунта.'
  if (problem instanceof APIError && problem.status === 409) return 'Запись уже существует или была изменена. Обновите данные перед сохранением.'
  return errorText(problem)
}

function json(method: string, data: unknown) {
  return { method, body: JSON.stringify(data) }
}

export default function AdminApp() {
  const [access, setAccess] = useState<Access | null>(null)
  const [auth, setAuth] = useState<'loading' | 'login' | 'denied' | 'unavailable'>('loading')
  const [loggingIn, setLoggingIn] = useState(false)
  const [loginMessage, setLoginMessage] = useState('')
  const [section, setSection] = useState<'journal' | 'catalog' | 'groups'>('journal')

  const check = useCallback(async (signal?: AbortSignal) => {
    try {
      setAccess(await api<Access>('/admin/me', { signal }))
    } catch (problem) {
      if (signal?.aborted) return
      if (problem instanceof APIError && problem.status === 401) setAuth('login')
      else if (problem instanceof APIError && problem.status === 403) setAuth('denied')
      else setAuth('unavailable')
    }
  }, [])

  useEffect(() => {
    const controller = new AbortController()
    void Promise.resolve().then(() => { if (!controller.signal.aborted) return check(controller.signal) })
    return () => controller.abort()
  }, [check])

  async function signIn(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (loggingIn) return
    const form = new FormData(event.currentTarget)
    setLoggingIn(true)
    setLoginMessage('')
    try {
      await api('/sessions', json('POST', { email: String(form.get('email')).trim(), password: form.get('password') }))
      await check()
    } catch (problem) {
      setLoginMessage(errorText(problem))
    } finally {
      setLoggingIn(false)
    }
  }

  return <div className="admin-shell" data-section={access ? section : undefined}>
    <header className="admin-header">
      <a className="wordmark" href="/"><Icon name="cube" size={28} /> JudgeRigid</a>
      {access && <nav aria-label="Разделы панели">
        <button type="button" aria-current={section === 'journal' ? 'page' : undefined} onClick={() => setSection('journal')}><Icon name="clock" size={17} />Журнал</button>
        <button type="button" aria-current={section === 'catalog' ? 'page' : undefined} onClick={() => setSection('catalog')}><Icon name="layers" size={17} />Каталог</button>
        <button type="button" aria-current={section === 'groups' ? 'page' : undefined} onClick={() => setSection('groups')}><Icon name="user" size={17} />Группы</button>
      </nav>}
      <a className="text-button admin-return" href="/">К задачам <Icon name="arrow" size={15} /></a>
    </header>
    <main className="admin-main">
      {!access && <section className="panel admin-panel admin-login">
        <div className="admin-lock"><Icon name="lock" size={25} /></div>
        <h1>Панель проверяющего</h1>
        {auth === 'loading' && <p role="status">Проверяем доступ…</p>}
        {auth === 'unavailable' && <p role="alert">Не удалось связаться с панелью. Проверьте, что открыли её HTTPS-адрес.</p>}
        {auth === 'denied' && <p role="alert">Текущий аккаунт не связан с этим сертификатом или ему не назначены права проверяющего. Войдите в учётную запись, для которой выдан сертификат.</p>}
        {auth === 'login' && <p>Войдите под аккаунтом преподавателя или администратора.</p>}
        {auth === 'unavailable' && <button type="button" className="primary-button" onClick={() => void check()}>Повторить</button>}
        {(auth === 'login' || auth === 'denied') && <form className="admin-form" onSubmit={(event) => void signIn(event)}>
          <label className="workspace-field">Электронная почта
            <input name="email" type="email" autoComplete="username" autoCapitalize="none" maxLength={254} required />
          </label>
          <div className="workspace-field">
            <label htmlFor="staff-password">Пароль</label>
            <PasswordInput id="staff-password" name="password" autoComplete="current-password" maxLength={72} required />
          </div>
          {loginMessage && <p className="action-error" role="alert">{loginMessage}</p>}
          <button className="primary-button" type="submit" disabled={loggingIn}>{loggingIn ? 'Проверяем…' : 'Войти в панель'}</button>
        </form>}
      </section>}
      {access && <>
        {section === 'journal' && <Journal />}
        {section === 'catalog' && <Catalog />}
        {section === 'groups' && <Groups admin={access.admin} />}
      </>}
    </main>
  </div>
}

function AdminMasthead({ visual, title, meta, action }: {
  visual: 'journal' | 'library' | 'constellation'
  title: string
  meta?: ReactNode
  action?: ReactNode
}) {
  return <header className="admin-masthead" data-visual={visual}>
    <ShaderSurface variant={visual} />
    <div className="admin-masthead-content">
      <h1>{title}</h1>
      {meta && <p>{meta}</p>}
      {action}
    </div>
  </header>
}

const journalDate = new Intl.DateTimeFormat('ru', { day: 'numeric', month: 'long', year: 'numeric' })
const journalTime = new Intl.DateTimeFormat('ru', { timeStyle: 'short' })
const journalCategories = [
  ['', 'Все'], ['accepted', 'Принятые'], ['failed', 'С ошибками'], ['pending', 'В проверке'], ['cancelled', 'Отменённые'],
] as const

function Journal() {
  const [items, setItems] = useState<Entry[] | null>(null)
  const [more, setMore] = useState(false)
  const [detail, setDetail] = useState<(SubmissionResult & { source: string }) | null>(null)
  const [message, setMessage] = useState('')
  const [busy, setBusy] = useState(false)
  const [groups, setGroups] = useState<Group[]>([])
  const [topics, setTopics] = useState<Omit<TopicGroup, 'tasks'>[]>([])
  const [group, setGroup] = useState('')
  const [topic, setTopic] = useState('')
  const [category, setCategory] = useState('')
  const [student, setStudent] = useState('')
  const [task, setTask] = useState('')
  const [taskOptions, setTaskOptions] = useState<TaskSummary[]>([])
  const listRequest = useRef<AbortController | null>(null)


  useEffect(() => {
    const controller = new AbortController()
    const { signal } = controller
    void Promise.all([api<Group[]>('/admin/groups', { signal }), api<Omit<TopicGroup, 'tasks'>[]>('/topics', { signal })])
      .then(([availableGroups, availableTopics]) => {
        if (!signal.aborted) { setGroups(availableGroups); setTopics(availableTopics) }
      }).catch((problem) => { if (!signal.aborted) setMessage(adminError(problem)) })
    return () => controller.abort()
  }, [])

  useEffect(() => {
    if (!topic) return
    const controller = new AbortController()
    void api<TaskSummary[]>(`/topics/${encodeURIComponent(topic)}/tasks`, { signal: controller.signal })
      .then((options) => { if (!controller.signal.aborted) setTaskOptions(options) })
      .catch((problem) => { if (!controller.signal.aborted) setMessage(adminError(problem)) })
    return () => controller.abort()
  }, [topic])

  const load = useCallback(async (before?: string) => {
    listRequest.current?.abort()
    const controller = new AbortController()
    listRequest.current = controller
    const { signal } = controller
    setBusy(true)
    setMessage('')
    try {
      const params = new URLSearchParams({ category, group, topic, task, student })
      if (before) params.set('before', before)
      const next = await api<Entry[]>(`/admin/submissions?${params}`, { signal })
      if (signal?.aborted) return
      setItems((existing) => before ? [...(existing ?? []), ...next] : next)
      setMore(next.length === 50)
    } catch (problem) {
      if (!signal?.aborted) setMessage(adminError(problem))
    } finally {
      if (!signal?.aborted) setBusy(false)
    }
  }, [category, group, topic, task, student])

  useEffect(() => {
    const controller = new AbortController()
    void Promise.resolve().then(() => { if (!controller.signal.aborted) return load() })
    return () => { controller.abort(); listRequest.current?.abort() }
  }, [load])

  async function show(id: string) {
    setBusy(true)
    setMessage('')
    try { setDetail(await api<SubmissionResult & { source: string }>(`/admin/submissions/${id}`)) }
    catch (problem) { setMessage(adminError(problem)) }
    finally { setBusy(false) }
  }

  const days: { date: string; rows: Entry[] }[] = []
  for (const item of items ?? []) {
    const date = journalDate.format(new Date(item.created_at))
    const last = days.at(-1)
    if (last?.date === date) last.rows.push(item)
    else days.push({ date, rows: [item] })
  }

  return <section className="admin-surface" data-overview="journal" data-category={category}>
    <AdminMasthead visual="journal" title="Журнал посылок"
      action={<button className="admin-masthead-action" type="button" disabled={busy} onClick={() => void load()}>Обновить</button>} />
    <div className="journal-controls">
      <div className="journal-categories" aria-label="Категории посылок">
        {journalCategories.map(([key, name]) => <button type="button" key={key} aria-pressed={category === key}
          onClick={() => { if (category !== key) { setItems(null); setMore(false); setCategory(key) } }}>{name}</button>)}
      </div>
      <div className="journal-filters">
        <label>Группа<select value={group} onChange={(event) => { setItems(null); setMore(false); setGroup(event.target.value) }}>
          <option value="">Все группы</option>
          {groups.map((item) => <option key={item.id} value={item.id}>{item.name} · {item.course} курс</option>)}
        </select></label>
        <label>Тема<select value={topic} onChange={(event) => { setItems(null); setMore(false); setTask(''); setTaskOptions([]); setTopic(event.target.value) }}>
          <option value="">Все темы</option>
          {topics.map((item) => <option key={item.slug} value={item.slug}>{item.title}</option>)}
        </select></label>
        <label>Задача<select value={task} disabled={!topic || taskOptions.length === 0}
          onChange={(event) => { setItems(null); setMore(false); setTask(event.target.value) }}>
          <option value="">{topic ? 'Все задачи темы' : 'Сначала выберите тему'}</option>
          {taskOptions.map((item) => <option key={item.slug} value={item.slug}>{item.title}</option>)}
        </select></label>
        <form className="journal-student" onSubmit={(event) => {
          event.preventDefault()
          const term = String(new FormData(event.currentTarget).get('student')).trim()
          if (term !== student) { setItems(null); setMore(false); setStudent(term) }
        }}>
          <label>Студент<input type="search" name="student" placeholder="Ник или почта" maxLength={254} /></label>
          <button type="submit" className="text-button">Найти</button>
          {student && <button type="reset" className="text-button" onClick={() => { setItems(null); setMore(false); setStudent('') }}>Сбросить</button>}
        </form>
      </div>
    </div>
    {message && <p role="alert" className="action-error">{message}</p>}
    {!items && !message && <p role="status">Загружаем посылки…</p>}
    {items?.length === 0 && <p className="admin-empty">По этим фильтрам посылок нет.</p>}
    <div className="journal-days">
      {days.map(({ date, rows }) => <section className="journal-day" key={date}>
        <h2><Icon name="clock" size={16} />{date}</h2>
        <ul className="journal-list">
          {rows.map((item) => <li key={item.id}>
            <button type="button" disabled={busy} onClick={() => void show(item.id)} className="journal-entry">
              <strong>{item.task_title}</strong>
              <span className="journal-person">{item.username}<small>{item.group ? `${item.group} · ` : ''}{item.email}</small></span>
              {category !== 'accepted' && <span className="journal-verdict" data-verdict={item.verdict ?? item.status}>{submissionLabel(item)}</span>}
              <time dateTime={item.created_at}>{journalTime.format(new Date(item.created_at))}</time>
              <Icon name="chevron" size={16} />
            </button>
          </li>)}
        </ul>
      </section>)}
    </div>
    {more && <button className="text-button" type="button" disabled={busy} onClick={() => void load(items?.at(-1)?.id)}>Загрузить ещё</button>}
    {detail && <JournalDetail detail={detail} close={() => setDetail(null)} />}
  </section>
}

function JournalDetail({ detail, close }: {
  detail: SubmissionResult & { source: string }; close: () => void
}) {
  const dialog = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const element = dialog.current
    element?.showModal()
    return () => element?.close()
  }, [])
  return <dialog className="admin-review-dialog" ref={dialog} onCancel={close} aria-labelledby="journal-detail-title">
    <div className="admin-title"><h2 id="journal-detail-title">{detail.task_title}</h2>
      <button className="icon-button" type="button" onClick={close} aria-label="Закрыть"><Icon name="close" /></button>
    </div>
    <p>{submissionLabel(detail)}</p>
    <dl className="journal-test-counts">
      <div><dt>Тестов в задаче</dt><dd>{detail.configured_tests}</dd></div>
      <div><dt>Выполнено</dt><dd>{detail.executed_tests}</dd></div>
      <div><dt>Пройдено</dt><dd>{detail.passed_tests}</dd></div>
    </dl>
    {detail.tests.length > 0 && <>
      <h3>Выполненные тесты</h3>
      <ul className="journal-test-results">{detail.tests.map((test) => <li key={test.position}>
        <strong>Тест {test.position}</strong>
        <span data-verdict={test.verdict}>{verdictLabels[test.verdict] ?? test.verdict}{test.duration_ms !== null && ` · ${test.duration_ms} мс`}</span>
      </li>)}</ul>
    </>}
    {detail.status === 'finished' && detail.configured_tests > detail.executed_tests &&
      <p className="journal-test-note">Тестов без результата — {detail.configured_tests - detail.executed_tests}.</p>}
    {detail.compile_output && <pre>{detail.compile_output}</pre>}
    <h3>Код решения</h3><pre>{detail.source}</pre>
  </dialog>
}

function Catalog() {
  const [catalog, setCatalog] = useState<TopicGroup[] | null>(null)
  const [topic, setTopic] = useState('')
  const [draft, setDraft] = useState<Task | null>(null)
  const [topicForm, setTopicForm] = useState<'new' | 'edit' | null>(null)
  const [search, setSearch] = useState('')
  const [message, setMessage] = useState('')
  const [failed, setFailed] = useState(false)
  const [busy, setBusy] = useState(false)

  async function load(signal: AbortSignal) {
    const data = await loadCatalog(signal)
    if (signal.aborted) return
    setCatalog(data)
    setTopic((current) => data.some((entry) => entry.slug === current) ? current : data[0]?.slug ?? '')
  }
  useEffect(() => {
    const controller = new AbortController()
    void Promise.resolve().then(() => { if (!controller.signal.aborted) return load(controller.signal) }).catch((problem) => {
      if (!controller.signal.aborted) { setFailed(true); setMessage(adminError(problem)) }
    })
    return () => controller.abort()
  }, [])

  const currentTopic = catalog?.find((entry) => entry.slug === topic)
  const tasks = currentTopic?.tasks.filter((task) => task.title.toLowerCase().includes(search.trim().toLowerCase()))
  async function action(fn: () => Promise<void>) {
    setBusy(true)
    setFailed(false)
    setMessage('')
    try { await fn() }
    catch (problem) { setFailed(true); setMessage(adminError(problem)) }
    finally { setBusy(false) }
  }

  function saveTopic(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const data = new FormData(event.currentTarget)
    const editing = topicForm === 'edit'
    const newSlug = editing ? topic : `topic-${crypto.randomUUID()}`
    void action(async () => {
      await api('/admin/topics', json('PUT', { slug: newSlug, title: data.get('title'), description: data.get('description'), create: !editing }))
      await load(AbortSignal.timeout(12_000))
      setTopic(newSlug)
      setTopicForm(null)
      setSearch('')
      setMessage('Тема сохранена.')
    })
  }

  function archive() {
    if (!currentTopic || !window.confirm(`Снять с публикации тему «${currentTopic.title}» и её задачи? История решений сохранится.`)) return
    void action(async () => {
      await api(`/admin/topics/${topic}`, { method: 'DELETE' })
      await load(AbortSignal.timeout(12_000))
      setTopicForm(null)
      setMessage('Тема снята с публикации.')
    })
  }

  return <section className="admin-surface" data-overview={draft ? undefined : 'catalog'}>
    {draft ? <div className="admin-title"><h1>Каталог задач</h1></div> :
      <AdminMasthead visual="library" title="Каталог задач"
        meta={catalog && <>Тем {catalog.length} · Задач {catalog.reduce((count, entry) => count + entry.tasks.length, 0)}</>}
        action={<button className="admin-masthead-action" type="button" disabled={busy} onClick={() => setTopicForm('new')}>＋ Тема</button>} />}
    {message && <p className={failed ? 'action-error' : 'inline-note'} role={failed ? 'alert' : 'status'}>{message}</p>}
    {draft ? <TaskForm key={draft.slug || 'new'} draft={draft} topics={catalog ?? []} busy={busy}
      close={() => setDraft(null)} publish={(task) => void action(async () => {
        await api('/admin/tasks', json('PUT', task))
        await load(AbortSignal.timeout(12_000))
        setTopic(task.topic)
        setDraft(null)
        setSearch('')
        setMessage('Версия задачи опубликована.')
      })} /> : <>
      {topicForm && <form key={`${topicForm}:${topic}`} onSubmit={saveTopic} className="admin-form admin-inline-form">
        <h2>{topicForm === 'edit' ? 'Редактировать тему' : 'Новая тема'}</h2>
        <label className="workspace-field">Название темы
          <input name="title" autoFocus defaultValue={topicForm === 'edit' ? currentTopic?.title : ''} required maxLength={160} />
        </label>
        <details>
          <summary>Описание темы</summary>
          <textarea name="description" aria-label="Описание темы" defaultValue={topicForm === 'edit' ? currentTopic?.description : ''} maxLength={3000} rows={2} />
        </details>
        <div className="admin-actions">
          <button className="primary-button" disabled={busy} type="submit">Сохранить</button>
          <button className="text-button" disabled={busy} type="button" onClick={() => setTopicForm(null)}>Отмена</button>
          {topicForm === 'edit' && <button className="text-button admin-danger" type="button" disabled={busy} onClick={archive}>Снять с публикации</button>}
        </div>
      </form>}
      <div className="admin-browser catalog-browser">
        <nav className="admin-index catalog-index" aria-label="Темы каталога">
          {!catalog && !message && <p role="status">Загружаем темы…</p>}
          {catalog?.map((entry) => <button type="button" key={entry.slug} disabled={busy} aria-pressed={topic === entry.slug}
            onClick={() => { setTopic(entry.slug); setTopicForm(null); setSearch('') }}>
            <Icon name="folder" size={17} /><span>{entry.title}</span><small>{entry.tasks.length}</small>
          </button>)}
        </nav>
        <section className="admin-sheet" aria-label="Задачи темы">
          {currentTopic && <>
            <div className="admin-title admin-sheet-title">
              <h2>{currentTopic.title}</h2>
              <div className="admin-actions">
                <button className="icon-button" type="button" disabled={busy} onClick={() => setTopicForm('edit')} aria-label="Изменить тему" title="Изменить тему">
                  <Icon name="edit" size={18} />
                </button>
                <button className="primary-button" type="button" disabled={busy} onClick={() => setDraft(emptyTask(topic))}>＋ Задача</button>
              </div>
            </div>
            {currentTopic.tasks.length > 5 && <label className="workspace-field admin-find">
              <span className="sr-only">Найти задачу</span>
              <input type="search" placeholder="Найти задачу в теме" value={search} onChange={(event) => setSearch(event.target.value)} />
            </label>}
            {!tasks?.length && <p className="admin-empty">{search ? 'Ничего не найдено.' : 'В этой теме пока нет задач.'}</p>}
            <ul className="admin-rows catalog-cards">
              {tasks?.map((item) => <li key={item.slug}><button type="button" disabled={busy} onClick={() => void action(async () => {
                setDraft(await api<Task>(`/admin/tasks/${item.slug}`))
              })}>
                <span className="catalog-card-icon"><Icon name="file" size={19} /></span>
                <span className="catalog-card-label">{item.title}{!item.judge_available && <small>Без автопроверки</small>}</span>
                <Icon name="chevron" size={16} />
              </button></li>)}
            </ul>
          </>}
          {catalog?.length === 0 && <p className="admin-empty">Добавьте первую тему.</p>}
        </section>
      </div>
    </>}
  </section>
}

function TaskForm({ draft, topics, busy, close, publish }: {
  draft: Task; topics: TopicGroup[]; busy: boolean; close: () => void; publish: (task: Task) => void
}) {
  const [examples, setExamples] = useState(draft.examples)
  const [tests, setTests] = useState(draft.tests)
  const number = (data: FormData, key: string) => Number(data.get(key))
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const data = new FormData(event.currentTarget)
    publish({ ...draft, slug: draft.slug || `task-${crypto.randomUUID()}`, topic: String(data.get('topic')), title: String(data.get('title')),
      statement: String(data.get('statement')), time_limit_ms: number(data, 'time'), memory_limit_bytes: number(data, 'memory') * 1024 * 1024,
      output_limit_bytes: number(data, 'output') * 1024, examples, tests })
  }
  return <form onSubmit={submit} className="admin-form task-draft">
    <div className="task-draft-atmosphere" aria-hidden="true"><ShaderSurface variant="veins" /></div>
    <div className="task-draft-hero">
      <ShaderSurface variant="current" />
      <div className="admin-title">
        <h2>{draft.version ? `Новая версия · ${draft.title}` : 'Новая задача'}</h2>
        <button className="text-button" type="button" onClick={close}>Закрыть</button>
      </div>
    </div>
    <label className="workspace-field task-draft-topic">Тема<select name="topic" defaultValue={draft.topic} required>
      {topics.map((item) => <option key={item.slug} value={item.slug}>{item.title}</option>)}
    </select></label>
    <label className="workspace-field">Название<input name="title" defaultValue={draft.title} required maxLength={160} /></label>
    <label className="workspace-field">Условие<textarea name="statement" defaultValue={draft.statement} required maxLength={32000} rows={7} /></label>
    <div className="admin-limits">
      <label className="workspace-field">Время, мс<input type="number" name="time" min={1} max={5000} defaultValue={draft.time_limit_ms} required /></label>
      <label className="workspace-field">Память, МиБ<input type="number" name="memory" min={16} max={512} step="any" defaultValue={draft.memory_limit_bytes / (1024 * 1024)} required /></label>
      <label className="workspace-field">Вывод, КиБ<input type="number" name="output" min={1 / 1024} max={1024} step="any" defaultValue={draft.output_limit_bytes / 1024} required /></label>
    </div>
    <h3>Открытые примеры</h3>
    {examples.map((sample, i) => <fieldset key={i}>
      <legend>Пример {i + 1}</legend>
      <div className="admin-columns">
        <label className="workspace-field">Ввод<textarea value={sample.input} onChange={(e) => setExamples(examples.map((v, j) => j === i ? { ...v, input: e.target.value } : v))} /></label>
        <label className="workspace-field">Ожидаемый вывод<textarea value={sample.expected_output} onChange={(e) => setExamples(examples.map((v, j) => j === i ? { ...v, expected_output: e.target.value } : v))} /></label>
      </div>
      <button className="text-button" type="button" onClick={() => setExamples(examples.filter((_, j) => j !== i))}>Удалить пример</button>
    </fieldset>)}
    <button className="text-button" type="button" disabled={examples.length >= 30} onClick={() => setExamples([...examples, { input: '', expected_output: '' }])}>Добавить пример</button>
    <h3>Тесты проверки</h3>
    {tests.length === 0 && <p>Добавьте хотя бы один тест, чтобы принимать решения по задаче.</p>}
    {tests.map((test, i) => {
      const update = (change: Partial<Test>) => setTests(tests.map((v, j) => j === i ? { ...v, ...change } : v))
      return <fieldset key={i}>
        <legend>Тест {i + 1}</legend>
        <label className="workspace-field">Сравнение<select value={test.comparison} onChange={(e) => update({ comparison: e.target.value })}>
          <option value="exact">Точное</option><option value="text_equals_folded">Текст без учёта регистра</option>
          <option value="text_contains_folded">Содержит текст</option><option value="numeric_sequence">Последовательность чисел</option>
          <option value="numeric_multiset">Числа в любом порядке</option>
        </select></label>
        <label className="workspace-field">Ввод<textarea value={test.input} onChange={(e) => update({ input: e.target.value })} /></label>
        {test.expected_outputs.map((output, j) => <div key={j} className="admin-output">
          <label className="workspace-field">Ожидаемый вывод {j + 1}<textarea value={output}
            onChange={(e) => update({ expected_outputs: test.expected_outputs.map((v, k) => k === j ? e.target.value : v) })} /></label>
          {j > 0 && <button className="text-button" type="button" onClick={() => update({ expected_outputs: test.expected_outputs.filter((_, k) => k !== j) })}>Удалить вариант</button>}
        </div>)}
        <div className="admin-actions">
          <button className="text-button" type="button" disabled={test.expected_outputs.length >= 12} onClick={() => update({ expected_outputs: [...test.expected_outputs, ''] })}>Добавить вариант вывода</button>
          <button className="text-button" type="button" onClick={() => setTests(tests.filter((_, j) => j !== i))}>Удалить тест</button>
        </div>
      </fieldset>
    })}
    <div className="admin-actions">
      <button className="text-button" type="button" disabled={tests.length >= 100} onClick={() => setTests([...tests, { input: '', comparison: 'exact', expected_outputs: [''] }])}>Добавить тест</button>
      <button className="primary-button" type="submit" disabled={busy}>Опубликовать</button>
    </div>
  </form>
}

type GroupMember = { id: number; username: string; email: string; submissions: number; accepted: number }

function Groups({ admin }: { admin: boolean }) {
  const [groups, setGroups] = useState<Group[] | null>(null)
  const [selected, setSelected] = useState<number | null>(null)
  const [members, setMembers] = useState<GroupMember[] | null>(null)
  const [revision, setRevision] = useState(0)
  const [manageMembers, setManageMembers] = useState(false)
  const [filter, setFilter] = useState('')
  const [form, setForm] = useState<'new' | 'edit' | null>(null)
  const [message, setMessage] = useState('')
  const [failed, setFailed] = useState(false)
  const [busy, setBusy] = useState(false)
  const group = groups?.find((item) => item.id === selected)

  useEffect(() => {
    const controller = new AbortController()
    void api<Group[]>('/admin/groups', { signal: controller.signal }).then((items) => {
      if (controller.signal.aborted) return
      setGroups(items)
      setSelected((current) => current ?? items[0]?.id ?? null)
    }).catch((problem) => {
      if (!controller.signal.aborted) { setFailed(true); setMessage(adminError(problem)) }
    })
    return () => controller.abort()
  }, [])

  useEffect(() => {
    if (selected === null) return
    const controller = new AbortController()
    void api<GroupMember[]>(`/admin/groups/${selected}/members`, { signal: controller.signal })
      .then((items) => { if (!controller.signal.aborted) setMembers(items) })
      .catch((problem) => { if (!controller.signal.aborted) { setFailed(true); setMessage(adminError(problem)) } })
    return () => controller.abort()
  }, [selected, revision])

  function selectGroup(id: number) {
    if (selected !== id) setMembers(null)
    setSelected(id)
    setFilter('')
    setManageMembers(false)
    setForm(null)
    setMessage('')
  }

  async function saveGroup(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const data = new FormData(event.currentTarget)
    setMessage('')
    setFailed(false)
    setBusy(true)
    try {
      const saved = await api<Group>('/admin/groups', json('PUT', {
        id: form === 'edit' ? group?.id ?? 0 : 0, course: Number(data.get('course')),
        name: data.get('name'), reviewer_email: String(data.get('reviewer_email')).trim(),
      }))
      setGroups(await api<Group[]>('/admin/groups'))
      selectGroup(saved.id)
      setMessage('Группа сохранена.')
    } catch (problem) { setFailed(true); setMessage(adminError(problem)) }
    finally { setBusy(false) }
  }

  async function updateMember(email: string, remove: boolean) {
    if (selected === null || busy) return
    if (remove && !window.confirm(`Исключить ${email} из группы? История посылок сохранится.`)) return
    setBusy(true)
    setFailed(false)
    setMessage('')
    try {
      await api(`/admin/groups/${selected}/members`, json('PUT', { email, remove }))
      setManageMembers(false)
      setRevision((value) => value + 1)
      setMessage(remove ? 'Участник исключён из группы.' : 'Участник добавлен в группу.')
    } catch (problem) {
      setFailed(true)
      if (problem instanceof APIError && problem.status === 409) setMessage('Участник уже в другой группе. Перевести его может администратор.')
      else if (problem instanceof APIError && problem.status === 404) setMessage('Подтверждённый аккаунт с этой почтой не найден.')
      else setMessage(adminError(problem))
    } finally {
      setBusy(false)
    }
  }

  const visibleMembers = members?.filter((member) => `${member.username} ${member.email}`.toLowerCase().includes(filter.trim().toLowerCase()))
  return <section className="admin-surface" data-overview="groups">
    <AdminMasthead visual="constellation" title="Учебные группы"
      meta={groups && <>Групп {groups.length}</>}
      action={admin && <button className="admin-masthead-action" type="button" disabled={busy} onClick={() => setForm('new')}>＋ Группа</button>} />
    {message && <p role={failed ? 'alert' : 'status'} className={failed ? 'action-error' : 'inline-note'}>{message}</p>}
    {admin && form && <form key={`${form}:${selected}`} className="admin-form admin-inline-form" onSubmit={(event) => void saveGroup(event)}>
      <h2>{form === 'edit' ? 'Назначить проверяющего' : 'Новая группа'}</h2>
      {form === 'new' ? <div className="admin-columns">
        <label className="workspace-field">Название группы<input name="name" autoFocus maxLength={80} required /></label>
        <label className="workspace-field">Курс<input name="course" type="number" min={1} max={6} defaultValue={1} required /></label>
      </div> : <>
        <input name="name" type="hidden" value={group?.name ?? ''} />
        <input name="course" type="hidden" value={group?.course ?? 1} />
      </>}
      <label className="workspace-field">Почта проверяющего<input name="reviewer_email" type="email" defaultValue={form === 'edit' ? group?.reviewer_email : ''} maxLength={254} required /></label>
      <div className="admin-actions">
        <button type="submit" className="primary-button" disabled={busy}>Сохранить</button>
        <button type="button" className="text-button" disabled={busy} onClick={() => setForm(null)}>Отмена</button>
      </div>
    </form>}
    <div className="groups-browser">
      <nav className="group-tiles" aria-label="Список групп">
        {!groups && !message && <p role="status">Загружаем группы…</p>}
        {groups?.map((item) => <button type="button" key={item.id} disabled={busy} aria-pressed={selected === item.id} onClick={() => selectGroup(item.id)}>
          <span className="group-tile-icon"><Icon name="user" size={24} /></span>
          <span className="group-tile-label"><small>{item.course} курс</small><strong>{item.name}</strong></span>
          <Icon name="chevron" size={16} />
        </button>)}
      </nav>
      {groups && <section className="admin-sheet group-roster" aria-label="Участники группы">
        {group && <>
          <div className="admin-title admin-sheet-title">
            <div><h2>{group.name}</h2><p>{group.course} курс · Проверяющий {group.reviewer}</p></div>
            {admin && <button className="icon-button" type="button" title="Сменить проверяющего" disabled={busy}
              aria-label="Сменить проверяющего" onClick={() => setForm('edit')}><Icon name="edit" size={18} /></button>}
          </div>
          <div className="admin-title group-member-head">
            <h3>Участники {members && <small>{members.length}</small>}</h3>
            <button type="button" className="text-button" aria-expanded={manageMembers} disabled={busy}
              onClick={() => setManageMembers((open) => !open)}>Добавить участника</button>
          </div>
          {manageMembers && <form className="group-member-form" onSubmit={(event) => {
            event.preventDefault()
            const email = String(new FormData(event.currentTarget).get('email')).trim()
            if (admin && !window.confirm(`Добавить ${email} в эту группу? Если участник уже состоит в другой группе, он будет переведён.`)) return
            void updateMember(email, false)
          }}>
            <label className="workspace-field">Почта участника
              <input name="email" type="email" maxLength={254} required autoFocus readOnly={busy} />
            </label>
            <button type="submit" className="primary-button" disabled={busy}>Добавить</button>
          </form>}
          {members && members.length > 0 && <label className="workspace-field admin-find">
            <span className="sr-only">Найти участника</span>
            <input type="search" placeholder="Поиск по нику или почте" value={filter} onChange={(event) => setFilter(event.target.value)} />
          </label>}
          {!members && !message && <p role="status">Загружаем участников…</p>}
          {visibleMembers?.length === 0 && <p className="admin-empty">{filter ? 'Никого не найдено.' : 'В этой группе пока нет участников.'}</p>}
          {visibleMembers && visibleMembers.length > 0 && <ul className="member-list">
            {visibleMembers.map((member) => <li key={member.id}>
              <span className="member-avatar" aria-hidden="true">{member.username.slice(0, 1).toUpperCase()}</span>
              <div className="member-identity"><strong>{member.username}</strong><span>{member.email}</span></div><small>Посылок {member.submissions} · Принято {member.accepted}</small>
              <button type="button" className="text-button admin-danger" disabled={busy} aria-label={`Исключить ${member.email}`}
                onClick={() => void updateMember(member.email, true)}>Исключить</button>
            </li>)}
          </ul>}
          <AuditHistory key={`group:audit:${group.id}:${revision}`} group={group.id} />
        </>}
        {groups.length === 0 && <p className="admin-empty">Доступных групп пока нет.</p>}
      </section>}
    </div>
    {admin && <AuditHistory key={`audit:${revision}`} />}
    {admin && <CertificateAccess />}
  </section>
}

type AuditEvent = { id: number; actor: string; action: string; entity: string; target: string; created_at: string }
const auditLabels: Record<string, string> = {
  publish: 'Опубликована задача', save: 'Сохранена тема', archive: 'Тема снята с публикации',
  assign: 'Назначен проверяющий', enroll: 'Привязан сертификат', revoke: 'Отозван сертификат',
  member_add: 'Добавлен участник', member_remove: 'Исключён участник',
}

function AuditHistory({ group }: { group?: number }) {
  const [open, setOpen] = useState(false)
  const [events, setEvents] = useState<AuditEvent[] | null>(null)
  const [message, setMessage] = useState('')
  const [busy, setBusy] = useState(false)
  const [more, setMore] = useState(false)
  const [before, setBefore] = useState<number | undefined>()

  useEffect(() => {
    if (!open) return
    const controller = new AbortController()
    const params = new URLSearchParams()
    if (group) params.set('group', String(group))
    if (before) params.set('before', String(before))
    void Promise.resolve().then(async () => {
      if (controller.signal.aborted) return
      setBusy(true)
      setMessage('')
      try {
        const rows = await api<AuditEvent[]>(`/admin/audit?${params}`, { signal: controller.signal })
        if (controller.signal.aborted) return
        setEvents((previous) => before ? [...(previous ?? []), ...rows] : rows)
        setMore(rows.length === 50)
      } catch (problem) { if (!controller.signal.aborted) setMessage(adminError(problem)) }
      finally { if (!controller.signal.aborted) setBusy(false) }
    })
    return () => controller.abort()
  }, [open, group, before])

  return <details className="admin-audit" onToggle={(event) => {
    setOpen(event.currentTarget.open)
    if (!event.currentTarget.open) { setBefore(undefined); setEvents(null); setMore(false) }
  }}>
    <summary>{group ? 'История группы' : 'Журнал изменений'}</summary>
    {busy && !events && <p role="status">Загружаем изменения…</p>}
    {message && <p role="alert" className="action-error">{message}</p>}
    {events?.length === 0 && <p className="admin-empty">Изменений пока нет.</p>}
    {events && events.length > 0 && <ul className="admin-audit-list">
      {events.map((item) => <li key={item.id}>
        <strong>{auditLabels[item.action] ?? item.action}</strong>
        <span>{item.target} · {item.actor}</span>
        <time dateTime={item.created_at}>{new Date(item.created_at).toLocaleString('ru', { dateStyle: 'short', timeStyle: 'short' })}</time>
      </li>)}
    </ul>}
    {more && <button type="button" className="text-button" disabled={busy} onClick={() => setBefore(events?.at(-1)?.id)}>Загрузить ещё</button>}
  </details>
}

function CertificateAccess() {
  const [open, setOpen] = useState(false)
  const heading = useId()
  const region = useId()
  const section = useRef<HTMLElement>(null)

  useEffect(() => {
    if (open && matchMedia('(prefers-reduced-motion: reduce)').matches) {
      section.current?.scrollIntoView({ block: 'nearest', behavior: 'instant' })
    }
  }, [open])

  return <section ref={section} className="admin-certificates">
    <button type="button" id={heading} className="certificate-toggle" aria-expanded={open} aria-controls={region}
      onClick={() => setOpen((expanded) => !expanded)}>
      <Icon name="lock" size={19} /> Доступ по сертификатам <Icon name="chevron" size={17} />
    </button>
    <div className="certificate-disclosure" id={region} role="region" aria-labelledby={heading} inert={!open}
      data-open={open} onTransitionEnd={(event) => {
        if (open && event.target === event.currentTarget && event.propertyName === 'grid-template-rows') {
          section.current?.scrollIntoView({ block: 'nearest', behavior: 'smooth' })
        }
      }}>
      <div className="certificate-disclosure-inner"><StaffCertificates /></div>
    </div>
  </section>
}

interface StaffCertificate {
  username: string
  email: string
  fingerprint: string
}

function StaffCertificates() {
  const [certificates, setCertificates] = useState<StaffCertificate[] | null>(null)
  const [busy, setBusy] = useState(false)
  const [notice, setNotice] = useState<{ text: string; failed?: boolean } | null>(null)

  useEffect(() => {
    const controller = new AbortController()
    void api<StaffCertificate[]>('/admin/certificates', { signal: controller.signal })
      .then((entries) => { if (!controller.signal.aborted) setCertificates(entries) })
      .catch((problem) => { if (!controller.signal.aborted) setNotice({ text: adminError(problem), failed: true }) })
    return () => controller.abort()
  }, [])

  async function attach(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (busy) return
    const form = event.currentTarget
    const fields = new FormData(form)
    const file = fields.get('certificate')
    if (!(file instanceof File) || !file.size || file.size > 16 * 1024 || !/\.(pem|crt|cer)$/i.test(file.name)) {
      setNotice({ text: 'Выберите публичный сертификат .pem, .crt или .cer размером до 16 КиБ.', failed: true })
      return
    }
    setBusy(true)
    setNotice(null)
    try {
      const certificate = btoa(String.fromCharCode(...new Uint8Array(await file.arrayBuffer())))
      const attached = await api<StaffCertificate>('/admin/certificates', json('PUT', {
        email: String(fields.get('email')).trim(), certificate,
      }))
      setCertificates((entries) => [...(entries ?? []).filter((item) => item.fingerprint !== attached.fingerprint), attached])
      form.reset()
      setNotice({ text: `Сертификат привязан к аккаунту ${attached.username}.` })
    } catch (problem) {
      const text = problem instanceof APIError && problem.status === 400
        ? 'Загрузите действующий клиентский сертификат, который выдан для панели проверяющих.'
        : problem instanceof APIError && problem.status === 404
          ? 'Назначьте этот аккаунт проверяющим группы, затем привяжите сертификат.'
          : adminError(problem)
      setNotice({ text, failed: true })
    } finally {
      setBusy(false)
    }
  }

  async function revoke(entry: StaffCertificate) {
    if (busy || !window.confirm(`Отозвать доступ для сертификата аккаунта ${entry.username}?`)) return
    setBusy(true)
    setNotice(null)
    try {
      await api('/admin/certificates', json('PUT', { email: entry.email, fingerprint: entry.fingerprint, revoke: true }))
      setCertificates((entries) => entries?.filter((item) => item.fingerprint !== entry.fingerprint) ?? null)
      setNotice({ text: 'Доступ по сертификату отозван.' })
    } catch (problem) {
      setNotice({ text: adminError(problem), failed: true })
    } finally {
      setBusy(false)
    }
  }

  return <section className="certificate-card">
    <h2>Клиентские сертификаты</h2>
    <form className="admin-form admin-certificate-form" onSubmit={(event) => void attach(event)}>
      <label className="workspace-field">Почта проверяющего<input name="email" type="email" maxLength={254} spellCheck={false} required /></label>
      <label className="workspace-field">Публичный сертификат
        <input name="certificate" type="file" accept=".pem,.crt,.cer" aria-describedby="staff-certificate-hint" required />
      </label>
      <p id="staff-certificate-hint">Загрузите .pem, .crt или .cer. Панель сама вычислит отпечаток SHA‑256.</p>
      <button type="submit" className="primary-button certificate-submit" disabled={busy}>
        <Icon name="lock" size={17} /> Привязать сертификат
      </button>
    </form>
    {notice && <p className={notice.failed ? 'action-error' : 'inline-note'} role={notice.failed ? 'alert' : 'status'}>{notice.text}</p>}
    {certificates?.length === 0 && <p>Привязанных сертификатов пока нет.</p>}
    {certificates && certificates.length > 0 && <ul className="admin-certificate-list">
      {certificates.map((entry) => <li key={entry.fingerprint}>
        <div><strong>{entry.username}</strong><span className="certificate-owner">{entry.email}</span><code title={entry.fingerprint}>{entry.fingerprint.slice(0, 12)}…</code></div>
        <button className="text-button certificate-revoke" type="button" disabled={busy} onClick={() => void revoke(entry)}>Отозвать</button>
      </li>)}
    </ul>}
  </section>
}
