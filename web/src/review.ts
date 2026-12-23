/** A line of a changed file. old is for a line that was removed, whose number is that of the old file. */
export type Place = { path: string; line: number; old: boolean; code: string }
export type Comment = Place & { id: string; text: string }

const LONGEST_CODE = 200

export const samePlace = (a: Place, b: Place): boolean =>
  a.path === b.path && a.line === b.line && a.old === b.old && a.code === b.code

/** Code can hold any character, and one such as Escape would work as a key in the terminal. */
const plain = (text: string): string => text.replace(/\r\n?/g, '\n').replace(/[\0-\x08\x0b-\x1f\x7f-\x9f]/g, '')

/** The message that asks an agent to work on the comments. */
export function reviewMessage(comments: readonly Comment[]): string {
  const items = comments.map(({ path, line, old, code, text }, i) => {
    const quote = code.trim() && `\n   > ${code.trim().slice(0, LONGEST_CODE)}`
    return `${i + 1}. ${path}, line ${line}${old ? ' of the old version (removed)' : ''}${quote}\n   ${text.trim().replace(/\n/g, '\n   ')}`
  })
  const task = comments.length === 1 ? 'Please fix this review comment on the current changes:' : 'Please fix these review comments on the current changes:'
  return plain([task, ...items].join('\n\n'))
}

/** Reads what was stored. Anything odd is left out. */
export function parseComments(stored: string | null): Comment[] {
  try {
    const found: unknown = JSON.parse(stored ?? '[]')
    return Array.isArray(found) ? found.filter((c) => typeof c?.id === 'string' && typeof c.path === 'string' && typeof c.line === 'number' && typeof c.code === 'string' && typeof c.text === 'string') : []
  } catch {
    return []
  }
}
