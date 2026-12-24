const UNITS = ['KB', 'MB', 'GB']

/** A size as Finder writes it. */
export function fileSize(bytes: number): string {
  if (bytes < 1000) return `${bytes} bytes`
  let size = bytes / 1000
  let unit = 0
  // 999.95 would be written as 1000.
  while (size >= 999.5 && unit < UNITS.length - 1) {
    size /= 1000
    unit++
  }
  return `${size < 9.95 && unit > 0 ? size.toFixed(1) : Math.round(size)} ${UNITS[unit]}`
}
