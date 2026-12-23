export type Tab = 'explorer' | 'source' | 'checks'

/** How the owner divided a wide screen. */
export type Sizes = {
  /** Widths in pixels. */
  list: number
  panel: number
  /** The part of the space for the left and for the top panes. */
  column: number
  row: number
  listHidden: boolean
  panelOpen: boolean
  tab: Tab
}
export type Limits = readonly [least: number, most: number]

export const TABS: readonly Tab[] = ['explorer', 'source', 'checks']
export const DEFAULTS: Sizes = { list: 310, panel: 340, column: 0.5, row: 0.5, listHidden: false, panelOpen: false, tab: 'explorer' }
export const LIMITS = { list: [220, 520], panel: [260, 900], column: [0.2, 0.8], row: [0.2, 0.8] } as const satisfies Record<string, Limits>

export const clamp = (value: number, [least, most]: Limits): number => Math.min(most, Math.max(least, value))

/** Reads what was stored. Anything missing or odd gets its default. */
export function parseSizes(stored: string | null): Sizes {
  let found: Partial<Record<keyof Sizes, unknown>> = {}
  try {
    found = JSON.parse(stored ?? '{}') ?? {}
  } catch {
    // The defaults are fine.
  }
  const size = (name: keyof typeof LIMITS): number => {
    const value = found[name]
    return typeof value === 'number' && Number.isFinite(value) ? clamp(value, LIMITS[name]) : DEFAULTS[name]
  }
  return {
    list: size('list'),
    panel: size('panel'),
    column: size('column'),
    row: size('row'),
    listHidden: found.listHidden === true,
    panelOpen: found.panelOpen === true,
    tab: TABS.find((t) => t === found.tab) ?? DEFAULTS.tab,
  }
}

const RAIL = '48px'

/** The columns of the page. A small window keeps room for the terminals. */
export const appColumns = ({ list, panel, listHidden, panelOpen }: Sizes): string =>
  `${listHidden ? RAIL : `min(${list}px, 35vw)`} minmax(0, 1fr) ${panelOpen ? `min(${panel}px, 40vw)` : RAIL}`

/** Two grid tracks that divide the space. */
export const shares = (first: number): string => `minmax(0, ${first * 100}fr) minmax(0, ${(1 - first) * 100}fr)`
