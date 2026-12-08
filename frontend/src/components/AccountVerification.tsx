import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { Icon } from './Icon'

export interface PendingRegistration {
  id: string
  email: string
  email_sent: boolean
  code_expires_at: string
  resend_at: string
  expires_at: string
}

export function AccountVerification({ registration, busy, error, onEdit, onVerify, onResend }: {
  registration: PendingRegistration
  busy: boolean
  error: string
  onEdit: () => void
  onVerify: (code: string) => void
  onResend: () => void
}) {
  const [now, setNow] = useState(Date.now)
  const resendAt = Date.parse(registration.resend_at)
  const retryIn = Math.max(0, Math.ceil((resendAt - now) / 1000))
  const codeExpiresAt = Date.parse(registration.code_expires_at)
  const codeExpired = now >= codeExpiresAt
  const nextUpdate = retryIn ? Math.min(1000, resendAt - now) : codeExpiresAt - now

  useEffect(() => {
    if (nextUpdate <= 0) return
    const timer = window.setTimeout(() => setNow(Date.now()), nextUpdate)
    return () => window.clearTimeout(timer)
  }, [nextUpdate, now])

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const code = String(new FormData(event.currentTarget).get('code'))
    onVerify(code)
  }

  return <div className="account-verification">
    <div className="account-verification-icon"><Icon name="mail" size={24} /></div>
    <h2 id="account-heading">Подтвердите почту</h2>
    <p id="account-code-description" className="account-code-description" role="status">
      {registration.email_sent ? 'Код отправлен на' : 'Не удалось отправить письмо на'}
      <strong>{registration.email}</strong>
    </p>
    <form key={registration.code_expires_at} onSubmit={submit} aria-busy={busy}>
      <label htmlFor="account-code">Код из письма</label>
      <input className="account-code" id="account-code" name="code" inputMode="numeric" autoComplete="one-time-code"
        autoFocus required pattern="[0-9]{6}" maxLength={6} placeholder="000000" readOnly={busy}
        aria-describedby="account-code-description account-code-hint"
        onInput={(event) => { event.currentTarget.value = event.currentTarget.value.replace(/[^0-9]/g, '') }} />
      <p id="account-code-hint" className="account-hint">{codeExpired ? 'Срок кода истёк. Запросите новый.' : 'Шесть цифр. Код действует до 10 минут.'}</p>
      {error && <p className="action-error" role="alert">{error}</p>}
      <button className="primary-button" type="submit" data-register="true" disabled={busy}>
        {busy ? 'Подождите…' : 'Подтвердить'}
      </button>
    </form>
    <div className="account-verification-actions">
      <button type="button" disabled={busy || retryIn > 0} onClick={onResend}>
        {retryIn > 0 ? 'Повторить через ' + retryIn + ' с' : 'Отправить код снова'}
      </button>
      <button type="button" disabled={busy} onClick={onEdit}>Изменить адрес</button>
    </div>
  </div>
}
