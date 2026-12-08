import { useState } from 'react'
import type { ComponentProps } from 'react'
import { Icon } from './Icon'
import './PasswordInput.css'

export function PasswordInput({ id, ...props }: Omit<ComponentProps<'input'>, 'type'>) {
  const [visible, setVisible] = useState(false)
  return <div className="password-input">
    <input {...props} id={id} type={visible ? 'text' : 'password'} />
    <button type="button" className="password-eye" aria-label={visible ? 'Скрыть пароль' : 'Показать пароль'}
      aria-controls={id} onClick={() => setVisible((previous) => !previous)}>
      <Icon name={visible ? 'eyeOff' : 'eye'} size={19} />
    </button>
  </div>
}
