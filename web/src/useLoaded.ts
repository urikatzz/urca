import { useCallback, useEffect, useRef, useState } from 'react'
import { explain } from './api'

export type Loaded<T> = {
  data?: T
  error: string
  reload(): void
  /** Shows newer data. An answer that is still on its way is then dropped. */
  replace(data: T): void
}

/** Loads something now, and again every so many milliseconds while the page is visible. */
export function useLoaded<T>(load: () => Promise<T>, every?: number): Loaded<T> {
  const [data, setData] = useState<T>()
  const [error, setError] = useState('')
  const latest = useRef(load)
  latest.current = load
  const turn = useRef(0)

  const reload = useCallback((): void => {
    const mine = ++turn.current
    latest.current().then(
      (next) => { if (mine === turn.current) { setData(next); setError('') } },
      (e) => { if (mine === turn.current) setError(explain(e)) },
    )
  }, [])
  const replace = useCallback((next: T): void => {
    turn.current++
    setData(next)
    setError('')
  }, [])

  useEffect(() => {
    reload()
    const whenVisible = (): void => void (document.visibilityState === 'visible' && reload())
    const timer = every ? setInterval(whenVisible, every) : undefined
    if (every) document.addEventListener('visibilitychange', whenVisible)
    return () => {
      turn.current++
      clearInterval(timer)
      document.removeEventListener('visibilitychange', whenVisible)
    }
  }, [every, reload])

  return { data, error, reload, replace }
}
