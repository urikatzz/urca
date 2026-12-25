import type { Project, Session } from './api'

export type Group = { name: string; path: string; sessions: Session[]; /** When a session was last started in it, in milliseconds, or 0. */ lastRun: number }

const time = (date?: string): number => (date ? Date.parse(date) : 0)
const lastPart = (path: string): string => path.split('/').filter(Boolean).at(-1) ?? path

/**
 * All projects, the one you last started something in first. Those never used keep
 * the order of the Mac, which is by the last change to the folder.
 */
export function group(projects: Project[], sessions: Session[]): Group[] {
  const groups = new Map<string, Group>()
  for (const { name, path, lastRun } of projects) groups.set(path, { name, path, sessions: [], lastRun: time(lastRun) })
  for (const s of sessions) {
    // A project can be taken off the list while its sessions still run.
    const g = groups.get(s.project) ?? { name: lastPart(s.project), path: s.project, sessions: [], lastRun: 0 }
    g.sessions.push(s)
    g.lastRun = Math.max(g.lastRun, time(s.startedAt))
    groups.set(s.project, g)
  }
  return [...groups.values()].sort((a, b) => b.lastRun - a.lastRun)
}
