/** When a schedule runs, in the words that the Mac understands. */

export const DAYS = ['mon', 'tue', 'wed', 'thu', 'fri', 'sat', 'sun'] as const
export type Day = (typeof DAYS)[number]
/** What the form shows. Values of the other choices are kept while switching. */
export type Timing = { every: 'hour' | 'week' | 'cron'; days: Day[]; time: string; cron: string }

const WORKDAYS = DAYS.slice(0, 5)
export const NEW_TIMING: Timing = { every: 'week', days: [...DAYS], time: '09:00', cron: '0 9 1 * *' }

export const dayName = (day: Day): string => day[0]!.toUpperCase() + day.slice(1)

/** Reads a rule. One that the form has no fields for is shown as cron. */
export function readTiming(when: string): Timing {
  if (when === 'hourly') return { ...NEW_TIMING, every: 'hour' }
  const [days = '', time = '', ...more] = when.split(' ')
  const chosen = days === 'daily' ? [...DAYS] : days === 'weekdays' ? WORKDAYS : DAYS.filter((d) => days.split(',').includes(d))
  const known = days === 'daily' || days === 'weekdays' || days.split(',').every((d) => (DAYS as readonly string[]).includes(d))
  if (more.length === 0 && known && /^\d{1,2}:\d{2}$/.test(time)) {
    return { ...NEW_TIMING, days: chosen, time: time.padStart(5, '0') }
  }
  return { ...NEW_TIMING, every: 'cron', cron: when }
}

/** Empty when something is still missing. */
export function writeTiming({ every, days, time, cron }: Timing): string {
  if (every === 'hour') return 'hourly'
  if (every === 'cron') return cron.trim()
  if (days.length === 0 || !time) return ''
  if (days.length === DAYS.length) return `daily ${time}`
  return `${DAYS.filter((d) => days.includes(d)).join(',')} ${time}`
}

export function describeWhen(when: string): string {
  const { every, days, time, cron } = readTiming(when)
  if (every === 'hour') return 'Every hour'
  if (every === 'cron') return cron
  if (days.length === DAYS.length) return `Every day at ${time}`
  if (days.join() === WORKDAYS.join()) return `Monday to Friday at ${time}`
  return `${days.map(dayName).join(', ')} at ${time}`
}

const WEEK = 6 * 24 * 60 * 60 * 1000

/** A time today, with the day in the week around now, and else with the date. */
export function shortTime(iso: string, now: Date, locale?: string): string {
  const at = new Date(iso)
  const time = at.toLocaleTimeString(locale, { hour: '2-digit', minute: '2-digit' })
  if (at.toDateString() === now.toDateString()) return time
  const near = Math.abs(at.getTime() - now.getTime()) < WEEK
  return `${at.toLocaleDateString(locale, near ? { weekday: 'short' } : { day: 'numeric', month: 'short' })} ${time}`
}
