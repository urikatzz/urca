import { useEffect, useState } from 'react'
import { changeSource, explain, loadChanges, loadDiff, type Change, type Step } from './api'
import { FileName } from './Explorer'
import { Icon } from './Icon'
import { TextView } from './TextView'
import { ReviewBar } from './PatchView'
import { useLoaded } from './useLoaded'
import { useReview } from './useReview'

const REFRESH = 5_000

const KINDS: Record<string, string> = { M: 'Changed', A: 'New', D: 'Deleted', R: 'Renamed', C: 'Copied', T: 'Type changed', U: 'Conflict', '?': 'New' }

type Props = {
  session: string
  folder: string
  /** The name of the agent in the session, or empty when it is a plain terminal. */
  agent: string
}

export function SourceControl({ session, folder, agent }: Props) {
  const { data, error, reload, replace } = useLoaded(() => loadChanges(session), REFRESH)
  const [viewing, setViewing] = useState<{ change: Change; staged: boolean }>()
  const [busy, setBusy] = useState<Step>()
  const [problem, setProblem] = useState('')
  const comments = useReview(session, folder, agent, setProblem)
  // A shell would run a comment as a command.
  const review = agent ? comments : undefined
  const draftKey = `urca-commit-${folder}`
  const [message, setMessage] = useState(() => localStorage.getItem(draftKey) ?? '')
  useEffect(() => {
    if (message) localStorage.setItem(draftKey, message)
    else localStorage.removeItem(draftKey)
  }, [message, draftKey])

  const run = async (step: Step, body?: { paths?: string[]; message?: string }): Promise<void> => {
    if (busy) return
    setBusy(step)
    setProblem('')
    try {
      replace(await changeSource(session, step, body))
      if (step === 'commit') setMessage('')
    } catch (e) {
      setProblem(explain(e))
      reload()
    } finally {
      setBusy(undefined)
    }
  }

  if (viewing) {
    const { change, staged } = viewing
    return <TextView patch path={change.path} review={review} problem={problem} load={() => loadDiff(session, change, staged)} onBack={() => { setViewing(undefined); setProblem('') }} />
  }
  if (!data) return error ? <p className="notice error" role="alert">{error}</p> : <p className="hint">Loading…</p>
  if (!data.repository) return <p className="hint">This project is not a git repository.</p>

  const list = (title: string, changes: Change[], staged: boolean) => changes.length > 0 && (
    <section>
      <header className="list-head">
        <h3>{title} <b>{changes.length}</b></h3>
        <button className="quiet" disabled={!!busy} onClick={() => void run(staged ? 'unstage' : 'stage')}>{staged ? 'Unstage all' : 'Stage all'}</button>
      </header>
      <ul>
        {changes.map((c) => (
          <li key={c.path} className="change">
            <button className="entry" onClick={() => setViewing({ change: c, staged })}>
              <i className={`kind k${c.kind === '?' ? 'A' : c.kind}`} title={KINDS[c.kind]} aria-label={KINDS[c.kind]}>{c.kind === '?' ? 'N' : c.kind}</i>
              <FileName path={c.path} />
            </button>
            <button
              className="square"
              disabled={!!busy}
              title={staged ? 'Unstage' : 'Stage'}
              aria-label={`${staged ? 'Unstage' : 'Stage'} ${c.path}`}
              onClick={() => void run(staged ? 'unstage' : 'stage', { paths: c.from ? [c.from, c.path] : [c.path] })}
            ><Icon name={staged ? 'minus' : 'add'} /></button>
          </li>
        ))}
      </ul>
    </section>
  )

  return (
    <>
      <div className="panel-bar">
        <Icon name="branch" />
        <strong title={data.upstream || undefined}>{data.branch || 'No branch'}</strong>
        <button className="quiet" disabled={!!busy || !data.upstream} onClick={() => void run('pull')}>{busy === 'pull' ? 'Pulling…' : `Pull${data.behind ? ` ${data.behind}` : ''}`}</button>
        <button className="quiet" disabled={!!busy || !data.branch || (!!data.upstream && data.ahead === 0)} onClick={() => void run('push')}>
          {busy === 'push' ? 'Pushing…' : `Push${data.ahead ? ` ${data.ahead}` : ''}`}
        </button>
      </div>
      {(problem || error) && <p className="notice error" role="alert">{problem || error}</p>}
      <form className="commit" onSubmit={(e) => { e.preventDefault(); void run('commit', { message }) }}>
        <textarea id="commit-message" rows={2} value={message} placeholder="Commit message" aria-label="Commit message" onChange={(e) => setMessage(e.target.value)} />
        <button className="primary" disabled={!!busy || !message.trim() || data.staged.length === 0}>{busy === 'commit' ? 'Committing…' : 'Commit staged'}</button>
      </form>
      <div className="panel-list">
        {list('Staged', data.staged, true)}
        {list('Changes', data.unstaged, false)}
        {data.staged.length + data.unstaged.length === 0 && <p className="hint">No changes since the last commit.</p>}
        {data.more > 0 && <p className="hint">{data.more} more changes are not listed.</p>}
      </div>
      {review && <ReviewBar review={review} />}
    </>
  )
}
