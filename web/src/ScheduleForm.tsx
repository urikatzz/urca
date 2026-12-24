import { useState, type FormEvent } from 'react'
import { addSchedule, editSchedule, folderName, type Plan, type Schedule, type State } from './api'
import { DAYS, dayName, NEW_TIMING, readTiming, writeTiming, type Day, type Timing } from './when'

const KINDS: { value: Timing['every']; label: string }[] = [
  { value: 'week', label: 'On days' },
  { value: 'hour', label: 'Every hour' },
  { value: 'cron', label: 'Cron' },
]

const AS_SET = "The agent's own setting"

type Props = {
  state: State
  /** The one to change, or nothing for a new one. */
  schedule?: Schedule
  project?: string
  busy: boolean
  onSave(save: () => Promise<void>): void
}

/** What to tell which agent, where and when. */
export function ScheduleForm({ state, schedule, project, busy, onSave }: Props) {
  const agents = state.harnesses.filter((h) => h.canSchedule)
  const projects = [...state.projects].sort((a, b) => a.name.localeCompare(b.name))
  const [plan, setPlan] = useState<Omit<Plan, 'when'>>(() => schedule ?? {
    harness: agents[0]?.id ?? '',
    project: projects.find((p) => p.path === project)?.path ?? projects[0]?.path ?? '',
    newWorktree: false,
    message: '',
  })
  const [timing, setTiming] = useState(() => (schedule ? readTiming(schedule.when) : NEW_TIMING))
  const change = (part: Partial<Plan>): void => setPlan((now) => ({ ...now, ...part }))
  const time = (part: Partial<Timing>): void => setTiming((now) => ({ ...now, ...part }))
  const toggle = (day: Day): void => time({ days: timing.days.includes(day) ? timing.days.filter((d) => d !== day) : [...timing.days, day] })

  const listed = projects.find((p) => p.path === plan.project)
  const agent = agents.find((h) => h.id === plan.harness)
  // A worktree needs a git repository.
  const newWorktree = plan.newWorktree && (listed?.git ?? true)
  const when = writeTiming(timing)

  if (projects.length === 0) return <p className="hint">Add a project first.</p>
  if (agents.length === 0) return <p className="hint">None of the installed agents can start by itself.</p>

  const submit = (e: FormEvent): void => {
    e.preventDefault()
    const { harness, model, effort, message } = plan
    const next: Plan = { harness, model, effort, project: plan.project, newWorktree, message, when }
    onSave(async () => { await (schedule ? editSchedule(schedule.id, next) : addSchedule(next)) })
  }

  return (
    <form className="schedule" onSubmit={submit}>
      <label>
        <h3>What should it do?</h3>
        <textarea value={plan.message} placeholder="Look at yesterday's commits and fix failing tests" onChange={(e) => change({ message: e.target.value })} />
      </label>
      <fieldset className="places">
        <legend>Agent</legend>
        {agents.map((h) => (
          <label key={h.id}>
            <input type="radio" name="agent" checked={plan.harness === h.id} onChange={() => change({ harness: h.id, model: undefined, effort: undefined })} />
            {h.name}
          </label>
        ))}
      </fieldset>
      {agent?.canChooseModel && (
        <label>
          <h3>Model</h3>
          <input value={plan.model ?? ''} placeholder={AS_SET} autoCapitalize="off" autoCorrect="off" spellCheck={false} onChange={(e) => change({ model: e.target.value })} />
        </label>
      )}
      {agent && agent.efforts.length > 0 && (
        <label>
          <h3>Effort</h3>
          <select value={plan.effort ?? ''} onChange={(e) => change({ effort: e.target.value })}>
            <option value="">{AS_SET}</option>
            {agent.efforts.map((level) => <option key={level} value={level}>{level}</option>)}
          </select>
        </label>
      )}
      <label>
        <h3>Project</h3>
        <select value={plan.project} onChange={(e) => change({ project: e.target.value })}>
          {!listed && <option value={plan.project}>{folderName(plan.project)} (not on the list)</option>}
          {projects.map((p) => <option key={p.path} value={p.path}>{p.name}</option>)}
        </select>
      </label>
      {listed?.git && (
        <fieldset className="places">
          <legend>Work in</legend>
          {[false, true].map((fresh) => (
            <label key={String(fresh)}>
              <input type="radio" name="place" checked={newWorktree === fresh} onChange={() => change({ newWorktree: fresh })} />
              {fresh ? 'New worktree each time' : 'Project folder'}
            </label>
          ))}
        </fieldset>
      )}
      <fieldset className="places">
        <legend>When</legend>
        {KINDS.map((k) => (
          <label key={k.value}>
            <input type="radio" name="every" checked={timing.every === k.value} onChange={() => time({ every: k.value })} />
            {k.label}
          </label>
        ))}
      </fieldset>
      {timing.every === 'week' && (
        <>
          <fieldset className="places days" aria-label="Days">
            {DAYS.map((d) => (
              <label key={d}>
                <input type="checkbox" checked={timing.days.includes(d)} onChange={() => toggle(d)} />
                {dayName(d)}
              </label>
            ))}
          </fieldset>
          <input type="time" aria-label="Time" value={timing.time} onChange={(e) => time({ time: e.target.value })} />
        </>
      )}
      {timing.every === 'cron' && (
        <input aria-label="Cron fields" value={timing.cron} autoCapitalize="off" autoCorrect="off" spellCheck={false} onChange={(e) => time({ cron: e.target.value })} />
      )}
      <p className="hint">Times are in the Mac's time zone. The agent keeps its own permission settings, so it can stop to ask you something.</p>
      <button className="primary" disabled={busy || !plan.message.trim() || !when}>{schedule ? 'Save changes' : 'Create schedule'}</button>
    </form>
  )
}
