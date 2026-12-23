/**
 * Which sessions are on screen: up to two columns, each with up to two panes, one
 * above the other. An empty name is a pane waiting for a choice. The focus counts
 * the panes column by column.
 */
export type Layout = {
  columns: string[][]
  focus: number
  /** For a session that is not on screen, the one that took its place. Its tab stays in that pane. */
  behind?: Readonly<Record<string, string>>
}
/** Where a dragged session goes in a pane. 'onto' takes the whole pane. */
export type Side = 'left' | 'right' | 'top' | 'bottom' | 'onto'

const MOST_COLUMNS = 2
const MOST_ROWS = 2
export const NOTHING: Layout = { columns: [['']], focus: 0 }

const PREFIX = '#/s/'

export const panesOf = ({ columns }: Layout): string[] => columns.flat()

/** The layout lives in the address, so the phone's back button and a reload work. */
export function fromHash(hash: string): Layout {
  if (!hash.startsWith(PREFIX)) return NOTHING
  const listed = hash.slice(PREFIX.length).split(',').map((column) => column.split('/').map(decodeURIComponent).filter(Boolean))
  const columns: string[][] = []
  // Older addresses list up to four panes row by row, which this puts in two columns.
  listed.filter((column) => column.length > 0).forEach((column, i) => (columns[i % MOST_COLUMNS] ??= []).push(...column))
  return columns.length > 0 ? { columns: columns.map((column) => column.slice(0, MOST_ROWS)), focus: 0 } : NOTHING
}

export const toHash = (layout: Layout): string =>
  panesOf(layout).some(Boolean) ? PREFIX + layout.columns.map((column) => column.map(encodeURIComponent).join('/')).join(',') : ''

/** Shows another session in a pane. The tabs of the pane stay in it. */
function swap(layout: Layout, index: number, name: string): Layout {
  const old = panesOf(layout)[index]
  const { [name]: _, ...others } = layout.behind ?? {}
  const behind = Object.fromEntries(Object.entries(others).map(([tab, front]) => [tab, front === old ? name : front]))
  if (old && old !== name) behind[old] = name
  let at = 0
  return { ...layout, columns: layout.columns.map((column) => column.map((pane) => (at++ === index ? name : pane))), behind }
}

/** Takes a session off the screen. Its pane shows `next`, or closes. */
function lift(layout: Layout, name: string, next?: string): Layout {
  const at = panesOf(layout).indexOf(name)
  if (at < 0) return layout
  return next ? swap(layout, at, next) : close(layout, at)
}

const focusOn = (layout: Layout, name: string): Layout => ({ ...layout, focus: panesOf(layout).indexOf(name) })

/** The pane, by the session it shows, that has the tab of a session. `fronts` are the panes of its project. */
export function ownerOf({ behind }: Layout, name: string, fronts: readonly string[]): string | undefined {
  if (fronts.includes(name)) return name
  const front = behind?.[name]
  return front !== undefined && fronts.includes(front) ? front : fronts[0]
}

/** Shows a session in the focused pane, or goes to the pane that has it already. */
export function open(layout: Layout, name: string): Layout {
  const at = panesOf(layout).indexOf(name)
  return at >= 0 ? { ...layout, focus: at } : swap(layout, layout.focus, name)
}

/** Puts another session in a pane, or closes the pane if there is none to show. */
export const replace = (layout: Layout, index: number, name?: string): Layout =>
  name ? swap(layout, index, name) : close(layout, index)

/**
 * Moves a session to a side of a pane, or onto it. The pane it leaves shows `next`, or
 * closes. Returns nothing when there is no room, or nothing to split.
 */
export function place(layout: Layout, name: string, target: number, side: Side, next?: string): Layout | undefined {
  const there = panesOf(layout)[target]
  if (there === undefined) return undefined
  if (side === 'onto') {
    if (there === name) return { ...layout, focus: target }
    // Its old pane may close first, which can move the target.
    const rest = lift(layout, name, next)
    return focusOn(swap(rest, panesOf(rest).indexOf(there), name), name)
  }
  const beside = there === name ? next : there
  if (!beside) return undefined
  const before = lift(layout, name, next)
  const { columns } = before
  const x = columns.findIndex((column) => column.includes(beside))
  const y = columns[x]!.indexOf(beside)
  const sideways = side === 'left' || side === 'right'
  if (sideways ? columns.length >= MOST_COLUMNS : columns[x]!.length >= MOST_ROWS) return undefined
  const after = side === 'right' || side === 'bottom' ? 1 : 0
  const split = sideways
    ? columns.toSpliced(x + after, 0, [name])
    : columns.with(x, columns[x]!.toSpliced(y + after, 0, name))
  return focusOn({ ...before, columns: split }, name)
}

/** The side whose edge is nearest to a point, given as parts of the width and height. */
export function nearest(x: number, y: number, sides: readonly Side[]): Side | undefined {
  const distance: Record<Side, number> = { left: x, right: 1 - x, top: y, bottom: 1 - y, onto: 1 }
  return [...sides].sort((a, b) => distance[a] - distance[b])[0]
}

/** Closes a pane. The session in it keeps running. */
export function close(layout: Layout, index: number): Layout {
  let at = 0
  const columns = layout.columns.map((column) => column.filter(() => at++ !== index)).filter((column) => column.length > 0)
  if (columns.length === 0) return NOTHING
  const focus = layout.focus > index ? layout.focus - 1 : layout.focus
  return { ...layout, columns, focus: Math.min(focus, columns.flat().length - 1) }
}

/** The place of each pane in a grid of two rows. A pane alone in its column is as high as both. */
export const areas = ({ columns }: Layout): { gridColumn: number; gridRow: string }[] =>
  columns.flatMap((column, x) => column.map((_, y) => ({ gridColumn: x + 1, gridRow: column.length === 1 ? '1 / -1' : `${y + 1}` })))
