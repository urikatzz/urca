import { useEffect } from 'react'
import type { Sizes, Tab } from './sizes'

const KEYS: Record<string, Tab> = { KeyE: 'explorer', KeyG: 'source' }

/** ⌘⇧E and ⌘⇧G open a tab of the side panel, or close the panel when it is shown already. */
export function usePanelKeys({ tab, panelOpen }: Sizes, change: (next: Partial<Sizes>) => void, enabled: boolean): void {
  useEffect(() => {
    if (!enabled) return
    const onKey = (e: KeyboardEvent): void => {
      const wanted = KEYS[e.code]
      if (!wanted || !e.metaKey || !e.shiftKey || e.altKey || e.ctrlKey) return
      e.preventDefault()
      e.stopPropagation()
      change({ tab: wanted, panelOpen: !(panelOpen && tab === wanted) })
    }
    // Before the terminal, which would type the key.
    window.addEventListener('keydown', onKey, { capture: true })
    return () => window.removeEventListener('keydown', onKey, { capture: true })
  }, [tab, panelOpen, change, enabled])
}
