export interface TaskSummary {
  slug: string
  title: string
  judge_available: boolean
}

export interface TopicGroup {
  slug: string
  title: string
  description: string
  tasks: TaskSummary[]
}

export interface Task extends TaskSummary {
  statement: string
  version: number
  time_limit_ms: number
  memory_limit_bytes: number
  output_limit_bytes: number
  submission_kind: 'program' | 'function'
  function_signature: string | null
  condition_image_src?: string
  condition_image_alt?: string
  examples: { input: string; expected_output: string }[]
}

export interface TestResult {
  position: number
  verdict: string
  duration_ms: number | null
  peak_memory_bytes: number | null
  public_input?: string
  public_expected_output?: string
}

export interface SubmissionStatus {
  id: string
  task_version_id: number
  task_slug: string
  task_title: string
  status: 'queued' | 'running' | 'finished' | 'cancelled' | 'failed'
  phase?: 'waiting' | 'compiling' | 'testing'
  verdict: string | null
  created_at: string
  finished_at: string | null
}

export interface SubmissionResult extends SubmissionStatus {
  tests: TestResult[]
  queue_reason?: 'worker_unavailable' | 'awaiting_publish' | 'awaiting_dispatch' | 'retry' | 'awaiting_slot'
  compile_output?: string
  passed_tests: number
  executed_tests: number
  configured_tests: number
  duration_ms: number | null
  peak_memory_bytes: number | null
}

export type Bookmark = Pick<TaskSummary, 'slug' | 'title'>

export interface Session {
  user_id: number
  username: string
  expires_at: string
}

export class APIError extends Error {
  status: number
  retryAfter: number

  constructor(status: number, message: string, retryAfter = 0) {
    super(message)
    this.status = status
    this.retryAfter = retryAfter
  }
}

export async function api<T>(path: string, options: RequestInit = {}): Promise<T> {
  const headers = new Headers(options.headers)
  if (options.body) headers.set('Content-Type', 'application/json')
  const timeout = AbortSignal.timeout(12_000)
  const signal = options.signal ? AbortSignal.any([options.signal, timeout]) : timeout
  const res = await fetch(`/api${path}`, { ...options, signal, credentials: 'same-origin', headers })
  if (!res.ok) throw new APIError(res.status, (await res.text()).trim(), Number(res.headers.get('Retry-After')) || 0)
  if (res.status === 204 || res.headers.get('Content-Length') === '0') return undefined as T
  const data = await res.text()
  return data ? JSON.parse(data) as T : undefined as T
}

export async function loadCatalog(signal: AbortSignal): Promise<TopicGroup[]> {
  const topics = await api<Omit<TopicGroup, 'tasks'>[]>('/topics', { signal })
  return Promise.all(topics.map(async (topic) => ({
    ...topic,
    tasks: await api<TaskSummary[]>(`/topics/${encodeURIComponent(topic.slug)}/tasks`, { signal }),
  })))
}

export function errorText(error: unknown): string {
  if (error instanceof APIError) {
    const messages: Record<number, string> = {
      400: 'Проверьте введённые данные.',
      401: 'Проверьте данные для входа или войдите заново.',
      404: 'Запись больше недоступна.',
      409: 'Такая запись уже существует или действие уже выполнено.',
      413: 'Размер решения превышает лимит 256 КиБ.',
      429: 'Слишком много запросов. Попробуйте чуть позже.',
    }
    return messages[error.status] ?? 'Сервис временно недоступен. Попробуйте ещё раз.'
  }
  return 'Не удалось подключиться к JudgeRigid. Попробуйте ещё раз.'
}

export const verdictLabels: Record<string, string> = {
  waiting: 'В очереди', compiling: 'Компиляция', testing: 'Выполнение тестов',
  queued: 'В очереди', running: 'Проверяем решение', cancelled: 'Отменено', failed: 'Ошибка проверки',
  accepted: 'Принято', wrong_answer: 'Неверный ответ', compile_error: 'Ошибка компиляции',
  runtime_error: 'Ошибка выполнения', time_limit_exceeded: 'Превышен лимит времени',
  memory_limit_exceeded: 'Превышен лимит памяти', output_limit_exceeded: 'Превышен лимит вывода',
}

export function submissionLabel(status: Pick<SubmissionStatus, 'verdict' | 'phase' | 'status'>) {
  return verdictLabels[status.verdict ?? status.phase ?? status.status] ?? 'Результат проверки'
}

export const queueMessages: Record<NonNullable<SubmissionResult['queue_reason']>, string> = {
  worker_unavailable: 'Воркер проверки недоступен. Посылка ждёт подключения воркера.',
  awaiting_publish: 'Посылка ждёт публикации в очередь проверки.',
  awaiting_dispatch: 'Посылка ждёт доставки воркеру.',
  retry: 'Посылка ждёт повторной попытки проверки.',
  awaiting_slot: 'Посылка ждёт свободного места у воркера.',
}

export interface AcademicGroup {
  id: number
  course: number
  name: string
}

export interface UserProfile {
  username: string
  bio: string
  avatar: boolean
  cover: boolean
  staff: boolean
  admin: boolean
  group: AcademicGroup | null
}

export const staffPanelHref = location.protocol === 'http:' && ['localhost', '127.0.0.1', '[::1]'].includes(location.hostname)
  ? 'https://localhost:9443/admin'
  : '/admin'
