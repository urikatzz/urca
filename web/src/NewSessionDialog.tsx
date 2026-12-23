import { useEffect, useRef, type ComponentProps } from 'react'
import { folderName } from './api'
import { NewSession } from './NewSession'

type Props = ComponentProps<typeof NewSession> & { onClose(): void }

/** Starts another session from the tab bar. */
export function NewSessionDialog({ onClose, onLaunch, ...rest }: Props) {
  const dialog = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    dialog.current?.showModal()
  }, [])
  return (
    <dialog ref={dialog} className="small" onClose={onClose} aria-labelledby="new-title">
      <header>
        <h2 id="new-title">New session in {folderName(rest.project)}</h2>
        <button className="quiet" onClick={() => dialog.current?.close()}>Cancel</button>
      </header>
      <NewSession
        {...rest}
        onLaunch={async (harness, place) => {
          await onLaunch(harness, place)
          onClose()
        }}
      />
    </dialog>
  )
}
