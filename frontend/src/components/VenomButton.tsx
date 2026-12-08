import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import type { MouseEvent } from 'react'
import type { VenomEngine } from './venom-engine'
import './VenomButton.css'

const staticNavigation = '(prefers-reduced-motion: reduce), (forced-colors: active)'

export function VenomNavigation<T extends string>({ items, active, suspended, onSelect }: {
  items: readonly (readonly [T, string])[]
  active: T
  suspended: boolean
  onSelect: (item: T) => void
}) {
  const [hover, setHover] = useState<T | null>(null)
  const [ready, setReady] = useState(false)
  const [reduced, setReduced] = useState(() => matchMedia(staticNavigation).matches)
  const animated = !reduced
  const canvas = useRef<HTMLCanvasElement>(null)
  const engine = useRef<VenomEngine | null>(null)
  const buttons = useRef(new Map<T, HTMLButtonElement>())
  const target = hover ?? active
  const selected = useRef(target)
  const paused = useRef(suspended)

  useEffect(() => {
    const motion = matchMedia(staticNavigation)
    const update = () => { setReady(false); setReduced(motion.matches) }
    motion.addEventListener('change', update)
    return () => motion.removeEventListener('change', update)
  }, [])

  useLayoutEffect(() => {
    selected.current = target
    const button = buttons.current.get(target)
    if (button) engine.current?.setTarget(button)
  }, [target])

  useLayoutEffect(() => {
    paused.current = suspended
    engine.current?.setSuspended(suspended)
  }, [suspended])

  useEffect(() => {
    const surface = canvas.current
    if (!surface || !animated) return
    let cancelled = false
    let renderer: VenomEngine | null = null

    void import('./venom-engine').then(({ VenomEngine: Renderer }) => {
      const button = buttons.current.get(selected.current)
      if (!button || cancelled) return
      renderer = Renderer.create(surface, button, {
        buttons: [...buttons.current.values()],
        captureRadius: 36, senseRadius: 126, maxTendrils: 5, holdRadius: 132,
        coarse: matchMedia('(pointer: coarse)').matches, debug: false,
        onReachEnd: () => setHover(null),
        onContextLost: () => {
          renderer?.destroy()
          renderer = null
          engine.current = null
          setReady(false)
        },
      })
      renderer?.setSuspended(paused.current)
      engine.current = renderer
      setReady(Boolean(renderer))
    }).catch(() => { if (!cancelled) setReady(false) })

    return () => {
      cancelled = true
      renderer?.destroy()
      engine.current = null
    }
  }, [animated])

  function choose(id: T, event: MouseEvent<HTMLButtonElement>) {
    if (id !== active && engine.current && animated) {
      engine.current.setTarget(event.currentTarget)
      engine.current.burst(event.detail ? event.clientX : undefined, event.detail ? event.clientY : undefined)
    }
    onSelect(id)
  }

  return <nav className="topnav venom-nav" aria-label="Основная навигация"
    onPointerLeave={() => { if (!engine.current) setHover(null) }}>
    {animated && <canvas ref={canvas} className="venom-canvas" data-ready={ready} aria-hidden="true" />}
    {items.map(([id, title]) => <button type="button" className="venom-button" key={id}
      ref={(button) => { if (button) buttons.current.set(id, button); else buttons.current.delete(id) }}
      data-ink={ready && animated} aria-current={active === id ? 'page' : undefined}
      onPointerEnter={(event) => { if (event.pointerType === 'mouse') setHover(id) }}
      onFocus={(event) => { if (event.currentTarget.matches(':focus-visible')) setHover(id) }}
      onBlur={(event) => { if (!event.currentTarget.parentElement?.contains(event.relatedTarget)) setHover(null) }}
      onClick={(event) => choose(id, event)}>
      <span>{title}</span>
    </button>)}
  </nav>
}
