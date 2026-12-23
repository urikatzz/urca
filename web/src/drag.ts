import { useEffect, useState, type DragEvent } from 'react'

/** Makes an element drag a session. Without a listener it stays as it was. */
export const draggable = (session: string, onDrag?: (session: string) => void) =>
  onDrag && {
    draggable: true,
    onDragStart: (e: DragEvent): void => {
      e.dataTransfer.effectAllowed = 'move'
      // Its own type, so that no text box takes the name as text.
      e.dataTransfer.setData('application/x-urca-session', session)
      // Chrome ends a drag when the page changes under the pointer right at its start.
      setTimeout(() => onDrag(session))
    },
  }

/** The session being dragged, or an empty name. */
export function useDrag(): [string, (session: string) => void] {
  const [dragged, setDragged] = useState('')
  useEffect(() => {
    if (!dragged) return
    const end = (): void => setDragged('')
    // There is no dragend when the tab went away meanwhile. The pointer only moves
    // again after the drag, so that ends it too.
    window.addEventListener('dragend', end)
    window.addEventListener('pointermove', end)
    return () => {
      window.removeEventListener('dragend', end)
      window.removeEventListener('pointermove', end)
    }
  }, [dragged])
  return [dragged, setDragged]
}
