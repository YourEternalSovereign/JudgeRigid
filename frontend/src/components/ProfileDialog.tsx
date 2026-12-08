import { useEffect, useRef, useState } from 'react'
import type { FormEvent, ReactNode } from 'react'
import { api, errorText } from '../api'
import type { UserProfile } from '../api'
import { AccountAvatar } from './AccountAvatar'
import { Icon } from './Icon'
import { ShaderSurface } from './ShaderSurface'
import './WorkspaceForms.css'

type ImageKind = 'avatar' | 'cover'

function ImagePicker({ kind, busy, label, children, choose }: {
  kind: ImageKind; busy: boolean; label: string; children: ReactNode; choose: (kind: ImageKind, file: File) => void
}) {
  return <label className="profile-upload" data-image={kind} title={label}>
    {children}
    <input type="file" aria-label={label} accept="image/png,image/jpeg" disabled={busy} onChange={(event) => {
      const file = event.currentTarget.files?.[0]
      event.currentTarget.value = ''
      if (file) choose(kind, file)
    }} />
  </label>
}

export default function ProfileDialog({ onClose, onProfile }: {
  onClose: () => void
  onProfile: (profile: UserProfile, avatarChanged: boolean) => void
}) {
  const dialog = useRef<HTMLDialogElement>(null)
  const backdropPress = useRef(false)
  const request = useRef(new AbortController())
  const [profile, setProfile] = useState<UserProfile | null>(null)
  const [bio, setBio] = useState('')
  const [editing, setEditing] = useState(false)
  const [busy, setBusy] = useState(false)
  const [feedback, setFeedback] = useState('')
  const [failed, setFailed] = useState(false)
  const [revision, setRevision] = useState(() => Date.now())

  useEffect(() => {
    const element = dialog.current
    element?.showModal()
    return () => { element?.close() }
  }, [])

  useEffect(() => {
    const controller = new AbortController()
    request.current = controller
    void api<UserProfile>('/profile', { signal: controller.signal }).then((data) => {
      if (controller.signal.aborted) return
      setProfile(data)
      setBio(data.bio)
      onProfile(data, false)
    }).catch((problem) => {
      if (!controller.signal.aborted) {
        setFailed(true)
        setFeedback(errorText(problem))
      }
    })
    return () => controller.abort()
  }, [onProfile])

  async function changeImage(kind: ImageKind, file?: File) {
    if (busy || !profile) return
    setFailed(false)
    setFeedback('')
    if (file && (!['image/jpeg', 'image/png'].includes(file.type) || file.size > 2 * 1024 * 1024)) {
      setFailed(true)
      setFeedback('Выберите JPG или PNG размером до 2 МиБ.')
      return
    }
    setBusy(true)
    const controller = request.current
    try {
      const response = await fetch(`/api/profile/${kind}`, {
        method: file ? 'PUT' : 'DELETE', body: file, signal: AbortSignal.any([controller.signal, AbortSignal.timeout(12_000)]),
      })
      if (!response.ok) {
        throw new Error(response.status === 400
          ? 'Выберите корректное изображение до 2400 пикселей по каждой стороне и до 4 мегапикселей.'
          : 'Не удалось сохранить изображение.')
      }
      if (controller.signal.aborted) return
      const updated = { ...profile, [kind]: Boolean(file) }
      setProfile(updated)
      onProfile(updated, kind === 'avatar')
      setRevision((value) => value + 1)
      setFeedback(file ? 'Изображение сохранено.' : 'Изображение удалено.')
    } catch (problem) {
      if (!controller.signal.aborted) {
        setFailed(true)
        setFeedback(problem instanceof Error ? problem.message : 'Не удалось изменить изображение.')
      }
    } finally {
      if (!controller.signal.aborted) setBusy(false)
    }
  }

  async function saveBio(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (busy || !profile) return
    setBusy(true)
    setFailed(false)
    setFeedback('')
    const controller = request.current
    try {
      await api('/profile', { method: 'PUT', body: JSON.stringify({ bio }), signal: controller.signal })
      if (controller.signal.aborted) return
      const updated = { ...profile, bio: bio.trim() }
      setProfile(updated)
      onProfile(updated, false)
      setEditing(false)
      setFeedback('Описание сохранено.')
    } catch (problem) {
      if (!controller.signal.aborted) { setFailed(true); setFeedback(errorText(problem)) }
    } finally {
      if (!controller.signal.aborted) setBusy(false)
    }
  }

  return <dialog className="profile-dialog" ref={dialog}
    onCancel={(event) => {
      if (event.target !== event.currentTarget) return
      event.preventDefault()
      if (!busy) onClose()
    }}
    onPointerDown={(event) => {
      const rect = event.currentTarget.getBoundingClientRect()
      backdropPress.current = event.target === event.currentTarget &&
        (event.clientX < rect.left || event.clientX > rect.right || event.clientY < rect.top || event.clientY > rect.bottom)
    }}
    onClick={(event) => {
      if (backdropPress.current && event.target === event.currentTarget && !busy) onClose()
      backdropPress.current = false
    }}
    aria-labelledby="profile-heading">
    <div className="profile-cover" data-custom={Boolean(profile?.cover)}>
      {profile?.cover && <img className="profile-cover-photo" src={`/api/profile/cover?v=${revision}`} alt="" />}
      <ShaderSurface variant="arc" />
      <div className="profile-cover-actions">
        {profile && <ImagePicker kind="cover" busy={busy} label="Загрузить фон" choose={(kind, file) => void changeImage(kind, file)}>
          <Icon name="image" size={17} /> {profile.cover ? 'Сменить фон' : 'Добавить фон'}
        </ImagePicker>}
        <button className="profile-close" aria-label="Закрыть профиль" type="button" disabled={busy} onClick={onClose}>
          <Icon name="close" size={20} />
        </button>
      </div>
    </div>

    <section className="profile-content">
      <div className="profile-avatar-block">
        <div className="profile-avatar">
          <AccountAvatar username={profile?.username} size={44} src={profile?.avatar ? `/api/profile/avatar?v=${revision}` : undefined} />
        </div>
        {profile && <ImagePicker kind="avatar" busy={busy} label="Загрузить аватар" choose={(kind, file) => void changeImage(kind, file)}>
          <Icon name="edit" size={17} />
        </ImagePicker>}
      </div>
      <h1 id="profile-heading">{profile?.username ?? 'Мой профиль'}</h1>
      {profile?.group && <p className="profile-group">{profile.group.course} курс · {profile.group.name}</p>}
      {!profile && !feedback && <p className="profile-state" role="status">Загружаем профиль…</p>}
      {profile && <>
        <div className="profile-about">
          {editing ? <form onSubmit={(event) => void saveBio(event)}>
            <label className="workspace-field">О себе
              <textarea autoFocus rows={3} maxLength={300} value={bio} onChange={(event) => setBio(event.target.value)} />
            </label>
            <div className="profile-form-actions">
              <button className="primary-button" type="submit" disabled={busy}>Сохранить</button>
              <button className="text-button" type="button" disabled={busy} onClick={() => setEditing(false)}>Отмена</button>
            </div>
          </form> : <>
            {profile.bio && <p>{profile.bio}</p>}
            <button className="text-button profile-edit" type="button" onClick={() => { setBio(profile.bio); setEditing(true) }}>
              <Icon name="edit" size={16} /> {profile.bio ? 'Изменить описание' : 'Добавить описание'}
            </button>
          </>}
        </div>
        {(profile.avatar || profile.cover) && <div className="profile-footer">
          {profile.avatar && <button className="text-button" type="button" disabled={busy} onClick={() => void changeImage('avatar')}>Удалить аватар</button>}
          {profile.cover && <button className="text-button" type="button" disabled={busy} onClick={() => void changeImage('cover')}>Удалить фон</button>}
        </div>}
      </>}
      {feedback && <p className={failed ? 'action-error' : 'profile-state'} role={failed ? 'alert' : 'status'}>{feedback}</p>}
    </section>
  </dialog>
}
