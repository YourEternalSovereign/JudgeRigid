import { useEffect, useRef, useState } from 'react'
import type { CSSProperties, FormEvent } from 'react'
import { APIError, api, errorText } from '../api'
import type { AcademicGroup, Session } from '../api'
import { Icon } from './Icon'
import { PasswordInput } from './PasswordInput'
import { PasswordReset } from './PasswordReset'
import { AccountVerification } from './AccountVerification'
import type { PendingRegistration } from './AccountVerification'
import './AccountDialog.css'
import './WorkspaceForms.css'

const headings = { login: 'Вход в JudgeRigid', register: 'Новый аккаунт' }
const scrambleGlyphs = 'Ж7ХБN3ФK9ЭRЦ'
const narrowScrambleGlyphs = '1:!·'
const nicknameHint = 'От 3 до 32 знаков. Заглавные и строчные латинские буквы, цифры и подчёркивание. Первый знак — буква.'
type AccountMode = keyof typeof headings

const storageKey = 'judgerigid-registration'

function readRegistration(): PendingRegistration | null {
  try {
    const saved = sessionStorage.getItem(storageKey)
    if (!saved) return null
    const registration: PendingRegistration = JSON.parse(saved)
    if (Date.parse(registration.expires_at) > Date.now()) return registration
    sessionStorage.removeItem(storageKey)
  } catch {
    // The current form also works when browser storage is unavailable.
  }
  return null
}

function saveRegistration(registration: PendingRegistration | null) {
  try {
    if (registration) sessionStorage.setItem(storageKey, JSON.stringify(registration))
    else sessionStorage.removeItem(storageKey)
  } catch {
    // The current form also works when browser storage is unavailable.
  }
}

function AccountBackdrop() {
  const canvas = useRef<HTMLCanvasElement>(null)
  const illustration = useRef<HTMLImageElement>(null)
  const staticScene = '(prefers-reduced-motion: reduce), (forced-colors: active)'
  const [reduced, setReduced] = useState(() => matchMedia(staticScene).matches)

  useEffect(() => {
    const preference = matchMedia(staticScene)
    const update = () => setReduced(preference.matches)
    preference.addEventListener('change', update)
    return () => preference.removeEventListener('change', update)
  }, [])

  useEffect(() => {
    const surface = canvas.current
    const paper = illustration.current
    if (!surface || !paper || reduced) return
    let disposed = false
    let stop: (() => void) | undefined
    void Promise.all([import('./account-scene'), paper.decode()]).then(([{ startAccountScene }]) => {
      if (!disposed) stop = startAccountScene(surface, paper)
    }).catch(() => { /* The static backdrop remains visible. */ })
    return () => { disposed = true; stop?.() }
  }, [reduced])

  return <div className="account-backdrop" aria-hidden="true">
    <img ref={illustration} className="account-paper" src="/art/energy-campus.webp" alt="" decoding="async" draggable={false} />
    {!reduced && <canvas ref={canvas} className="account-canvas" />}
  </div>
}

function AccountHeading({ mode, switched }: { mode: AccountMode; switched: boolean }) {
  const title = headings[mode]
  const previous = headings[mode === 'login' ? 'register' : 'login']

  return <h2 id="account-heading">
    <span className="sr-only">{title}</span>
    <span className="account-title" aria-hidden="true" key={mode}>
      {switched && <span className="account-title-layer account-title-previous">{previous}</span>}
      <span className="account-title-layer account-title-current">
        {switched ? Array.from(title, (letter, index) => {
          const glyphs = /[ijrtf]/i.test(letter) ? narrowScrambleGlyphs : scrambleGlyphs
          return <span key={index} className="account-title-letter"
            style={{ '--letter-index': index } as CSSProperties}>
            {letter.trim() && <span className="account-title-glyph">{glyphs[index % glyphs.length]}</span>}
            <span className="account-title-value">{letter}</span>
          </span>
        }) : title}
      </span>
    </span>
  </h2>
}

