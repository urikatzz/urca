import { useState } from 'react'
import { changeSchedule, explain, folderName, loadSchedules, type Schedule, type State } from './api'
import { Badge } from './Badge'
import { Dialog } from './Dialog'
import { Icon } from './Icon'
import { ScheduleForm } from './ScheduleForm'
import { useLoaded } from './useLoaded'
import { describeWhen, shortTime } from './when'

const REFRESH = 3_000
const NEW = 'new'
const SHOWN_RUNS = 5

type Props = {
  state: State
  /** The project that a new schedule starts with. */
  project?: string
  onOpen(session: string): void
  onClose(): void
}

/** The agents that start by themselves, and one of them to look at or change. */
export function Schedules({ state, project, onOpen, onClose }: Props) {
  const { data, error, reload } = useLoaded(loadSchedules, REFRESH)
  /** The id of the schedule on screen, or NEW. */
  const [chosen, setChosen] = useState('')
  const [problem, setProblem] = useState('')
  const [busy, setBusy] = useState(false)
  const schedule = data?.find((s) => s.id === chosen)
  const harnessName = (id: string): string => state.harnesses.find((h) => h.id === id)?.name ?? id
  const show = (id: string): void => { setProblem(''); setChosen(id) }

  /** Does something on the Mac, and says why when that fails. */
  const attempt = async (action: () => Promise<void>): Promise<void> => {
    setProblem('')
    setBusy(true)
    try {
      await action()
      reload()
    } catch (e) {
      setProblem(explain(e))
    }
    setBusy(false)
  }
  const notice = (problem || error) && <p className="notice error" role="alert">{problem || error}</p>

  if (schedule || chosen === NEW) {
    return (
      <Dialog title={schedule ? 'Schedule' : 'New schedule'} onClose={onClose}>
        <button className="quiet to-list" onClick={() => show('')}><Icon name="back" />All schedules</button>
        {notice}
        {schedule && (
          <>
            <div className="steps">
              <button disabled={busy || schedule.requested} onClick={() => void attempt(() => changeSchedule(schedule.id, 'run'))}>
                {schedule.requested ? 'Starting…' : 'Run now'}
              </button>
              <button disabled={busy} onClick={() => void attempt(() => changeSchedule(schedule.id, schedule.paused ? 'resume' : 'pause'))}>
                {schedule.paused ? 'Resume' : 'Pause'}
              </button>
              <button
                disabled={busy}
                onClick={() => confirm('Delete this schedule? Sessions that it started stay open.') && void attempt(async () => { await changeSchedule(schedule.id, 'remove'); setChosen('') })}
              >
                Delete
              </button>
            </div>
            <Runs schedule={schedule} state={state} onOpen={onOpen} />
          </>
        )}
        <ScheduleForm
          key={chosen}
          state={state}
          schedule={schedule}
          project={project}
          busy={busy}
          onSave={(save) => void attempt(async () => { await save(); setChosen('') })}
        />
      </Dialog>
    )
  }

  return (
    <Dialog title="Schedules" onClose={onClose}>
      {notice}
      {!data && !error && <p className="hint">Loading…</p>}
      {data?.length === 0 && <p className="hint">Let an agent start by itself, for example every morning. Each run opens a normal session, which you can answer from here or from the phone.</p>}
      <ul className="sessions">
        {data?.map((s) => (
          <li key={s.id}>
            <button onClick={() => show(s.id)}>
              <Badge harness={s.harness} name={harnessName(s.harness)} />
              <span className="label">
                <b>{s.message}</b>
                <small>{folderName(s.project)} · {describeWhen(s.when)}</small>
                <small className={needsLook(s) ? 'problem' : undefined}>{progress(s)}</small>
              </span>
            </button>
          </li>
        ))}
      </ul>
      <button className="primary" onClick={() => show(NEW)}><Icon name="add" />New schedule</button>
    </Dialog>
  )
}

const needsLook = ({ runs }: Schedule): boolean => runs[0]?.state === 'failed' || runs[0]?.state === 'skipped'

function progress(s: Schedule): string {
  const next = s.requested ? 'Starting…' : s.paused || !s.due ? 'Paused' : `Next ${shortTime(s.due, new Date())}`
  return needsLook(s) ? `${next} · last run ${s.runs[0]!.state}` : next
}

type RunsProps = { schedule: Schedule; state: State; onOpen(session: string): void }

function Runs({ schedule, state, onOpen }: RunsProps) {
  if (schedule.runs.length === 0) return null
  const now = new Date()
  return (
    <section className="runs">
      <h3>Last runs</h3>
      <ul>
        {schedule.runs.slice(0, SHOWN_RUNS).map((run) => {
          const session = state.sessions.find((s) => s.name === run.session)
          const outcome = run.note || (run.state === 'starting' ? 'Starting…' : session ? (session.working ? 'Working' : session.ended ? 'Finished' : 'Open') : 'Closed')
          return (
            <li key={run.at}>
              <time>{shortTime(run.at, now)}</time>
              <span className={run.note ? 'problem' : undefined}>{run.state === 'skipped' ? `Skipped. ${outcome}` : run.state === 'failed' ? `Failed. ${outcome}` : outcome}</span>
              {session && <button className="quiet" onClick={() => onOpen(session.name)}>Open</button>}
            </li>
          )
        })}
      </ul>
    </section>
  )
}
