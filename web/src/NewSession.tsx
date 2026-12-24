import { useState } from 'react'
import { folderName, type Place, type State } from './api'
import { Badge } from './Badge'
import { Dialog } from './Dialog'
import { Icon } from './Icon'
import { ProjectContext } from './ProjectContext'

const IN_PROJECT = ''
const IN_NEW = 'new'

type Props = {
  state: State
  project: string
  onLaunch(harness: string, place: Place): Promise<void>
  onRemoveWorktree(path: string): void
  onRemoveProject(): void
  onClose(): void
}

/** Picks where to work, then an agent to start there. */
export function NewSession({ state, project, onLaunch, onRemoveWorktree, onRemoveProject, onClose }: Props) {
  const [choice, setChoice] = useState(IN_PROJECT)
  const [busy, setBusy] = useState('')
  const [inContext, setInContext] = useState(false)
  const listed = state.projects.find((p) => p.path === project)
  const worktrees = state.worktrees.filter((w) => w.project === project)
  const existing = worktrees.find((w) => w.path === choice)
  // The chosen worktree may have been removed since.
  const place = choice === IN_NEW || existing ? choice : IN_PROJECT
  const places = [
    { value: IN_PROJECT, label: 'Project folder' },
    ...(listed?.git ? [{ value: IN_NEW, label: 'New worktree' }] : []),
    ...worktrees.map((w) => ({ value: w.path, label: `⑂ ${w.name}` })),
  ]

  const start = async (harness: string): Promise<void> => {
    setBusy(harness)
    await onLaunch(harness, place === IN_NEW ? { newWorktree: true } : { worktree: place })
    onClose()
  }

  if (inContext) {
    return (
      <Dialog title={`${folderName(project)} context`} onClose={onClose}>
        <button className="quiet to-list" onClick={() => setInContext(false)}><Icon name="back" />Back</button>
        <ProjectContext project={project} />
      </Dialog>
    )
  }

  return (
    <Dialog title={folderName(project)} onClose={onClose}>
      {places.length > 1 && (
        <fieldset className="places" disabled={busy !== ''}>
          <legend>Work in</legend>
          {places.map((p) => (
            <label key={p.value}>
              <input type="radio" name="place" value={p.value} checked={place === p.value} onChange={() => setChoice(p.value)} />
              {p.label}
            </label>
          ))}
        </fieldset>
      )}
      {place === IN_NEW && <p className="hint">A separate copy on its own branch, made from the last commit. Changes you have not committed are not in it.</p>}
      {!state.harnesses.some((h) => h.id !== 'terminal') && (
        <p className="hint">No coding agents found on this Mac. Install one, such as Claude Code or Codex, and it will show up here. If it does not, run <code>urca autostart on</code> on your Mac.</p>
      )}
      <ul className="agents">
        {state.harnesses.map((h) => (
          <li key={h.id}>
            <button disabled={busy !== ''} onClick={() => void start(h.id)}>
              <Badge harness={h.id} name={h.name} />
              {busy === h.id ? 'Starting…' : h.name}
            </button>
          </li>
        ))}
      </ul>
      {listed && <button className="project to-context" onClick={() => setInContext(true)}><Icon name="files" /><strong>Project context</strong><Icon name="go" /></button>}
      {existing ? (
        <button className="quiet" onClick={() => confirm(`Delete the worktree ${existing.name}? Files that git ignores, such as builds, are deleted with it.`) && onRemoveWorktree(existing.path)}>
          Delete worktree {existing.name}
        </button>
      ) : listed && (
        <button className="quiet" onClick={() => confirm(`Take ${listed.name} off the list? The folder stays on your Mac.`) && onRemoveProject()}>
          Take off the list
        </button>
      )}
    </Dialog>
  )
}
