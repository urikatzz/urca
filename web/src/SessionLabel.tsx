import { folderName, type Session } from './api'

type Props = { session: Session; harnessName: string }

/** What a session is doing, with the agent and its worktree below. */
export function SessionLabel({ session, harnessName }: Props) {
  const details = [
    session.title && harnessName,
    session.worktree && `⑂ ${folderName(session.worktree)}`,
    session.ended && 'finished',
  ].filter(Boolean)
  const state = session.ended ? 'ended' : session.working ? 'working' : ''
  return (
    <>
      <i className={`dot ${state}`} role="img" aria-label={state || 'waiting'} />
      <span className="label">
        <b>{session.title || harnessName}</b>
        {details.length > 0 && <small>{details.join(' · ')}</small>}
      </span>
    </>
  )
}
