import { lazy, Suspense, useCallback, useEffect, useId, useRef, useState } from 'react'
import { APIError, api, errorText, loadCatalog, staffPanelHref, submissionLabel, queueMessages, verdictLabels } from './api'
import type { Bookmark, Session, SubmissionResult, SubmissionStatus, Task, TestResult, TopicGroup, UserProfile } from './api'
import { previewCatalog, previewTasks } from './catalog-preview'
import { Icon } from './components/Icon'
import { AccountAvatar } from './components/AccountAvatar'
import { TaskSearch } from './components/TaskSearch'
import { VenomNavigation } from './components/VenomButton'
import './App.css'

const ProfileDialog = lazy(() => import('./components/ProfileDialog'))
const CodeEditor = lazy(() => import('./components/CodeEditor'))
const AccountDialog = lazy(() => import('./components/AccountDialog').then((module) => ({ default: module.AccountDialog })))
const defaultSlug = 'loop-1'
const views = [['tasks', 'Задачи'], ['bookmarks', 'Закладки'], ['history', 'Посылки']] as const
type View = typeof views[number][0]

function bytes(value: number | null) {
  if (value === null) return '—'
  return value >= 1024 * 1024
    ? `${(value / (1024 * 1024)).toLocaleString('ru', { maximumFractionDigits: 2 })} МиБ`
    : `${Math.round(value / 1024).toLocaleString('ru')} КиБ`
}

function running(status?: SubmissionStatus) {
  return !status || status.status === 'queued' || status.status === 'running'
}

function TopicPanel({ topic, expanded, slug, onToggle, onSelect }: {
  topic: TopicGroup; expanded: boolean; slug: string; onToggle: () => void; onSelect: (slug: string) => void
}) {
  const region = useId()
  return <div className="topic-group">
    <button type="button" className="topic-toggle" aria-expanded={expanded} aria-controls={region} onClick={onToggle}>
      <span className="topic-chevron"><Icon name="chevron" size={13} /></span>
      <Icon name="folder" size={18} />
      <span className="topic-name">{topic.title}</span>
      <small className="topic-count">{topic.tasks.length}</small>
    </button>
    <div id={region} className="collapsible" data-open={expanded} inert={!expanded}>
      <div className="topic-tasks">
        {topic.tasks.map((task) => <button type="button" key={task.slug} aria-current={task.slug === slug ? 'page' : undefined}
          className="task-link" onClick={() => onSelect(task.slug)}>
          <Icon name="circle" size={13} /><span>{task.title}</span>
        </button>)}
        {topic.tasks.length === 0 && <p className="inline-note">Задач пока нет.</p>}
      </div>
    </div>
  </div>
}

function CopyText({ text, title }: { text: string; title: string }) {
  const [status, setStatus] = useState<'idle' | 'copied' | 'error'>('idle')
  useEffect(() => {
    if (status === 'idle') return
    const timer = setTimeout(() => setStatus('idle'), 1500)
    return () => clearTimeout(timer)
  }, [status])

  async function copy() {
    try { await navigator.clipboard.writeText(text); setStatus('copied') }
    catch { setStatus('error') }
  }

  const description = status === 'copied' ? 'Скопировано' : status === 'error' ? 'Буфер обмена недоступен' : `Скопировать ${title.toLowerCase()}`
  return <div className="sample-part">
    <div><strong>{title}</strong><pre>{text || ' '}</pre></div>
    <button type="button" className="icon-button copy-button" aria-label={description} title={description} onClick={() => void copy()}>
      <Icon name={status === 'copied' ? 'check' : status === 'error' ? 'info' : 'copy'} size={17} />
    </button>
  </div>
}

