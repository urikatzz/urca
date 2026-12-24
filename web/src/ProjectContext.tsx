import { useEffect, useRef, useState, type ChangeEvent } from 'react'
import { addReference, explain, loadContext, removeReference, saveInstructions, type Context } from './api'
import { fileSize } from './fileSize'
import { Icon } from './Icon'
import { useLoaded } from './useLoaded'

/** How long the owner has to stop typing before the text is saved. */
const PAUSE = 800

/** What every agent of a project is told when it starts. */
export function ProjectContext({ project }: { project: string }) {
  const { data, error, reload } = useLoaded(() => loadContext(project))
  if (!data) return error ? <p className="notice error" role="alert">{error}</p> : <p className="hint">Loading…</p>
  return (
    <>
      <p className="hint">Every agent you start in this project gets this, also in worktrees and on a schedule. Agents that are already running do not.</p>
      <Instructions project={project} saved={data.instructions} />
      <References project={project} files={data.files} reload={reload} />
      {error && <p className="notice error" role="alert">{error}</p>}
    </>
  )
}

/** Saves by itself, because a tap next to the panel closes it. */
function Instructions({ project, saved }: { project: string; saved: string }) {
  const [text, setText] = useState(saved)
  const [status, setStatus] = useState('')
  const [problem, setProblem] = useState('')
  const latest = useRef(saved)
  /** What the Mac has or is being sent, if that is known. */
  const sent = useRef<string | undefined>(saved)
  /** Saves go one after another, so that an older text never comes last. */
  const queue = useRef(Promise.resolve())

  const save = useRef(() => {
    const next = latest.current
    if (next === sent.current) return
    sent.current = next
    queue.current = queue.current.then(() => saveInstructions(project, next)).then(
      () => { setProblem(''); if (latest.current === next) setStatus('Saved') },
      (e) => { sent.current = undefined; setStatus('Not saved'); setProblem(explain(e)) },
    )
  })
  useEffect(() => {
    if (text === sent.current) return
    const timer = setTimeout(save.current, PAUSE)
    return () => clearTimeout(timer)
  }, [text])
  useEffect(() => () => save.current(), [])

  return (
    <label className="instructions">
      <h3>Instructions{status && <small role="status">{status}</small>}</h3>
      <textarea
        value={text}
        placeholder="What the project is about, how you like things done, what to stay away from"
        onChange={(e) => { latest.current = e.target.value; setText(e.target.value); setStatus(e.target.value === sent.current ? '' : 'Saving…') }}
        onBlur={save.current}
      />
      {problem && <p className="notice error" role="alert">{problem}</p>}
    </label>
  )
}

type ReferencesProps = { project: string; files: Context['files']; reload(): void }

function References({ project, files, reload }: ReferencesProps) {
  const picker = useRef<HTMLInputElement>(null)
  const [busy, setBusy] = useState('')
  const [problem, setProblem] = useState('')

  const attempt = async (doing: string, action: () => Promise<void>): Promise<void> => {
    setBusy(doing)
    setProblem('')
    try {
      await action()
    } catch (e) {
      setProblem(explain(e))
    }
    setBusy('')
    reload()
  }
  const add = (e: ChangeEvent<HTMLInputElement>): void => {
    const chosen = [...(e.target.files ?? [])]
    e.target.value = '' // So that the same file can be chosen again.
    const again = chosen.filter((c) => files.some((f) => f.name === c.name)).map((c) => c.name)
    if (chosen.length === 0 || (again.length > 0 && !confirm(`Replace ${again.join(', ')}?`))) return
    void attempt('Adding…', async () => {
      for (const [i, file] of chosen.entries()) {
        setBusy(chosen.length > 1 ? `Adding ${i + 1} of ${chosen.length}…` : 'Adding…')
        await addReference(project, file)
      }
    })
  }

  return (
    <section className="references">
      <h3>Files</h3>
      {files.length === 0 && <p className="hint">Notes, designs, PDFs or pictures. Agents see the names and open what they need.</p>}
      <ul>
        {files.map((f) => (
          <li key={f.name}>
            <Icon name="file" />
            <span>{f.name}</span>
            <small>{fileSize(f.size)}</small>
            <button className="square" aria-label={`Delete ${f.name}`} disabled={busy !== ''} onClick={() => confirm(`Delete ${f.name}?`) && void attempt('Deleting…', () => removeReference(project, f.name))}>
              <Icon name="close" />
            </button>
          </li>
        ))}
      </ul>
      {problem && <p className="notice error" role="alert">{problem}</p>}
      <input ref={picker} type="file" multiple hidden aria-label="Files to add" onChange={add} />
      <button disabled={busy !== ''} onClick={() => picker.current?.click()}><Icon name="add" />{busy || 'Add files'}</button>
    </section>
  )
}
