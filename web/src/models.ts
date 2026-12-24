/** One model of an agent. Without efforts, the agent does not say which it has. */
export type Model = { id: string; name: string; efforts: string[] | null }

/** The models that have every searched word in their name or id. */
export function matching(models: Model[], search: string): Model[] {
  const words = search.toLowerCase().split(/\s+/).filter(Boolean)
  return models.filter((m) => {
    const text = `${m.id} ${m.name}`.toLowerCase()
    return words.every((w) => text.includes(w))
  })
}

/** Models under the provider in front of their id, such as "openrouter/openai". */
export function byProvider(models: Model[]): [provider: string, models: Model[]][] {
  const groups = new Map<string, Model[]>()
  for (const m of models) {
    const provider = m.id.slice(0, Math.max(0, m.id.lastIndexOf('/')))
    groups.set(provider, [...(groups.get(provider) ?? []), m])
  }
  return [...groups]
}

/** The name to show below the provider. */
export const shortName = (m: Model): string => (m.name && m.name !== m.id ? m.name : m.id.slice(m.id.lastIndexOf('/') + 1))

/** The efforts of the chosen model, or all of the agent's when that is not known. */
export const effortsOf = (models: Model[], chosen: string | undefined, all: string[]): string[] =>
  models.find((m) => m.id === chosen)?.efforts ?? all
