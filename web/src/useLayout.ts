import { useCallback, useEffect, useState } from 'react'
import { fromHash, NOTHING, toHash, type Layout } from './layout'

/** Keeps the layout and the address the same. */
export function useLayout(): [Layout, (change: (now: Layout) => Layout) => void] {
  const [layout, setLayout] = useState(() => fromHash(location.hash))

  useEffect(() => {
    const onHash = (): void => setLayout((now) => (toHash(now) === location.hash ? now : fromHash(location.hash)))
    // Fires for the back button and for an address typed by hand.
    window.addEventListener('popstate', onHash)
    return () => window.removeEventListener('popstate', onHash)
  }, [])

  const change = useCallback((next: (now: Layout) => Layout): void => {
    setLayout((now) => next(now))
  }, [])

  useEffect(() => {
    const hash = toHash(layout)
    // Setting location.hash would report the change back later, when the layout
    // may already be newer. pushState reports nothing.
    if (hash === location.hash) return
    // Switching tabs adds no history, so the phone's back button leads to the list.
    const switching = hash !== '' && fromHash(location.hash) !== NOTHING
    history[switching ? 'replaceState' : 'pushState'](null, '', hash || location.pathname)
  }, [layout])

  return [layout, change]
}
