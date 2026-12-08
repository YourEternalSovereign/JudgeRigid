import { useState } from 'react'
import { Icon } from './Icon'

export function AccountAvatar({ src, username, size = 26 }: { src?: string; username?: string; size?: number }) {
  const [failedSrc, setFailedSrc] = useState<string | undefined>()
  if (src && src !== failedSrc) {
    return <img className="account-avatar-image" src={src} alt="" onError={() => setFailedSrc(src)} />
  }
  return username
    ? <span className="account-avatar-initial" aria-hidden="true">{username.slice(0, 1).toUpperCase()}</span>
    : <Icon name="user" size={size} />
}
