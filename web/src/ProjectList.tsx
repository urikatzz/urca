import { useState } from 'react'
import { folderName, type Session, type State } from './api'
import { draggable } from './drag'
import { Icon } from './Icon'
import { SessionLabel } from './SessionLabel'

const SEARCH_FROM = 10

type Group = { name: string; path: string; sessions: Session[] }

/** All projects in alphabetical order, so they stay put. */
function group({ projects, sessions }: State): Group[] {
  const groups = new Map<string, Group>()
  for (const p of projects) groups.set(p.path, { ...p, sessions: [] })
  for (const s of sessions) {
    // A project can be taken off the list while its sessions still run.
    if (!groups.has(s.project)) groups.set(s.project, { name: folderName(s.project), path: s.project, sessions: [] })
    groups.get(s.project)!.sessions.push(s)
  }
  return [...groups.values()].sort((a, b) => a.name.localeCompare(b.name))
}

type Props = {
  state: State
  shown: string[]
  onOpen(session: string): void
  /** Only given on a wide screen. */
  onDrag?(session: string): void
  onStart(project: string): void
}

export function ProjectList({ state, shown, onOpen, onDrag, onStart }: Props) {
  const [search, setSearch] = useState('')
  const groups = group(state)
  const matches = groups.filter((g) => g.name.toLowerCase().includes(search.trim().toLowerCase()))
  const active = matches.filter((g) => g.sessions.length > 0)
  const rest = matches.filter((g) => g.sessions.length === 0)
  const harnessName = (id: string): string => state.harnesses.find((h) => h.id === id)?.name ?? id

  return (
    <>
      {groups.length >= SEARCH_FROM && (
        <label className="search">
          <Icon name="search" />
          <input id="project-search" type="search" value={search} placeholder="Search projects" aria-label="Search projects" onChange={(e) => setSearch(e.target.value)} />
        </label>
      )}
      {groups.length === 0 && <p className="hint">No projects yet. {state.atMac ? 'Choose Add project to pick a folder.' : 'Open Urca on your Mac to add one.'}</p>}
      {groups.length > 0 && matches.length === 0 && <p className="hint">No project has that name.</p>}
      {active.length > 0 && (
        <section>
          <h2>Open</h2>
          {active.map((g) => (
            <div key={g.path} className="group">
              <div className="project">
                <strong>{g.name}</strong>
                <button className="square" aria-label={`New session in ${g.name}`} onClick={() => onStart(g.path)}><Icon name="add" /></button>
              </div>
              <ul className="sessions">
                {g.sessions.map((s) => (
                  <li key={s.name} {...draggable(s.name, onDrag)}>
                    <button aria-current={shown.includes(s.name)} onClick={() => onOpen(s.name)}>
                      <SessionLabel session={s} harnessName={harnessName(s.harness)} />
                      <time>{new Date(s.startedAt).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}</time>
                    </button>
                  </li>
                ))}
              </ul>
            </div>
          ))}
        </section>
      )}
      {rest.length > 0 && (
        <section>
          <h2>Projects</h2>
          <ul>
            {rest.map((g) => (
              <li key={g.path}>
                <button className="project" aria-label={`New session in ${g.name}`} onClick={() => onStart(g.path)}>
                  <Icon name="folder" /><strong>{g.name}</strong><Icon name="add" />
                </button>
              </li>
            ))}
          </ul>
        </section>
      )}
    </>
  )
}
