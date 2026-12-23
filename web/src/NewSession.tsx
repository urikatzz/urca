import { useState } from 'react'
import type { Place, State } from './api'

const IN_PROJECT = ''
const IN_NEW = 'new'

type Props = {
  state: State
  project: string
  onLaunch(harness: string, place: Place): Promise<void>
  onRemoveWorktree(path: string): void
  /** Only given when the project is on the list. */
  onRemove?(): void
}

/** Picks where to work, then an agent to start there. */
export function NewSession({ state, project, onLaunch, onRemoveWorktree, onRemove }: Props) {
  const [choice, setChoice] = useState(IN_PROJECT)
  const [busy, setBusy] = useState('')
  const git = state.projects.some((p) => p.path === project && p.git)
  const worktrees = state.worktrees.filter((w) => w.project === project)
  const existing = worktrees.find((w) => w.path === choice)
  // The chosen worktree may have been removed since.
  const place = choice === IN_NEW || existing ? choice : IN_PROJECT

  const start = async (harness: string): Promise<void> => {
    setBusy(harness)
    await onLaunch(harness, place === IN_NEW ? { newWorktree: true } : { worktree: place })
    setBusy('')
  }

  return (
    <div className="new-session">
      {(git || worktrees.length > 0) && (
        <label className="wide">
          Work in
          <select value={place} disabled={busy !== ''} onChange={(e) => setChoice(e.target.value)}>
            <option value={IN_PROJECT}>Project folder</option>
            {git && <option value={IN_NEW}>New worktree</option>}
            {worktrees.map((w) => <option key={w.path} value={w.path}>Worktree {w.name}</option>)}
          </select>
        </label>
      )}
      {place === IN_NEW && <p className="hint wide">A separate copy on its own branch, made from the last commit. Changes you have not committed are not in it.</p>}
      {state.harnesses.map((h) => (
        <button key={h.id} className={h.id === 'terminal' ? 'plain wide' : 'primary'} disabled={busy !== ''} onClick={() => void start(h.id)}>
          {busy === h.id ? 'Starting…' : h.name}
        </button>
      ))}
      {existing && (
        <button className="quiet wide" onClick={() => confirm(`Delete the worktree ${existing.name}? Files that git ignores, such as builds, are deleted with it.`) && onRemoveWorktree(existing.path)}>
          Delete worktree {existing.name}
        </button>
      )}
      {onRemove && !existing && <button className="quiet wide" onClick={onRemove}>Take off the list</button>}
    </div>
  )
}
