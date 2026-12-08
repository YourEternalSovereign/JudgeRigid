import { useEffect, useRef, useState } from 'react'
import type { FormEvent } from 'react'
import { APIError, api, errorText } from '../api'
import { Icon } from './Icon'
import { PasswordInput } from './PasswordInput'

type ResetRequest = { id: string; expires_at: string }

export function PasswordReset({ onBack, onDone }: { onBack: () => void; onDone: () => void }) {
  const [email, setEmail] = useState('')
  const [challenge, setChallenge] = useState<ResetRequest | null>(null)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const request = useRef<AbortController | null>(null)

  useEffect(() => () => request.current?.abort(), [])

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (request.current) return
    const data = new FormData(event.currentTarget)
    const password = data.get('password')
    if (challenge && password !== data.get('confirm')) {
      setError('Пароли не совпадают.')
      return
    }
    const controller = new AbortController()
    request.current = controller
    setError('')
    setBusy(true)
    try {
      if (challenge) {
        if (Date.parse(challenge.expires_at) <= Date.now()) {
          setError('Код просрочен. Запросите новый.')
          return
        }
        await api('/accounts/password-reset/complete', {
          method: 'POST', signal: controller.signal,
          body: JSON.stringify({ id: challenge.id, code: data.get('code'), password }),
        })
        if (!controller.signal.aborted) onDone()
      } else {
        const result = await api<ResetRequest>('/accounts/password-reset', {
          method: 'POST', signal: controller.signal, body: JSON.stringify({ email: email.trim() }),
        })
        if (!controller.signal.aborted) setChallenge(result)
      }
    } catch (problem) {
      if (controller.signal.aborted) return
      if (problem instanceof APIError && problem.status === 422) setError('Код неверный, просрочен или попытки исчерпаны. Можно запросить новый.')
      else setError(errorText(problem))
    } finally {
      request.current = null
      if (!controller.signal.aborted) setBusy(false)
    }
  }

  return <div className="account-verification account-reset">
    <div className="account-verification-icon"><Icon name="lock" size={23} /></div>
    <h2 id="account-heading">Восстановление пароля</h2>
    {challenge && <p className="account-code-description" role="status">Если адрес подтверждён в JudgeRigid, на него придёт код. Код действует 10 минут.</p>}
    <form onSubmit={(event) => void submit(event)} aria-busy={busy} key={challenge?.id ?? 'request'}>
      {challenge ? <>
        <label htmlFor="reset-code">Код из письма</label>
        <input id="reset-code" className="account-code" name="code" inputMode="numeric" autoComplete="one-time-code"
          autoFocus required pattern="[0-9]{6}" maxLength={6} placeholder="000000" readOnly={busy}
          onInput={(event) => { event.currentTarget.value = event.currentTarget.value.replace(/[^0-9]/g, '') }} />
        <div className="account-field account-password">
          <label htmlFor="reset-password">Новый пароль</label>
          <PasswordInput id="reset-password" name="password" required minLength={12} maxLength={72}
            autoComplete="new-password" placeholder=" " readOnly={busy} aria-describedby="reset-hint" />
        </div>
        <div className="account-field account-password">
          <label htmlFor="reset-confirm">Повторите пароль</label>
          <PasswordInput id="reset-confirm" name="confirm" required minLength={12} maxLength={72}
            autoComplete="new-password" placeholder=" " readOnly={busy} />
        </div>
        <p id="reset-hint" className="account-hint">Минимум 12 символов. После смены пароля сессии на всех устройствах будут завершены.</p>
      </> : <div className="account-field">
        <label htmlFor="reset-email">Электронная почта</label>
        <input id="reset-email" name="email" type="email" value={email} onChange={(event) => setEmail(event.target.value)}
          required autoFocus maxLength={254} autoComplete="email" placeholder=" " readOnly={busy} />
      </div>}
      {error && <p className="action-error" role="alert">{error}</p>}
      <button className="primary-button" type="submit" disabled={busy} data-register="true">
        {busy ? 'Подождите…' : challenge ? 'Сохранить новый пароль' : 'Отправить код'}
      </button>
    </form>
    <div className="account-verification-actions">
      <button type="button" disabled={busy} onClick={onBack}>Вернуться ко входу</button>
      {challenge && <button type="button" disabled={busy} onClick={() => { setChallenge(null); setError('') }}>Запросить новый код</button>}
    </div>
  </div>
}
