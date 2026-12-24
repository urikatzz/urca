const PATHS = {
  add: 'M12 5v14M5 12h14',
  back: 'M15 5l-7 7 7 7',
  branch: 'M7 8.5v7M7 4a2.2 2.2 0 1 0 0 4.5A2.2 2.2 0 0 0 7 4zM7 15.5A2.2 2.2 0 1 0 7 20a2.2 2.2 0 0 0 0-4.5zM17 5.5a2.2 2.2 0 1 0 0 4.5 2.2 2.2 0 0 0 0-4.5zM17 10c0 4-10 1.5-10 5.5',
  check: 'M5 12.5l4.5 4.5L19 7.5',
  checks: 'M3.5 6.5l1.8 1.8L8.5 5M3.5 16.5l1.8 1.8 3.2-3.3M12 7h8.5M12 17h8.5M12 12h8.5',
  clock: 'M12 4a8 8 0 1 0 0 16 8 8 0 0 0 0-16zM12 7.5V12l3 2',
  close: 'M6 6l12 12M18 6L6 18',
  down: 'M12 5v14M5.5 12.5L12 19l6.5-6.5',
  file: 'M6 3.5h8l4.5 4.5v12.5H6zM14 3.5V8h4.5',
  files: 'M9 3.5h6.5L20 8v8.5H9zM15 3.5V8h5M9 7.5H4.5v13H15v-4',
  folder: 'M3.5 7a2 2 0 0 1 2-2h4l2 2.5h7a2 2 0 0 1 2 2V17a2 2 0 0 1-2 2h-13a2 2 0 0 1-2-2z',
  go: 'M9 5l7 7-7 7',
  left: 'M19 12H5M11.5 5.5L5 12l6.5 6.5',
  minus: 'M5 12h14',
  panel: 'M4 5h16v14H4zM15 5v14',
  picture: 'M4 5.5h16v13H4zM4 15.5l4.5-4.5 4 4 2.5-2.5 5 5M15.5 8.8v.01',
  refresh: 'M19.5 12a7.5 7.5 0 1 1-2.2-5.3L19.5 9M19.5 4v5h-5',
  right: 'M5 12h14M12.5 5.5L19 12l-6.5 6.5',
  search: 'M11 4.5a6.5 6.5 0 1 0 0 13 6.5 6.5 0 0 0 0-13zM16 16l4.5 4.5',
  shift: 'M12 4.5L4.5 12H9v6.5h6V12h4.5z',
  up: 'M12 19V5M5.5 11.5L12 5l6.5 6.5',
  sidebar: 'M4 5h16v14H4zM9 5v14',
} as const

export type IconName = keyof typeof PATHS

/** A line drawing. The button around it carries the name for screen readers. */
export const Icon = ({ name }: { name: IconName }) => (
  <svg className="icon" viewBox="0 0 24 24" aria-hidden="true"><path d={PATHS[name]} /></svg>
)
