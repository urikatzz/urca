import { useSyncExternalStore } from 'react'

const query = matchMedia('(min-width: 900px)')
const subscribe = (changed: () => void): (() => void) => {
  query.addEventListener('change', changed)
  return () => query.removeEventListener('change', changed)
}

/** True when there is room for the sidebar and several terminals. */
export const useWide = (): boolean => useSyncExternalStore(subscribe, () => query.matches)