function Problem({ task, topic, savedTask, bookmarkPending, onBookmark }: {
  task: Task; topic: string; savedTask: boolean; bookmarkPending: boolean; onBookmark: () => void
}) {
  const examples = task.examples
  return <article className="panel problem-panel">
    <div className="problem-top">
      <div className="crumb"><span>{topic}</span><Icon name="chevron" size={13} /><strong>{task.title}</strong></div>
      <button type="button" className="icon-button bookmark-button" aria-label={savedTask ? 'Убрать из закладок' : 'Добавить в закладки'}
        title={savedTask ? 'Убрать из закладок' : 'Добавить в закладки'} aria-pressed={savedTask}
        aria-disabled={bookmarkPending} onClick={bookmarkPending ? undefined : onBookmark}>
        <Icon name="bookmark" size={21} />
      </button>
    </div>
    <h1>{task.title}</h1>
    <div className="limits">
      <span><Icon name="clock" size={15} /> {task.time_limit_ms >= 1000 ? `${(task.time_limit_ms / 1000).toLocaleString('ru')} с` : `${task.time_limit_ms} мс`}</span>
      <span><Icon name="box" size={14} /> {bytes(task.memory_limit_bytes)}</span>
    </div>
    <div className="statement">
      {task.statement.split(/\n\s*\n/).map((paragraph, index) => <p className="statement-paragraph" key={index}>{paragraph}</p>)}
      {task.function_signature && <pre className="signature">{task.function_signature}</pre>}
    </div>
    {task.condition_image_src?.startsWith('/images/') && <img className="condition-image" src={task.condition_image_src}
      alt={task.condition_image_alt ?? 'Иллюстрация к условию'} loading="lazy" />}
    {!!examples.length && <section className="examples">
      <h2>{examples.length > 1 ? 'Примеры' : 'Пример'}</h2>
      {examples.map((example, index) => <div className="sample" key={index}>
        <CopyText text={example.input} title="Ввод" />
        <CopyText text={example.expected_output} title="Вывод" />
      </div>)}
    </section>}
  </article>
}

function ResultRefresh({ message, retry, refresh }: { message: string; retry: boolean; refresh: () => void }) {
  return <div className="panel action-error">
    <p role="status">{message}</p>
    {retry && <button className="text-button" type="button" onClick={refresh}>Повторить проверку статуса</button>}
  </div>
}

function Results({ data, cancel, cancelPending }: {
  data?: SubmissionResult; cancel: () => void; cancelPending: boolean
}) {
  const tests = data?.tests ?? []
  const done = data?.status === 'finished'
  const good = data?.verdict === 'accepted'
  const busy = Boolean(data && running(data))
  const heading = data ? submissionLabel(data) : 'Результат проверки'
  const time = data?.duration_ms ?? null
  const peak = data?.peak_memory_bytes ?? null
  return <section className="panel results-panel" aria-label="Результаты проверки">
    <div className="verdict-strip" data-tone={good ? 'good' : busy ? 'busy' : done || data?.status === 'failed' ? 'bad' : 'quiet'} aria-live="polite">
      <span className="verdict-icon"><Icon name={good ? 'check' : busy ? 'clock' : done ? 'close' : 'info'} size={21} /></span>
      <div className="verdict-title"><h2>{heading}</h2></div>
      {(time !== null || peak !== null) && <div className="verdict-metrics">
        {time !== null && <span title="Суммарное время запусков решения на выполненных тестах"><Icon name="clock" size={14} />{time} мс</span>}
        {peak !== null && <span title="Наибольший пик памяти песочницы среди выполненных тестов"><Icon name="box" size={13} />{bytes(peak)}</span>}
      </div>}
      {busy && <button type="button" className="text-button cancel-button" disabled={cancelPending}
        onClick={cancel}>{cancelPending ? 'Отменяем…' : 'Отменить'}</button>}
    </div>
    {data?.queue_reason && <p className="inline-note" role="status">{queueMessages[data.queue_reason]}</p>}
    {!!tests.length && <>
      <h3 className="tests-heading">Тесты <span>({data?.passed_tests}/{data?.executed_tests})</span></h3>
      <div className="test-list">
        {tests.map((test) => <TestInspection key={`${data?.id}:${test.position}`} test={test} />)}
        {data && data.executed_tests > tests.length && <p className="inline-note">Показаны первые {tests.length} тестов.</p>}
      </div>
    </>}
    {data?.compile_output && <pre className="compile-log">{data.compile_output}</pre>}
    {!data && <p className="inline-note">Отправьте решение, чтобы увидеть вердикт и результаты тестов.</p>}
  </section>
}

