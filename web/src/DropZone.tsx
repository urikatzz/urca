import { useState, type DragEvent } from 'react'
import { nearest, type Layout, type Side } from './layout'

const EDGES: readonly Side[] = ['left', 'right', 'top', 'bottom']
/** The height of the tabs. A drop there joins them instead of splitting the pane. */
const TABS = 56

type Props = {
  /** The layout after a drop on a side, if that is possible. */
  result(side: Side): Layout | undefined
  onDrop(layout: Layout): void
}

/** Covers a pane while a tab is dragged, and shows where it would go. */
export function DropZone({ result, onDrop }: Props) {
  const [side, setSide] = useState<Side>()
  const sideAt = (e: DragEvent): Side => {
    const box = e.currentTarget.getBoundingClientRect()
    const y = e.clientY - box.top
    if (y < TABS) return 'onto'
    const possible = EDGES.filter((edge) => result(edge))
    return nearest((e.clientX - box.left) / box.width, (y - TABS) / (box.height - TABS), possible) ?? 'onto'
  }
  return (
    <div
      className="drop"
      onDragOver={(e) => {
        e.preventDefault()
        e.dataTransfer.dropEffect = 'move'
        setSide(sideAt(e))
      }}
      onDragLeave={() => setSide(undefined)}
      onDrop={(e) => {
        e.preventDefault()
        const layout = result(sideAt(e))
        if (layout) onDrop(layout)
      }}
    >
      {side && <i className={side} />}
    </div>
  )
}
