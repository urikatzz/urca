import { useEffect, useState } from 'react'
import { explain, listFiles, readFile, searchFiles, type Entry } from './api'
import { Icon } from './Icon'
import { TextView } from './TextView'

/** Typing asks the Mac only after a short rest. */
const REST = 200

export function Explorer({ session }: { session: string }) {
  /** What is in each folder that was opened. The project itself has an empty path. */
  const [folders, setFolders] = useState<Record<string, Entry[]>>({})
  const [open, setOpen] = useState<ReadonlySet<string>>(new Set(['']))
  const [query, setQuery] = useState('')
  const [found, setFound] = useState<Entry[]>()
  const [file, setFile] = useState('')
  const [error, setError] = useState('')

  const load = async (path: string): Promise<void> => {
    try {
      const entries = await listFiles(session, path)
      setFolders((now) => ({ ...now, [path]: entries }))
    } catch (e) {
      // A folder that was deleted closes. Its parent shows that it is gone.
      if (path) setOpen((now) => new Set([...now].filter((p) => p !== path)))
      setError(explain(e))
    }
  }
  const refresh = (): void => {
    setError('')
    for (const path of open) void load(path)
  }
  useEffect(refresh, [])

  const wanted = query.trim()
  useEffect(() => {
    setFound(undefined)
    if (!wanted) return
    let current = true
    const timer = setTimeout(() => {
      searchFiles(session, wanted).then((all) => current && setFound(all), (e) => current && setError(explain(e)))
    }, REST)
    return () => {
      current = false
      clearTimeout(timer)
    }
  }, [session, wanted])

  const toggle = (path: string): void => {
    const next = new Set(open)
    if (!next.delete(path)) {
      next.add(path)
      void load(path)
    }
    setOpen(next)
  }

  if (file) return <TextView path={file} load={() => readFile(session, file)} onBack={() => setFile('')} />

  const rows = (path: string, depth: number) => (
    <ul>
      {folders[path]?.map((e) => (
        <li key={e.path}>
          <button
            className={e.ignored ? 'entry ignored' : 'entry'}
            style={{ paddingLeft: 8 + depth * 14 }}
            aria-expanded={e.folder ? open.has(e.path) : undefined}
            onClick={() => (e.folder ? toggle(e.path) : setFile(e.path))}
          >
            <span className="arrow">{e.folder && <Icon name="go" />}</span>
            <Icon name={e.folder ? 'folder' : 'file'} />
            <span>{e.name}</span>
          </button>
          {e.folder && open.has(e.path) && rows(e.path, depth + 1)}
        </li>
      ))}
    </ul>
  )

  return (
    <>
      <div className="panel-bar">
        <label className="search">
          <Icon name="search" />
          <input id="file-search" type="search" value={query} placeholder="Search files" aria-label="Search files" autoCapitalize="none" onChange={(e) => setQuery(e.target.value)} />
        </label>
        <button className="square" title="Refresh" aria-label="Refresh" onClick={refresh}><Icon name="refresh" /></button>
      </div>
      {error && <p className="notice error" role="alert">{error}</p>}
      <div className="panel-list">
        {!wanted && (folders[''] ? rows('', 0) : !error && <p className="hint">Loading…</p>)}
        {folders['']?.length === 0 && !wanted && <p className="hint">This folder is empty.</p>}
        {wanted && !found && !error && <p className="hint">Searching…</p>}
        {wanted && found?.length === 0 && <p className="hint">No file has that name.</p>}
        {wanted && (
          <ul>
            {found?.map((e) => (
              <li key={e.path}><button className="entry" onClick={() => setFile(e.path)}><Icon name="file" /><FileName path={e.path} /></button></li>
            ))}
          </ul>
        )}
      </div>
    </>
  )
}

/** The name of a file, and then its folder in a softer colour. */
export function FileName({ path }: { path: string }) {
  const at = path.lastIndexOf('/')
  return <span title={path}>{path.slice(at + 1)}{at > 0 && <small>{path.slice(0, at)}</small>}</span>
}