function TestInspection({ test }: { test: TestResult }) {
  const [open, setOpen] = useState(false)
  const region = useId()
  const failed = test.verdict !== 'accepted'
  const details = test.public_input !== undefined && test.public_expected_output !== undefined
  const row = <>
    <span className="test-mark" data-ok={!failed} title={verdictLabels[test.verdict]}>
      <Icon name={failed ? 'close' : 'check'} size={14} />
      <span className="sr-only">{verdictLabels[test.verdict]}</span>
    </span>
    <span>Тест {test.position}</span>
    <span title="Время запуска решения">{test.duration_ms === null ? '—' : `${test.duration_ms} мс`}</span>
    <span title="Пик памяти песочницы">{bytes(test.peak_memory_bytes)}</span>
  </>
  return <div className="test-inspection">
    {failed ? <>
      <button className="test-row test-inspection-toggle" type="button" aria-controls={region} aria-expanded={open}
        aria-label={`Тест ${test.position} — данные проверки`} onClick={() => setOpen(!open)}>
        {row}<span className="tests-chevron"><Icon name="chevron" size={14} /></span>
      </button>
      <div className="collapsible" id={region} data-open={open} inert={!open}>
        <div>
          {details && test.public_input !== undefined && test.public_expected_output !== undefined
            ? <div className="test-example">
              <CopyText text={test.public_input} title="Ввод" />
              <CopyText text={test.public_expected_output} title="Ожидаемый вывод" />
            </div>
            : <p className="test-private-note">У этого теста скрытые входные данные. У опубликованных примеров можно посмотреть ввод и ожидаемый вывод.</p>}
        </div>
      </div>
    </> : <div className="test-row">{row}<span /></div>}
  </div>
}

type WorkspacePreferences = { slug?: string; topic?: string | null; view?: View; historyId?: string | null }

function workspaceKey(userID: number) {
  return `judgerigid:workspace:id:${userID}`
}

function readWorkspace(userID: number): WorkspacePreferences {
  try { return JSON.parse(localStorage.getItem(workspaceKey(userID)) ?? '{}') ?? {} }
  catch { return {} }
}

function SignOutMenu({ onSignOut }: { onSignOut: (everywhere: boolean) => void }) {
  const [open, setOpen] = useState(false)
  const region = useId()
  return <div className="signout-menu"
    onPointerEnter={(event) => { if (event.pointerType === 'mouse') setOpen(true) }}
    onPointerLeave={(event) => { if (event.pointerType === 'mouse' && !event.currentTarget.contains(document.activeElement)) setOpen(false) }}
    onBlur={(event) => { if (!event.currentTarget.contains(event.relatedTarget)) setOpen(false) }}>
    <button className="signout-trigger" type="button" aria-expanded={open} aria-controls={region} onClick={() => setOpen(true)}>
      Выйти <Icon name="chevron" size={14} />
    </button>
    <div className="signout-slide" id={region} data-open={open} inert={!open}>
      <div className="signout-clip">
        <div className="signout-options">
          <button type="button" onClick={() => onSignOut(false)}>На этом устройстве</button>
          <button type="button" onClick={() => onSignOut(true)}>На всех устройствах</button>
        </div>
      </div>
    </div>
  </div>
}

