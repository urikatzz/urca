import { useState } from 'react'
import { folderName, type Place, type Session, type State } from './api'
import { NewSession } from './NewSession'
import { SessionLabel } from './SessionLabel'

const SEARCH_FROM = 10

type Group = { name: string; path: string; listed: boolean; sessions: Session[] }

/** Projects with sessions come first. The rest are in alphabetical order, so they stay put. */
function group({ projects, sessions }: State): Group[] {
  const groups = new Map<string, Group>()
  for (const p of projects) groups.set(p.path, { ...p, listed: true, sessions: [] })
  for (const s of sessions) {
    // A project can be taken off the list while its sessions still run.
    if (!groups.has(s.project)) groups.set(s.project, { name: folderName(s.project), path: s.project, listed: false, sessions: [] })
    groups.get(s.project)!.sessions.push(s)
  }
  return [...groups.values()].sort(
    (a, b) => Number(b.sessions.length > 0) - Number(a.sessions.length > 0) || a.name.localeCompare(b.name),
  )
}

type Props = {
  state: State
  shown: string[]
  onOpen(session: string): void
  onLaunch(harness: string, project: string, place: Place): Promise<void>
  onRemove(project: string): void
  onRemoveWorktree(path: string): void
}

export function ProjectList({ state, shown, onOpen, onLaunch, onRemove, onRemoveWorktree }: Props) {
  const [search, setSearch] = useState('')
  const [expanded, setExpanded] = useState('')
  const groups = group(state)
  const matches = groups.filter((g) => g.name.toLowerCase().includes(search.trim().toLowerCase()))
  const harnessName = (id: string): string => state.harnesses.find((h) => h.id === id)?.name ?? id

  return (
    <>
      {groups.length >= SEARCH_FROM && (
        <input id="project-search" type="search" value={search} placeholder="Search projects" aria-label="Search projects" onChange={(e) => setSearch(e.target.value)} />
      )}
      {groups.length === 0 && <p className="hint">No projects yet. Tap Add project to pick a folder on your Mac.</p>}
      {groups.length > 0 && matches.length === 0 && <p className="hint">No project has that name.</p>}
      <ul className="projects">
        {matches.map((g) => (
          <li key={g.path}>
            <button className="project" aria-expanded={expanded === g.path} aria-label={`New session in ${g.name}`} onClick={() => setExpanded(expanded === g.path ? '' : g.path)}>
              <strong>{g.name}</strong>
              <span aria-hidden="true">{expanded === g.path ? '×' : '+'}</span>
            </button>
            {expanded === g.path && (
              <NewSession
                state={state}
                project={g.path}
                onRemoveWorktree={onRemoveWorktree}
                onLaunch={async (harness, place) => {
                  await onLaunch(harness, g.path, place)
                  setExpanded('')
                }}
                onRemove={g.listed ? () => confirm(`Take ${g.name} off the list? The folder stays on your Mac.`) && onRemove(g.path) : undefined}
              />
            )}
            {g.sessions.length > 0 && (
              <ul className="sessions">
                {g.sessions.map((s) => (
                  <li key={s.name}>
                    <button aria-current={shown.includes(s.name)} onClick={() => onOpen(s.name)}>
                      <SessionLabel session={s} harnessName={harnessName(s.harness)} />
                      <time>{new Date(s.startedAt).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}</time>
                    </button>
                  </li>
                ))}
              </ul>
            )}
          </li>
        ))}
      </ul>
    </>
  )
}
