import { useCallback, useEffect, useRef, useState } from 'react'
import { addProject, folderName, listFolders, type Listing } from './api'

const LAST_FOLDER = 'urca-last-folder'

type Props = { listed: string[]; onAdded(): void; onClose(): void }

/** Looks through the folders on the Mac to add one as a project. */
export function AddProject({ listed, onAdded, onClose }: Props) {
  const dialog = useRef<HTMLDialogElement>(null)
  const [listing, setListing] = useState<Listing>()
  const [newName, setNewName] = useState('')
  const [error, setError] = useState('')

  const go = useCallback(async (path: string): Promise<void> => {
    try {
      const next = await listFolders(path)
      setListing(next)
      setError('')
      localStorage.setItem(LAST_FOLDER, next.path)
    } catch (e) {
      setError((e as Error).message)
      // The folder from last time may be gone.
      if (path && path === localStorage.getItem(LAST_FOLDER)) {
        localStorage.removeItem(LAST_FOLDER)
        void go('')
      }
    }
  }, [])

  useEffect(() => {
    dialog.current?.showModal()
    void go(localStorage.getItem(LAST_FOLDER) ?? '')
  }, [go])

  const add = async (path: string, name = ''): Promise<void> => {
    try {
      await addProject(path, name)
      setNewName('')
      setError('')
      onAdded()
      if (name) await go(path)
    } catch (e) {
      setError((e as Error).message)
    }
  }

  const here = listing && folderName(listing.path)
  return (
    <dialog ref={dialog} onClose={onClose} aria-labelledby="add-title">
      <header>
        <h2 id="add-title">Add project</h2>
        <button className="quiet" onClick={() => dialog.current?.close()}>Done</button>
      </header>
      {error && <p className="notice error" role="alert">{error}</p>}
      {!listing && !error && <p className="hint">Reading folders…</p>}
      {listing && (
        <>
          <div className="place">
            <button disabled={!listing.parent} onClick={() => void go(listing.parent)} aria-label="Go up one folder">↑</button>
            <strong>{here}</strong>
          </div>
          <ul className="folders">
            {listing.folders.map((f) => (
              <li key={f.path}>
                <button className="folder" onClick={() => void go(f.path)}>
                  {f.name}{f.git && <small>git</small>}
                </button>
                {listed.includes(f.path)
                  ? <span className="added">Added</span>
                  : <button className="primary" aria-label={`Add ${f.name}`} onClick={() => void add(f.path)}>Add</button>}
              </li>
            ))}
            {listing.folders.length === 0 && <li className="hint">There are no folders in {here}.</li>}
          </ul>
          <form onSubmit={(e) => { e.preventDefault(); void add(listing.path, newName) }}>
            <input id="new-folder" value={newName} placeholder={`New folder in ${here}`} aria-label={`New folder in ${here}`} onChange={(e) => setNewName(e.target.value)} />
            <button type="submit" disabled={!newName.trim()}>Create</button>
          </form>
        </>
      )}
    </dialog>
  )
}
