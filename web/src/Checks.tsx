import type { ReactNode } from 'react'
import { loadChecks, type Check, type PullRequest } from './api'
import { Icon, type IconName } from './Icon'
import { useLoaded } from './useLoaded'

const REFRESH = 30_000

const LOOK: Record<Check['state'], { icon: IconName; name: string }> = {
  failed: { icon: 'close', name: 'Failed' },
  running: { icon: 'refresh', name: 'Running' },
  passed: { icon: 'check', name: 'Passed' },
  skipped: { icon: 'minus', name: 'Skipped' },
}
const ORDER = Object.keys(LOOK)

/** What stands between a pull request and merging it, in words. */
function situation(p: PullRequest): string {
  if (p.state !== 'OPEN') return p.state === 'MERGED' ? 'Merged' : 'Closed'
  return [
    p.isDraft ? 'Draft' : 'Open',
    p.mergeable === 'CONFLICTING' && 'has conflicts',
    { APPROVED: 'approved', CHANGES_REQUESTED: 'changes requested', REVIEW_REQUIRED: 'needs a review' }[p.reviewDecision],
  ].filter(Boolean).join(', ')
}

const Link = ({ to, className, children }: { to: string; className: string; children: ReactNode }) =>
  to.startsWith('https://') ? <a className={className} href={to} target="_blank" rel="noreferrer">{children}</a> : <div className={className}>{children}</div>

export function Checks({ session }: { session: string }) {
  const { data, error, reload } = useLoaded(() => loadChecks(session), REFRESH)
  const checks = data?.checks.toSorted((a, b) => ORDER.indexOf(a.state) - ORDER.indexOf(b.state)) ?? []
  const pull = data?.pullRequest
  return (
    <>
      <div className="panel-bar">
        <strong>{pull ? `Pull request #${pull.number}` : data ? 'Last commit' : 'Checks'}</strong>
        <button className="square" title="Refresh" aria-label="Refresh" onClick={reload}><Icon name="refresh" /></button>
      </div>
      {error && <p className="notice error" role="alert">{error}</p>}
      <div className="panel-list">
        {!data && !error && <p className="hint">Asking GitHub…</p>}
        {pull && <Link className="pull" to={pull.url}><b>{pull.title}</b><small>{situation(pull)}</small></Link>}
        {data && !pull && <p className="hint">This branch has no pull request.</p>}
        {data && checks.length === 0 && <p className="hint">GitHub ran no checks{pull ? ' on it' : ' on the last commit'}.</p>}
        <ul>
          {checks.map((c, i) => (
            <li key={i}>
              <Link className={`entry check ${c.state}`} to={c.url}>
                <Icon name={LOOK[c.state].icon} />
                <span>{c.name}{c.workflow && <small>{c.workflow}</small>}</span>
                <small>{LOOK[c.state].name}</small>
              </Link>
            </li>
          ))}
        </ul>
      </div>
    </>
  )
}
