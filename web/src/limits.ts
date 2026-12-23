export type Window = { minutes: number; model?: string; usedPercent: number; resetsAt?: string }
export type Account = { harness: string; windows: Window[] }

export const used = (w: Window): number => Math.round(Math.min(100, Math.max(0, w.usedPercent)))

export type Level = 'plenty' | 'low' | 'out'
/** How close a used percentage is to the limit. */
export const level = (percent: number): Level => (percent < 70 ? 'plenty' : percent < 90 ? 'low' : 'out')

/** "5h", "7d" or "7d Opus". */
export function windowName({ minutes, model }: Window): string {
  const length = minutes % 1440 === 0 ? `${minutes / 1440}d` : minutes % 60 === 0 ? `${minutes / 60}h` : `${minutes}m`
  return model ? `${length} ${model}` : length
}

/** A time today, or a day and a time. Empty when it is not known or has passed. */
export function resetTime({ resetsAt }: Window, now: Date, locale?: string): string {
  const at = new Date(resetsAt ?? NaN)
  if (!(at > now)) return ''
  const time = at.toLocaleTimeString(locale, { hour: '2-digit', minute: '2-digit' })
  return at.toDateString() === now.toDateString() ? time : `${at.toLocaleDateString(locale, { weekday: 'short' })} ${time}`
}
