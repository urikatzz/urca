/** Which sessions are on screen. An empty name is a pane waiting for a choice. */
export type Layout = { panes: string[]; focus: number }

export const MOST_PANES = 4
export const NOTHING: Layout = { panes: [''], focus: 0 }

const PREFIX = '#/s/'

/** The layout lives in the address, so the phone's back button and a reload work. */
export function fromHash(hash: string): Layout {
  if (!hash.startsWith(PREFIX)) return NOTHING
  const panes = hash.slice(PREFIX.length).split(',').map(decodeURIComponent).slice(0, MOST_PANES)
  return { panes, focus: 0 }
}

export const toHash = ({ panes }: Layout): string =>
  panes.some(Boolean) ? PREFIX + panes.map(encodeURIComponent).join(',') : ''

/** Shows a session in the focused pane, or goes to the pane that has it already. */
export function open(layout: Layout, name: string): Layout {
  const at = layout.panes.indexOf(name)
  if (at >= 0) return { ...layout, focus: at }
  return { ...layout, panes: layout.panes.map((pane, i) => (i === layout.focus ? name : pane)) }
}

/** Puts another session in a pane, or closes the pane if there is none to show. */
export const replace = (layout: Layout, index: number, name?: string): Layout =>
  name ? { ...layout, panes: layout.panes.map((pane, i) => (i === index ? name : pane)) } : close(layout, index)

/** Adds an empty pane, or goes to the one there is. */
export function split(layout: Layout): Layout {
  const waiting = layout.panes.indexOf('')
  if (waiting >= 0) return { ...layout, focus: waiting }
  if (layout.panes.length >= MOST_PANES) return layout
  return { panes: [...layout.panes, ''], focus: layout.panes.length }
}

/** Closes a pane. The session in it keeps running. */
export function close(layout: Layout, index: number): Layout {
  const panes = layout.panes.filter((_, i) => i !== index)
  if (panes.length === 0) return NOTHING
  const focus = layout.focus > index ? layout.focus - 1 : layout.focus
  return { panes, focus: Math.min(focus, panes.length - 1) }
}
