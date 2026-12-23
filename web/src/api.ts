import type { Account } from './limits'
import type { Command } from './suggest'

export type Session = {
  name: string
  harness: string
  project: string
  /** The folder of its worktree, or empty when it works in the project itself. */
  worktree: string
  startedAt: string
  ended: boolean
  /** What it is working on, or empty when unknown. */
  title: string
  working: boolean
}
export type Worktree = { name: string; path: string; project: string }
export type Harness = { id: string; name: string; canDelegate: boolean }
export type Project = { name: string; path: string; git: boolean }
export type State = { sessions: Session[]; harnesses: Harness[]; projects: Project[]; worktrees: Worktree[] }

export class SignedOut extends Error {}

async function call(path: string, init?: RequestInit, timeout = 15_000): Promise<Response> {
  const limit = AbortSignal.timeout(timeout)
  const response = await fetch(path, { ...init, signal: init?.signal ? AbortSignal.any([init.signal, limit]) : limit })
  if (response.status === 401 && path !== '/api/login') throw new SignedOut()
  if (!response.ok) throw new Error((await response.text()).trim() || `Error ${response.status}`)
  return response
}

const post = (body: unknown): RequestInit => ({
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify(body),
})

export const signIn = async (key: string): Promise<void> => void (await call('/api/login', post({ key })))
export const loadState = async (): Promise<State> => (await call('/api/state')).json()

/** Where a new session works: the project folder, a new worktree, or the path of an existing one. */
export type Place = { worktree?: string; newWorktree?: boolean }
export type Order = Place & { harness: string; project: string }

// Checking out a big project into a new worktree takes a while.
const LAUNCH_TIMEOUT = 120_000
export const launch = async (order: Order): Promise<Session> =>
  (await call('/api/sessions', post(order), LAUNCH_TIMEOUT)).json()
/** Returns the branch if it was kept because it has unmerged commits. */
export const removeWorktree = async (path: string): Promise<string> =>
  (await (await call(withPath('/api/worktrees', path), { method: 'DELETE' })).json()).keptBranch
export const loadCommands = async (name: string): Promise<Command[]> =>
  (await call(`/api/sessions/${encodeURIComponent(name)}/commands`)).json()
export const loadUsage = async (): Promise<Account[]> => (await call('/api/usage')).json()
// A phone away from home can be slow.
const UPLOAD_TIMEOUT = 120_000
/** Returns the name to send with the message. */
export const uploadPicture = async (content: Blob, signal: AbortSignal): Promise<string> =>
  (await (await call('/api/pictures', { method: 'POST', body: content, signal }, UPLOAD_TIMEOUT)).json()).name
export const stop = async (name: string): Promise<void> =>
  void (await call(`/api/sessions/${encodeURIComponent(name)}`, { method: 'DELETE' }))

export type Folder = { name: string; path: string; git: boolean }
export type Listing = { path: string; root: string; parent: string; folders: Folder[] }

const withPath = (url: string, path: string): string => `${url}?path=${encodeURIComponent(path)}`

export const listFolders = async (path: string): Promise<Listing> => (await call(withPath('/api/folders', path))).json()
/** With a new name, creates that folder inside path and adds it. Returns the project's path. */
export const addProject = async (path: string, newName = ''): Promise<string> =>
  (await (await call('/api/projects', post({ path, newName }))).json()).path
export const removeProject = async (path: string): Promise<void> =>
  void (await call(withPath('/api/projects', path), { method: 'DELETE' }))

export const folderName = (path: string): string => path.split('/').filter(Boolean).at(-1) ?? path
