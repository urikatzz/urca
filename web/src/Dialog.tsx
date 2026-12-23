import { useEffect, useId, useRef, type ReactNode } from 'react'
import { Icon } from './Icon'

type Props = { title: string; className?: string; children: ReactNode; onClose(): void }

/** A panel over the page. On a phone it comes up from the bottom. */
export function Dialog({ title, className, children, onClose }: Props) {
  const dialog = useRef<HTMLDialogElement>(null)
  const id = useId()
  useEffect(() => {
    dialog.current?.showModal()
  }, [])
  return (
    <dialog
      ref={dialog}
      className={className}
      aria-labelledby={id}
      onClose={onClose}
      // Only the area around the panel is the dialog itself.
      onClick={(e) => e.target === dialog.current && dialog.current.close()}
    >
      <div className="sheet">
        <header>
          <h2 id={id}>{title}</h2>
          <button className="square" aria-label="Close" onClick={() => dialog.current?.close()}><Icon name="close" /></button>
        </header>
        {children}
      </div>
    </dialog>
  )
}
