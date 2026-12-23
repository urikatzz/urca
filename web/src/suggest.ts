export type Option = { name: string; description?: string }
export type Command = { name: string; description?: string; hint?: string; options?: Option[] }

/** One row of the list. Choosing it puts text in the message box. */
export type Suggestion = { label: string; hint?: string; description?: string; text: string }

const MOST = 40

/** Lower is better. Undefined means no match. */
function rank(name: string, typed: string): number | undefined {
  const lower = name.toLowerCase()
  if (lower.startsWith(typed)) return 0
  if (new RegExp(`[-:_]${typed.replace(/\W/g, '\\$&')}`).test(lower)) return 1
  return typed.length > 1 && lower.includes(typed) ? 2 : undefined
}

function best<T extends Option>(all: T[], typed: string): T[] {
  return all
    .map((item) => ({ item, rank: rank(item.name, typed) }))
    .filter((r) => r.rank !== undefined)
    // The sort keeps the alphabetical order. A short name is closer to what was typed.
    .sort((a, b) => a.rank! - b.rank! || (typed ? a.item.name.length - b.item.name.length : 0))
    .slice(0, MOST)
    .map((r) => r.item)
}

/** What could complete a message that starts with a command. */
export function suggest(draft: string, commands: Command[]): Suggestion[] {
  const command = /^\/(\S*)$/.exec(draft)
  if (command) {
    return best(commands, command[1]!.toLowerCase()).map((c) => ({
      label: `/${c.name}`,
      hint: c.hint,
      description: c.description,
      // A space invites the owner to add what the command needs.
      text: c.hint || c.options ? `/${c.name} ` : `/${c.name}`,
    }))
  }
  const option = /^\/(\S+) (\S*)$/.exec(draft)
  const chosen = option && commands.find((c) => c.name.toLowerCase() === option[1]!.toLowerCase())
  if (!chosen?.options) return []
  return best(chosen.options, option![2]!.toLowerCase()).map((o) => ({
    label: o.name,
    description: o.description,
    text: `/${chosen.name} ${o.name}`,
  }))
}

/** True once the draft is a whole suggestion, so that Enter can send it. */
export const isComplete = (draft: string, suggestions: Suggestion[]): boolean =>
  suggestions.some((s) => s.text.trim() === draft.trim())
