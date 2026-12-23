import type { CSSProperties, PointerEvent } from 'react'
import { clamp, type Limits } from './sizes'

type Props = {
  label: string
  /** The direction in which it moves. */
  axis: 'x' | 'y'
  value: number
  limits: Limits
  /** What an arrow key adds. Negative when moving right makes the area smaller. */
  step: number
  style: CSSProperties
  /** Turns a place on the screen into a value. box is the element around this one. */
  measure(pointer: { clientX: number; clientY: number }, box: DOMRect): number
  onChange(value: number): void
  onReset(): void
}

/** A border that can be dragged, or moved with the arrow keys. A double click puts it back. */
export function Resizer({ label, axis, value, limits, step, style, measure, onChange, onReset }: Props) {
  const drag = (e: PointerEvent<HTMLDivElement>): void => {
    if (!e.currentTarget.hasPointerCapture(e.pointerId)) return
    onChange(clamp(measure(e, e.currentTarget.parentElement!.getBoundingClientRect()), limits))
  }
  const [less, more] = axis === 'x' ? ['ArrowLeft', 'ArrowRight'] : ['ArrowUp', 'ArrowDown']
  const percent = Math.round(((value - limits[0]) / (limits[1] - limits[0])) * 100)
  return (
    <div
      className={`resizer ${axis}`}
      role="separator"
      tabIndex={0}
      aria-label={label}
      aria-orientation={axis === 'x' ? 'vertical' : 'horizontal'}
      aria-valuenow={percent}
      style={style}
      onPointerDown={(e) => { e.preventDefault(); e.currentTarget.setPointerCapture(e.pointerId) }}
      onPointerMove={drag}
      onDoubleClick={onReset}
      onKeyDown={(e) => {
        if (e.key !== less && e.key !== more) return
        e.preventDefault()
        onChange(clamp(value + (e.key === more ? step : -step), limits))
      }}
    />
  )
}
