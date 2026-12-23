import { useEffect, useRef } from 'react'
import type { Suggestion } from './suggest'

type Props = { id: string; items: Suggestion[]; selected: number; loading: boolean; onChoose(item: Suggestion): void }

/** The list above the message box. The keyboard focus stays in the box. */
export function Suggestions({ id, items, selected, loading, onChoose }: Props) {
  const active = useRef<HTMLLIElement>(null)
  useEffect(() => {
    void active.current?.scrollIntoView({ block: 'nearest' })
  }, [selected, items])
  if (loading) return <p className="suggestions hint" role="status">Reading commands…</p>
  return (
    <ul id={id} className="suggestions" role="listbox" aria-label="Commands">
      {items.map((item, i) => (
        <li
          key={item.text}
          id={`${id}-${i}`}
          ref={i === selected ? active : undefined}
          role="option"
          aria-selected={i === selected}
          // Keep the focus, so that the phone keyboard stays open.
          onMouseDown={(e) => e.preventDefault()}
          onClick={() => onChoose(item)}
        >
          <span><b>{item.label}</b>{item.hint && <i>{item.hint}</i>}</span>
          {item.description && <small>{item.description}</small>}
        </li>
      ))}
    </ul>
  )
}