export function AccountDialog({ initialMode, loginOnly = false, onClose, onSession }: {
  initialMode: AccountMode; loginOnly?: boolean; onClose?: () => void; onSession: (session: Session) => void
}) {
  const [mode, setMode] = useState(initialMode)
  const [switched, setSwitched] = useState(false)
  const [pending, setPending] = useState(false)
  const [verification, setVerification] = useState(() => initialMode === 'register' ? readRegistration() : null)
  const [error, setError] = useState('')
  const [reset, setReset] = useState(false)
  const [passwordUpdated, setPasswordUpdated] = useState(false)
  const registering = mode === 'register'
  const [groups, setGroups] = useState<AcademicGroup[] | null>(null)
  const [groupsFailed, setGroupsFailed] = useState(false)
  const [course, setCourse] = useState('')
  const [group, setGroup] = useState('')
  const dialog = useRef<HTMLDialogElement>(null)
  const request = useRef<AbortController | null>(null)

  useEffect(() => {
    const element = dialog.current
    element?.showModal()
    return () => { element?.close(); request.current?.abort() }
  }, [])

  useEffect(() => {
    if (!registering || verification) return
    const controller = new AbortController()
    void api<AcademicGroup[]>('/groups', { signal: controller.signal })
      .then((items) => { setGroups(items); setGroupsFailed(false) })
      .catch(() => { if (!controller.signal.aborted) setGroupsFailed(true) })
    return () => controller.abort()
  }, [registering, verification])

  function updateVerification(receipt: PendingRegistration | null) {
    setVerification(receipt)
    saveRegistration(receipt)
  }

  async function runAuth(action: (signal: AbortSignal) => Promise<void>, resending = false) {
    if (request.current) return
    const controller = new AbortController()
    request.current = controller
    setError('')
    setPending(true)
    try {
      await action(controller.signal)
    } catch (problem) {
      if (controller.signal.aborted) return
      if (problem instanceof APIError) {
        if (problem.status === 410) {
          updateVerification(null)
          setError('Время регистрации истекло. Заполните форму ещё раз.')
          return
        }
        if (problem.status === 422) {
          setError('Код неверный, просрочен или попытки исчерпаны. Проверьте письмо или запросите новый код.')
          return
        }
        if (resending && verification && problem.status === 429 && problem.retryAfter > 0) {
          updateVerification({ ...verification, resend_at: new Date(Date.now() + problem.retryAfter * 1000).toISOString() })
        }
        if (problem.status === 409 && registering) {
          if (verification) updateVerification(null)
          setError('Эта почта уже зарегистрирована.')
          return
        }
        if (registering && problem.status === 400 &&
          ['course and group required', 'invalid course or group'].includes(problem.message)) {
          setError('Выберите курс и группу из списка. Если список изменился, обновите страницу.')
          return
        }
        if (registering && problem.status === 503) {
          setError('Регистрация по почте временно недоступна. Попробуйте позже.')
          return
        }
      }
      setError(errorText(problem))
    } finally {
      request.current = null
      if (!controller.signal.aborted) setPending(false)
    }
  }

  function authenticate(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    const email = String(form.get('email')).trim()
    const password = String(form.get('password'))
    void runAuth(async (signal) => {
      if (registering) {
        const receipt = await api<PendingRegistration>('/accounts', {
          method: 'POST', body: JSON.stringify({ username: String(form.get('username')).trim(), email, password, course: Number(course), group_id: Number(group) }), signal,
        })
        if (!signal.aborted) updateVerification(receipt)
        return
      }
      const session = await api<Session>('/sessions', {
        method: 'POST', body: JSON.stringify({ email, password }), signal,
      })
      if (!signal.aborted) onSession(session)
    })
  }

  function verify(code: string) {
    if (!verification) return
    void runAuth(async (signal) => {
      const session = await api<Session>('/accounts/verification', {
        method: 'POST', body: JSON.stringify({ id: verification.id, code }), signal,
      })
      if (!signal.aborted) {
        updateVerification(null)
        onSession(session)
      }
    })
  }

  function resend() {
    if (!verification) return
    void runAuth(async (signal) => {
      const receipt = await api<PendingRegistration>('/accounts/verification/resend', {
        method: 'POST', body: JSON.stringify({ id: verification.id }), signal,
      })
      if (!signal.aborted) updateVerification(receipt)
    }, true)
  }

  function choose(next: typeof mode) {
    if (next === mode || pending) return
    setError('')
    setReset(false)
    setPasswordUpdated(false)
    setSwitched(true)
    setVerification(next === 'register' ? readRegistration() : null)
    setMode(next)
  }

  return <dialog className="account-dialog" ref={dialog} onCancel={(event) => { event.preventDefault(); if (!pending && event.target === event.currentTarget) onClose?.() }}
    aria-labelledby="account-heading">
    <AccountBackdrop />
    <div className="account-page">
      <header className="account-header">
        <span className="wordmark"><Icon name="cube" size={34} /> JudgeRigid</span>
        {onClose && <button className="account-back" type="button" onClick={onClose} disabled={pending}><Icon name="arrow" size={17} /> Назад</button>}
      </header>
      <div className="account-stage">
        <section className="account-intro">
          <p className="account-kicker">Тренажёр C++23</p>
          <h1>Решайте задачи.<br />Проверяйте код.</h1>
          <p>Пишите решения в браузере и разбирайте результаты автоматической проверки.</p>
        </section>
        <section className="account-content" aria-labelledby="account-heading">
          {!loginOnly && !reset && <div className="account-modes" role="group" aria-label="Режим авторизации">
            <button type="button" aria-pressed={!registering} onClick={() => choose('login')} disabled={pending}>Вход</button>
            <button type="button" aria-pressed={registering} onClick={() => choose('register')} disabled={pending}>Регистрация</button>
          </div>}
          {reset ? <PasswordReset onBack={() => setReset(false)}
            onDone={() => { setReset(false); setPasswordUpdated(true) }} /> : verification ? <AccountVerification registration={verification} busy={pending} error={error}
            onEdit={() => { updateVerification(null); setError('') }} onVerify={verify} onResend={resend} /> : <>
            <AccountHeading mode={mode} switched={switched} />
            {passwordUpdated && <p className="account-updated" role="status">Пароль изменён. Войдите с новым паролем.</p>}
            <form onSubmit={authenticate} onChange={() => { if (error) setError('') }} aria-busy={pending}>
              <div className="account-field">
                <label htmlFor="account-email">Электронная почта</label>
                <input id="account-email" autoFocus required name="email" type="email" placeholder=" "
                  autoComplete={registering ? 'section-register email' : 'section-login username'}
                  maxLength={254} spellCheck={false} autoCapitalize="none" readOnly={pending} />
              </div>
              <div className="account-reveal" data-expanded={registering} inert={!registering}>
                <div className="account-reveal-clip">
                  <div className="account-field account-nickname">
                    <label htmlFor="account-username">Ник</label>
                    <input id="account-username" disabled={!registering} required={registering} name="username" placeholder=" "
                      autoComplete="nickname" autoCapitalize="none" spellCheck={false} maxLength={32}
                      pattern="[A-Za-z][A-Za-z0-9_]{2,31}" readOnly={pending} aria-describedby="account-nickname-hint"
                      onInput={(event) => event.currentTarget.setCustomValidity('')}
                      onInvalid={(event) => {
                        if (event.currentTarget.validity.patternMismatch) event.currentTarget.setCustomValidity(nicknameHint)
                      }} />
                  </div>
                  <p id="account-nickname-hint" className="account-hint">{nicknameHint}</p>
                  {registering && <div className="account-group-fields">
                    <label>Курс<select value={course} required disabled={pending || !groups?.length}
                      onChange={(event) => { setCourse(event.target.value); setGroup('') }}>
                      <option value="">Выберите курс</option>
                      {[...new Set(groups?.map((item) => item.course))].map((value) =>
                        <option key={value} value={value}>{value} курс</option>)}
                    </select></label>
                    <label>Группа<select value={group} required disabled={pending || !course} onChange={(event) => setGroup(event.target.value)}>
                      <option value="">Выберите группу</option>
                      {groups?.filter((item) => item.course === Number(course)).map((item) =>
                        <option key={item.id} value={item.id}>{item.name}</option>)}
                    </select></label>
                    {groupsFailed && <p className="action-error" role="alert">Не удалось загрузить группы. Откройте регистрацию снова.</p>}
                    {!groupsFailed && !groups && <p role="status">Загружаем группы…</p>}
                    {groups?.length === 0 && <p>Учебные группы ещё не добавлены. Обратитесь к преподавателю.</p>}
                  </div>}
                </div>
              </div>
              <div className="account-field account-password">
                <label htmlFor="account-password">Пароль</label>
                <PasswordInput key={mode} id="account-password" required name="password" placeholder=" "
                  minLength={registering ? 12 : undefined} maxLength={72} readOnly={pending}
                  autoComplete={registering ? 'section-register new-password' : 'section-login current-password'}
                  aria-describedby={registering ? 'account-password-hint' : undefined} />
              </div>
              <div className="account-reveal" data-expanded={registering} inert={!registering}>
                <div className="account-reveal-clip">
                  <p id="account-password-hint" className="account-hint">Минимум 12 символов.</p>
                </div>
              </div>
              {error && <p className="action-error" role="alert">{error}</p>}
              <button className="primary-button" type="submit" disabled={pending || (registering && !group)} data-register={registering}>
                {pending ? 'Подождите…' : registering ? 'Создать аккаунт' : 'Войти'}
              </button>
            </form>
            {!registering && <button className="text-button account-forgot" type="button" disabled={pending}
              onClick={() => { setError(''); setPasswordUpdated(false); setReset(true) }}>Забыли пароль?</button>}
          </>}
        </section>
      </div>
    </div>
  </dialog>
}