function App() {
  const [view, setView] = useState<View>('tasks')
  const [catalog, setCatalog] = useState(previewCatalog)
  const [connected, setConnected] = useState<boolean | null>(null)
  const [connecting, setConnecting] = useState(true)
  const [connectionAttempt, setConnectionAttempt] = useState(0)
  const [slug, setSlug] = useState(() => new URLSearchParams(location.search).get('task') ?? defaultSlug)
  const [taskResponse, setTaskResponse] = useState<{ slug: string; data?: Task; missing?: boolean } | null>(null)
  const [expandedTopic, setExpandedTopic] = useState(() =>
    previewCatalog.find((topic) => topic.tasks.some((entry) => entry.slug === slug))?.slug ?? null)
  const [showTopics, setShowTopics] = useState(false)
  const [bookmarks, setBookmarks] = useState<Bookmark[] | null>(null)
  const [bookmarkPending, setBookmarkPending] = useState(false)
  const [bookmarkRevision, setBookmarkRevision] = useState(0)
  const [session, setSession] = useState<Session | null>(null)
  const [sessionLoading, setSessionLoading] = useState(true)
  const [profileOpen, setProfileOpen] = useState(false)
  const [profile, setProfile] = useState<UserProfile | null>(null)
  const [avatarRevision, setAvatarRevision] = useState(0)
  const [accountOpen, setAccountOpen] = useState(false)
  const [notice, setNotice] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [tracked, setTracked] = useState<Record<string, string>>({})
  const [outcome, setOutcome] = useState<{ path: string; data: SubmissionResult } | null>(null)
  const [history, setHistory] = useState<SubmissionStatus[] | null>(null)
  const [historyBefore, setHistoryBefore] = useState<string | null>(null)
  const [historyMore, setHistoryMore] = useState(false)
  const [historyPending, setHistoryPending] = useState(false)
  const [historyId, setHistoryId] = useState<string | null>(null)
  const [cancelPending, setCancelPending] = useState(false)
  const [resultProblem, setResultProblem] = useState<{ path: string; message: string; retry: boolean } | null>(null)
  const [reload, setReload] = useState(0)
  const requestKey = useRef<{ slug: string; source: string; key: string } | null>(null)
  const submissionPending = useRef(false)
  const sessionRevision = useRef(0)
  const profileRevision = useRef(0)
  const selectedSlug = useRef(slug)
  const workspaceOwner = useRef<number | null>(null)
  const restoreWorkspace = useCallback((next: Session) => {
    if (workspaceOwner.current === next.user_id) return
    workspaceOwner.current = next.user_id
    const saved = readWorkspace(next.user_id)
    const requestedTask = new URLSearchParams(location.search).get('task')
    const nextSlug = requestedTask ?? (typeof saved.slug === 'string' ? saved.slug : defaultSlug)
    const nextView = !requestedTask && views.some(([key]) => key === saved.view) ? saved.view ?? 'tasks' : 'tasks'
    selectedSlug.current = nextSlug
    setSlug(nextSlug)
    setView(nextView)
    const parent = previewCatalog.find((entry) => entry.tasks.some((item) => item.slug === nextSlug))?.slug ?? null
    setExpandedTopic(requestedTask ? parent : saved.topic === null || typeof saved.topic === 'string' ? saved.topic : parent)
    setHistoryId(typeof saved.historyId === 'string' && /^[0-9a-f-]{36}$/i.test(saved.historyId) ? saved.historyId : null)
  }, [])
  const clearSession = useCallback(() => {
    sessionRevision.current++
    workspaceOwner.current = null
    setSession(null)
    setAccountOpen(false)
    setNotice('')
    setProfile(null)
    setProfileOpen(false)
    setTracked({})
    setOutcome(null)
    setHistory(null)
    setHistoryBefore(null)
    setHistoryMore(false)
    setHistoryPending(false)
    setResultProblem(null)
    setHistoryId(null)
    setBookmarks(null)
    requestKey.current = null
  }, [])

  useEffect(() => {
    const request = new AbortController()
    const revision = sessionRevision.current
    try { sessionStorage.removeItem('judgerigid:session') } catch { /* Storage may be unavailable. */ }
    void api<Session>('/sessions/current', { signal: request.signal })
      .then((current) => {
        if (!request.signal.aborted && revision === sessionRevision.current) {
          restoreWorkspace(current)
          setSession(current)
        }
      })
      .catch(() => {})
      .finally(() => { if (!request.signal.aborted) setSessionLoading(false) })
    return () => request.abort()
  }, [connectionAttempt, restoreWorkspace])

  useEffect(() => {
    if (!session || workspaceOwner.current !== session.user_id) return
    try {
      localStorage.setItem(workspaceKey(session.user_id), JSON.stringify({ slug, topic: expandedTopic, view, historyId }))
    } catch { /* The current tab can still use its navigation state. */ }
  }, [session, slug, expandedTopic, view, historyId])

  useEffect(() => {
    if (!session) return
    const request = new AbortController()
    const revision = profileRevision.current
    void api<UserProfile>('/profile', { signal: request.signal })
      .then((current) => {
        if (!request.signal.aborted && revision === profileRevision.current) setProfile(current)
      })
      .catch(() => {})
    return () => request.abort()
  }, [session])

  const updateProfile = useCallback((next: UserProfile, avatarChanged: boolean) => {
    profileRevision.current++
    setProfile(next)
    if (avatarChanged) setAvatarRevision((value) => value + 1)
  }, [])

  const reconnect = useCallback(() => {
    setConnecting(true)
    setReload((value) => value + 1)
    setConnectionAttempt((attempt) => attempt + 1)
  }, [])

  useEffect(() => {
    window.addEventListener('online', reconnect)
    return () => window.removeEventListener('online', reconnect)
  }, [reconnect])

  useEffect(() => {
    if (!session) return
    const timer = setTimeout(clearSession, Math.max(0, Date.parse(session.expires_at) - Date.now()))
    return () => clearTimeout(timer)
  }, [session, clearSession])

  useEffect(() => {
    function syncVisibility() { document.documentElement.toggleAttribute('data-page-hidden', document.hidden) }
    syncVisibility()
    document.addEventListener('visibilitychange', syncVisibility)
    return () => document.removeEventListener('visibilitychange', syncVisibility)
  }, [])

  useEffect(() => {
    if (!session) return
    const request = new AbortController()
    void loadCatalog(request.signal).then((topics) => {
      if (!request.signal.aborted) {
        setCatalog(topics)
        setConnected(true)
        setExpandedTopic((current) => (current === null || topics.some((item) => item.slug === current)) ? current
          : topics.find((item) => item.tasks.some((entry) => entry.slug === selectedSlug.current))?.slug ?? null)
      }
    }).catch(() => { if (!request.signal.aborted) setConnected(false) })
      .finally(() => { if (!request.signal.aborted) setConnecting(false) })
    return () => request.abort()
  }, [connectionAttempt, session])

  useEffect(() => {
    if (!session) return
    const request = new AbortController()
    void api<Task>(`/tasks/${encodeURIComponent(slug)}`, { signal: request.signal }).then((data) => {
      if (!request.signal.aborted) setTaskResponse({ slug, data })
    }).catch((error) => {
      if (!request.signal.aborted) setTaskResponse({ slug, missing: error instanceof APIError && error.status === 404 })
    })
    return () => request.abort()
  }, [slug, connectionAttempt, session])

  useEffect(() => {
    if (!session) return
    const request = new AbortController()
    void api<Bookmark[]>('/bookmarks', { signal: request.signal })
      .then((items) => { if (!request.signal.aborted) setBookmarks(items) })
      .catch((error) => {
        if (request.signal.aborted) return
        if (error instanceof APIError && error.status === 401) clearSession()
        else setNotice(errorText(error))
      })
    return () => request.abort()
  }, [session, bookmarkRevision, clearSession])

  useEffect(() => {
    if (view !== 'history' || !session) return
    const request = new AbortController()
    const query = historyBefore ? `?before=${encodeURIComponent(historyBefore)}` : ''
    void api<SubmissionStatus[]>(`/submissions${query}`, { signal: request.signal })
      .then((items) => {
        if (request.signal.aborted) return
        setHistory((current) => {
          if (!historyBefore || !current) return items
          const known = new Set(current.map((item) => item.id))
          return [...current, ...items.filter((item) => !known.has(item.id))]
        })
        setHistoryMore(items.length === 50)
      })
      .catch((error) => {
        if (request.signal.aborted) return
        if (error instanceof APIError && error.status === 401) clearSession()
        else setNotice(errorText(error))
      })
      .finally(() => { if (!request.signal.aborted) setHistoryPending(false) })
    return () => request.abort()
  }, [view, session, historyBefore, connectionAttempt, clearSession])

  const trackedId = tracked[slug]
  const resultPath = view === 'history' ? historyId && `/submissions/${historyId}`
    : view === 'tasks' ? trackedId ? `/submissions/${trackedId}` : `/submissions/latest/${encodeURIComponent(slug)}` : null
  const activeResult = resultPath && resultPath === outcome?.path ? outcome.data : undefined
  const visibleResultProblem = resultProblem?.path === resultPath ? resultProblem : null
  const activeId = activeResult?.id ?? (view === 'history' ? historyId : trackedId)

  useEffect(() => {
    if (!resultPath || !session) return
    const path = resultPath
    const request = new AbortController()
    let timer: ReturnType<typeof setTimeout>
    let retries = 0
    function schedule(wait: number) { timer = setTimeout(() => { void refresh() }, wait) }
    async function refresh() {
      try {
        const result = await api<SubmissionResult>(path, { signal: request.signal })
        if (request.signal.aborted) return
        retries = 0
        setResultProblem(null)
        setOutcome({ path, data: result })
        if (running(result)) schedule(document.hidden ? 3000 : 900)
        else setHistory((items) => items?.map((item) => item.id === result.id ? result : item) ?? null)
      } catch (error) {
        if (request.signal.aborted) return
        if (error instanceof APIError && error.status === 401) clearSession()
        else if (error instanceof APIError && error.status === 404 && path.startsWith('/submissions/latest/')) {
          setResultProblem(null)
          setOutcome(null)
        } else if (!(error instanceof APIError) || error.status >= 500 || error.status === 429) {
          setResultProblem({ path, message: 'Не удалось обновить результат. Повторяем запрос.', retry: true })
          schedule(Math.min(15_000, 2000 * 2 ** Math.min(retries++, 3)))
        } else {
          setResultProblem({ path, message: errorText(error), retry: false })
          setOutcome(null)
        }
      }
    }
    void refresh()
    return () => { request.abort(); clearTimeout(timer) }
  }, [resultPath, session, reload, clearSession])

  const taskRequest = taskResponse?.slug === slug ? taskResponse : null
  const serverTask = taskRequest?.data
  const task = serverTask ?? (connected === false || taskRequest && !taskRequest.missing ? previewTasks[slug] : undefined)
  const submitBlocked = !serverTask || connected === false
    ? 'Для отправки решения нужно подключение к серверу.'
    : !serverTask.judge_available ? 'Для этой задачи ещё нет автоматической проверки.' : undefined
  const savedTask = Boolean(bookmarks?.some((item) => item.slug === slug))
  const topic = catalog.find((item) => item.tasks.some((entry) => entry.slug === slug))

  function selectTask(next: string) {
    selectedSlug.current = next
    setSlug(next)
    setView('tasks')
    setShowTopics(false)
    setNotice('')
    const parent = catalog.find((item) => item.tasks.some((entry) => entry.slug === next))
    if (parent) setExpandedTopic(parent.slug)
    const url = new URL(window.location.href)
    if (next === defaultSlug) url.searchParams.delete('task')
    else url.searchParams.set('task', next)
    window.history.replaceState(null, '', url)
  }

  function selectView(next: View) {
    setView(next)
    setNotice('')
    if (next === 'history' && view !== next) {
      setHistory(null)
      setHistoryBefore(null)
      setHistoryMore(false)
      setHistoryPending(false)
    }
    const url = new URL(location.href)
    if (next === 'tasks' && slug !== defaultSlug) url.searchParams.set('task', slug)
    else url.searchParams.delete('task')
    window.history.replaceState(null, '', url)
  }

  async function writeBookmark(taskSlug: string, remove: boolean) {
    setBookmarkPending(true)
    setNotice('')
    try {
      await api(`/bookmarks/${encodeURIComponent(taskSlug)}`, { method: remove ? 'DELETE' : 'PUT' })
      setBookmarkRevision((count) => count + 1)
    } catch (error) {
      if (error instanceof APIError && error.status === 401) clearSession()
      setNotice(errorText(error))
    } finally { setBookmarkPending(false) }
  }

  function toggleBookmark() {
    if (bookmarkPending || sessionLoading) return
    void writeBookmark(slug, savedTask)
  }

  async function send(taskSlug: string, source: string) {
    if (submissionPending.current || !source.trim()) return
    if (!session || Date.parse(session.expires_at) <= Date.now()) {
      clearSession()
      return
    }
    if (requestKey.current?.slug !== taskSlug || requestKey.current.source !== source) {
      requestKey.current = { slug: taskSlug, source, key: crypto.randomUUID() }
    }
    submissionPending.current = true
    setSubmitting(true)
    setNotice('')
    try {
      const receipt = await api<{ id: string }>('/submissions', {
        method: 'POST', headers: { 'Idempotency-Key': requestKey.current.key },
        body: JSON.stringify({ task_slug: taskSlug, source_code: source }),
      })
      setTracked((items) => ({ ...items, [taskSlug]: receipt.id }))
      setReload((count) => count + 1)
      requestKey.current = null
    } catch (error) {
      if (error instanceof APIError && error.status === 401) {
        clearSession()
      } else if (error instanceof APIError && error.status === 404) {
        setNotice('Проверка для этой задачи сейчас недоступна. Черновик остался в редакторе.')
      } else if (error instanceof APIError && error.status === 429 && error.retryAfter > 0) {
        setNotice(`Слишком много посылок. До следующей попытки: ${error.retryAfter} сек.`)
      } else {
        setNotice(errorText(error))
      }
    } finally {
      submissionPending.current = false
      setSubmitting(false)
    }
  }

  async function cancel() {
    if (!activeId || !session || cancelPending) return
    setCancelPending(true)
    try {
      await api(`/submissions/${activeId}/cancel`, { method: 'POST' })
      setReload((count) => count + 1)
    } catch (error) { setNotice(errorText(error)) }
    finally { setCancelPending(false) }
  }

  async function signOut(everywhere = false) {
    if (!session) return
    setAccountOpen(false)
    try {
      await api(everywhere ? '/sessions' : '/sessions/current', { method: 'DELETE' })
      const url = new URL(location.href)
      url.searchParams.delete('task')
      window.history.replaceState(null, '', url)
      clearSession()
    } catch (error) {
      if (error instanceof APIError && error.status === 401) clearSession()
      else setNotice(errorText(error))
    }
  }

  function withSession(next: Session) {
    clearSession()
    restoreWorkspace(next)
    setSession(next)
    setSessionLoading(false)
  }

  if (!session) {
    if (sessionLoading) return <main className="route-loading" role="status">Загружаем JudgeRigid…</main>
    return <Suspense fallback={<main className="route-loading" role="status">Загружаем вход…</main>}>
      <AccountDialog initialMode="login" onSession={withSession} />
    </Suspense>
  }

  return <>
    <div className="scene" aria-hidden="true" />
    <header className="topbar">
      <div className="topbar-inner">
        <a href="/" className="wordmark" onClick={(event) => { event.preventDefault(); selectView('tasks') }}>
          <span className="wordmark-icon"><Icon name="cube" size={35} /></span> JudgeRigid
        </a>
        <VenomNavigation items={views} active={view} suspended={profileOpen} onSelect={selectView} />
        <TaskSearch catalog={catalog} onSelect={selectTask} />
        <div className="top-actions">
          <div className="account-menu" onBlur={(event) => { if (!event.currentTarget.contains(event.relatedTarget)) setAccountOpen(false) }}
            onKeyDown={(event) => { if (event.key === 'Escape') { setAccountOpen(false); event.currentTarget.querySelector('button')?.focus() } }}>
            <button className="icon-button account-trigger" type="button" aria-label="Аккаунт" title={session?.username ?? 'Аккаунт'}
              aria-expanded={accountOpen} onClick={() => setAccountOpen(!accountOpen)}>
              <AccountAvatar
                username={session?.username}
                src={session && profile?.username === session.username && profile.avatar ? `/api/profile/avatar?v=${avatarRevision}` : undefined}
              />
            </button>
            <div className="popover account-popover" data-open={accountOpen} inert={!accountOpen}>
              <div className="popover-caption">{session.username}</div>
              <button type="button" onClick={() => { setProfileOpen(true); setAccountOpen(false) }}>Мой профиль</button>
              <button type="button" onClick={() => { selectView('history'); setAccountOpen(false) }}>Мои посылки</button>
              {profile?.staff && <a className="account-staff-link" href={staffPanelHref}>Панель проверяющего</a>}
              {accountOpen && <SignOutMenu onSignOut={(everywhere) => void signOut(everywhere)} />}
            </div>
          </div>
        </div>
      </div>
    </header>

    <main className="workspace">
      <aside className={`panel catalog-panel${showTopics ? ' mobile-open' : ''}`} aria-label="Каталог задач">
        <button className="catalog-heading" type="button" onClick={() => setShowTopics(!showTopics)} aria-expanded={showTopics} aria-controls="topics-panel">
          <span><Icon name="layers" size={23} /> Темы</span><Icon name="menu" size={19} />
        </button>
        <div className="catalog-desktop-heading"><Icon name="layers" size={23} /><h2>Темы</h2></div>
        <div className="catalog-scroll" id="topics-panel">
          {catalog.map((item) => <TopicPanel key={item.slug} topic={item} slug={view === 'tasks' ? slug : ''}
            expanded={expandedTopic === item.slug} onSelect={selectTask}
            onToggle={() => setExpandedTopic((current) => current === item.slug ? null : item.slug)} />)}
          {!catalog.length && <p className="inline-note">На сервере пока нет опубликованных задач.</p>}
        </div>
        <nav className="catalog-personal" aria-label="Личное">
          <button type="button" aria-current={view === 'bookmarks' ? 'page' : undefined} onClick={() => selectView('bookmarks')}>
            <Icon name="bookmark" size={18} /> Закладки
          </button>
          <button type="button" aria-current={view === 'history' ? 'page' : undefined} onClick={() => selectView('history')}>
            <Icon name="clock" size={18} /> Посылки
          </button>
        </nav>
        <div className="catalog-state" data-disconnected={!connecting && connected === false}>
          <span role="status"><i data-connected={!connecting && connected} aria-hidden="true" />
            {connecting ? 'Подключаем каталог…' : connected ? 'Каталог подключён' : 'Нет связи с сервером'}
          </span>
          {!connecting && connected === false &&
            <button type="button" className="text-button" onClick={reconnect}>Повторить</button>}
        </div>
      </aside>

      {view === 'tasks' && task && <>
        <Problem key={slug} task={task} topic={topic?.title ?? 'Задачи'} savedTask={savedTask}
          bookmarkPending={bookmarkPending || sessionLoading || Boolean(session && bookmarks === null)} onBookmark={toggleBookmark} />
        <div className="workbench">
          <Suspense fallback={<section className="panel editor-panel editor-loading" role="status">Загружаем редактор…</section>}>
            <CodeEditor key={`editor:${session.user_id}:${slug}`} slug={slug} userID={session.user_id}
              submit={(source) => { void send(slug, source) }} pending={submitting || sessionLoading} blockedReason={submitBlocked} />
          </Suspense>
          {notice && <div className="panel action-error" role="alert">{notice}</div>}
          {visibleResultProblem && <ResultRefresh message={visibleResultProblem.message} retry={visibleResultProblem.retry} refresh={() => setReload((value) => value + 1)} />}
          <Results key={`results:${slug}`} data={activeResult}
            cancel={() => void cancel()} cancelPending={cancelPending} />
        </div>
      </>}
      {view === 'tasks' && !task && <section className="panel collection-panel">
        <h1>{connecting || !taskRequest ? 'Загружаем задачу…' : taskRequest.missing ? 'Задача не найдена' : 'Не удалось загрузить задачу'}</h1>
        {!connecting && taskRequest?.missing && <p>Откройте другую задачу из каталога.</p>}
        {!connecting && taskRequest && !taskRequest.missing &&
          <button className="primary-button" type="button" onClick={reconnect}>Загрузить снова</button>}
      </section>}
      {view === 'bookmarks' && <section className="panel collection-panel">
        <h1>Закладки</h1>
        {notice && <p className="action-error" role="alert">{notice}</p>}
        {(sessionLoading || session && bookmarks === null && !notice) && <p role="status">Загружаем закладки…</p>}
        {session && bookmarks?.length === 0 && <p>Добавьте задачу в закладки кнопкой рядом с её условием.</p>}
        {session && bookmarks?.map((entry) => <button className="collection-row" type="button" key={entry.slug} onClick={() => selectTask(entry.slug)}>
          <Icon name="bookmark" size={18} /><strong>{entry.title}</strong><Icon name="arrow" size={18} />
        </button>)}
      </section>}
      {view === 'history' && <section className="panel collection-panel history-panel">
        <h1>Посылки</h1>
        <p className="inline-note">Храним посылки за последние 20 дней и не менее 50 последних. После года без посылок история очищается.</p>
        {notice && <p className="action-error" role="alert">{notice}</p>}
        {(sessionLoading || session && history === null && !notice) && <p role="status">Загружаем посылки…</p>}
        {session && history?.length === 0 && <p>Вы ещё не отправляли решения.</p>}
        {session && history?.map((item) => <button type="button" className="collection-row" key={item.id}
          aria-pressed={item.id === historyId} onClick={() => { setHistoryId(item.id); setNotice('') }}>
          <Icon name="clock" size={18} />
          <strong>{item.task_title}<small>{submissionLabel(activeResult?.id === item.id ? activeResult : item)}</small></strong>
          <time dateTime={item.created_at}>{new Date(item.created_at).toLocaleString('ru', { dateStyle: 'short', timeStyle: 'short' })}</time>
        </button>)}
        {historyMore && <button type="button" className="text-button" disabled={historyPending} onClick={() => {
          const before = history?.at(-1)?.id
          if (!before) return
          setNotice('')
          setHistoryPending(true)
          if (historyBefore === before) setConnectionAttempt((value) => value + 1)
          else setHistoryBefore(before)
        }}>{historyPending ? 'Загружаем…' : 'Загрузить ещё'}</button>}
        {visibleResultProblem && <ResultRefresh message={visibleResultProblem.message} retry={visibleResultProblem.retry} refresh={() => setReload((value) => value + 1)} />}
        {session && historyId && (activeResult ? <>
          <Results key={historyId} data={activeResult} cancel={() => void cancel()} cancelPending={cancelPending} />
          <button type="button" className="text-button" onClick={() => selectTask(activeResult.task_slug)}>Открыть задачу</button>
        </> : !notice && !visibleResultProblem && <p role="status">Загружаем результат…</p>)}
      </section>}
    </main>

    {profileOpen && session && <Suspense fallback={null}><ProfileDialog onClose={() => setProfileOpen(false)} onProfile={updateProfile} /></Suspense>}
  </>
}

export default App
