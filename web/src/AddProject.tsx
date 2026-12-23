import { useCallback, useEffect, useRef, useState } from 'react'
import { addProject, folderName, listFolders, type Folder, type Listing } from './api'
import { Dialog } from './Dialog'
import { Icon } from './Icon'

const LAST_FOLDER = 'urca-last-folder'

/** The folders from the home folder down to this one. */
function trail({ path, root }: Listing): { name: string; path: string }[] {
  const names = path.slice(root.length).split('/').filter(Boolean)
  return [{ name: 'Home', path: root }, ...names.map((name, i) => ({ name, path: [root, ...names.slice(0, i + 1)].join('/') }))]
}

type Props = {
  listed: string[]
  onAdded(): Promise<void>
  /** Goes on to pick an agent for a project. */
  onStart(project: string): void
  onClose(): void
}

/** Looks through the folders on the Mac to add one as a project. */
export function AddProject({ listed, onAdded, onStart, onClose }: Props) {
  const crumbs = useRef<HTMLElement>(null)
  const [listing, setListing] = useState<Listing>()
  const [filter, setFilter] = useState('')
  const [newName, setNewName] = useState<string>()
  const [error, setError] = useState('')

  const go = useCallback(async (path: string): Promise<void> => {
    try {
      const next = await listFolders(path)
      setListing(next)
      setFilter('')
      setNewName(undefined)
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

  useEffect(() => void go(localStorage.getItem(LAST_FOLDER) ?? ''), [go])
  // The end of a long path is the part that matters.
  useEffect(() => {
    crumbs.current?.scrollTo({ left: crumbs.current.scrollWidth })
  }, [listing])

  const add = async (path: string, name = ''): Promise<void> => {
    try {
      const added = await addProject(path, name)
      setError('')
      await onAdded()
      if (name) onStart(added)
    } catch (e) {
      setError((e as Error).message)
    }
  }

  if (!listing) return <Dialog title="Add project" className="tall" onClose={onClose}><p className="hint">{error || 'Reading folders…'}</p></Dialog>

  const isPath = /^[~/]/.test(filter)
  const wanted = filter.trim().toLowerCase()
  const folders = listing.folders.filter((f) => isPath || f.name.toLowerCase().includes(wanted))
  const here = listing.path === listing.root ? 'Home' : folderName(listing.path)
  const action = (path: string, name: string) =>
    listed.includes(path)
      ? <button className="added" onClick={() => onStart(path)} aria-label={`Open ${name}`}><Icon name="check" />Open</button>
      : <button className="pill" onClick={() => void add(path)} aria-label={`Add ${name}`}>Add</button>
  const rows = (title: string, some: Folder[]) => some.length > 0 && (
    <section>
      <h3>{title}</h3>
      <ul>
        {some.map((f) => (
          <li key={f.path}>
            <button className="folder" onClick={() => void go(f.path)}>
              <span className={f.git ? 'tile git' : 'tile'}><Icon name={f.git ? 'branch' : 'folder'} /></span>
              <b>{f.name}</b>
              <Icon name="go" />
            </button>
            {action(f.path, f.name)}
          </li>
        ))}
      </ul>
    </section>
  )

  return (
    <Dialog title="Add project" className="tall" onClose={onClose}>
      <nav ref={crumbs} className="crumbs" aria-label="Path">
        {trail(listing).map((c, i, all) => (
          <button key={c.path} aria-current={i === all.length - 1 ? 'location' : undefined} onClick={() => void go(c.path)}>
            {i === 0 && <Icon name="home" />}{c.name}
          </button>
        ))}
      </nav>
      <form
        className="search"
        onSubmit={(e) => {
          e.preventDefault()
          if (isPath) void go(filter.trim().replace(/^~/, listing.root))
          else if (folders.length === 1) void go(folders[0]!.path)
        }}
      >
        <Icon name="search" />
        <input id="folder-filter" value={filter} autoCapitalize="none" autoCorrect="off" spellCheck={false} placeholder={`Search in ${here}, or paste a path`} aria-label={`Search in ${here}, or paste a path`} onChange={(e) => setFilter(e.target.value)} />
        {isPath && <button className="pill" type="submit">Go</button>}
      </form>
      {error && <p className="notice error" role="alert">{error}</p>}
      <div className="folders">
        {rows('Git projects', folders.filter((f) => f.git))}
        {rows('Folders', folders.filter((f) => !f.git))}
        {folders.length === 0 && <p className="hint">{wanted ? 'No folder has that name.' : `There are no folders in ${here}.`}</p>}
      </div>
      <footer>
        {newName === undefined ? (
          <>
            <button onClick={() => setNewName('')}><Icon name="add" />New folder</button>
            {listing.path !== listing.root && (listed.includes(listing.path)
              ? <button onClick={() => onStart(listing.path)}>Open {here}</button>
              : <button className="primary" onClick={() => void add(listing.path)}>Add {here}</button>)}
          </>
        ) : (
          <form onSubmit={(e) => { e.preventDefault(); void add(listing.path, newName) }}>
            <input id="new-folder" autoFocus value={newName} placeholder={`New project folder in ${here}`} aria-label={`New project folder in ${here}`} onChange={(e) => setNewName(e.target.value)} />
            <button type="button" className="square" aria-label="Cancel" onClick={() => setNewName(undefined)}><Icon name="close" /></button>
            <button type="submit" className="primary" disabled={!newName.trim()}>Create</button>
          </form>
        )}
      </footer>
    </Dialog>
  )
}
