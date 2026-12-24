import { useState } from 'react'
import { loadModels, type Harness } from './api'
import { byProvider, effortsOf, matching, shortName, type Model } from './models'
import { useLoaded } from './useLoaded'

const AS_SET = "The agent's own setting"
/** From this many models on, a search box helps more than scrolling. */
const MANY = 40

type Choice = { model?: string; effort?: string }
type Props = Choice & { agent: Harness; onChange(choice: Choice): void }

/** Which model an agent uses and how hard it thinks. Give each agent its own key. */
export function ModelChoice({ agent, model, effort, onChange }: Props) {
  const { data, error } = useLoaded<Model[]>(() => (agent.canChooseModel ? loadModels(agent.id) : Promise.resolve([])))
  const [search, setSearch] = useState('')
  const models = data ?? []
  const shown = matching(models, search)
  const efforts = effortsOf(models, model, agent.efforts)
  // What was chosen stays visible, also when the agent no longer lists it.
  const missing = model && !shown.some((m) => m.id === model) ? model : undefined
  const chosen = models.find((m) => m.id === model)

  const choose = (id: string): void => {
    const fits = !effort || effortsOf(models, id, agent.efforts).includes(effort)
    onChange({ model: id, effort: fits ? effort : '' })
  }

  return (
    <>
      {agent.canChooseModel && (
        <div className="field">
          <h3>Model</h3>
          {models.length >= MANY && (
            <input type="search" aria-label="Search models" placeholder={`Search ${models.length} models`} value={search}
              autoCapitalize="off" autoCorrect="off" spellCheck={false}
              onChange={(e) => setSearch(e.target.value)}
              onKeyDown={(e) => { if (e.key === 'Enter') e.preventDefault() }} />
          )}
          <select aria-label="Model" value={model ?? ''} onChange={(e) => choose(e.target.value)}>
            <option value="">{AS_SET}</option>
            {missing && <option value={missing}>{chosen ? shortName(chosen) : missing}</option>}
            {byProvider(shown).map(([provider, of]) => {
              const options = of.map((m) => <option key={m.id} value={m.id}>{shortName(m)}</option>)
              return provider ? <optgroup key={provider} label={provider}>{options}</optgroup> : options
            })}
          </select>
          {!data && !error && <p className="hint">Asking {agent.name} for its models…</p>}
          {error && <p className="hint">Could not list the models: {error}</p>}
          {data?.length === 0 && <p className="hint">Urca cannot list the models of this agent.</p>}
          {search && shown.length === 0 && <p className="hint">No model matches.</p>}
          {search && shown.length > 0 && <p className="hint">{shown.length} in the list above.</p>}
        </div>
      )}
      {(efforts.length > 0 || effort) && (
        <label>
          <h3>Effort</h3>
          <select value={effort ?? ''} onChange={(e) => onChange({ model, effort: e.target.value })}>
            <option value="">{AS_SET}</option>
            {effort && !efforts.includes(effort) && <option value={effort}>{effort} (not for this model)</option>}
            {efforts.map((level) => <option key={level} value={level}>{level}</option>)}
          </select>
        </label>
      )}
    </>
  )
}
