import type { Model } from './models'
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
export type Harness = { id: string; name: string; canDelegate: boolean; /** It can start on a message. */ canSchedule: boolean; canChooseModel: boolean; /** How hard it can be told to think. */ efforts: string[] }
export type Project = { name: string; path: string; git: boolean; /** When a session was last started in it, if ever. */ lastRun?: string }
export type State = { sessions: Session[]; harnesses: Harness[]; projects: Project[]; worktrees: Worktree[]; /** This browser runs on the Mac itself. */ atMac: boolean }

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
// A phone away from home can be slow, and a recording can be large.
const UPLOAD_TIMEOUT = 600_000
/** Returns the name to send with the message. */
export const uploadAttachment = async (name: string, content: Blob, signal: AbortSignal): Promise<string> =>
  (await (await call(`/api/attachments?${new URLSearchParams({ name })}`, { method: 'POST', body: content, signal }, UPLOAD_TIMEOUT)).json()).name
export const stop = async (name: string): Promise<void> =>
  void (await call(`/api/sessions/${encodeURIComponent(name)}`, { method: 'DELETE' }))

/** Asks the agent itself, which can take a few seconds. */
export const loadModels = async (harness: string): Promise<Model[]> =>
  (await call(`/api/harnesses/${encodeURIComponent(harness)}/models`)).json()

/** What the owner decides about a schedule. The rules for when are in when.ts. */
export type Plan = { harness: string; /** Without one, the agent's own setting holds. */ model?: string; effort?: string; project: string; newWorktree: boolean; message: string; when: string }
/** note says why a run was skipped or failed. */
export type Run = { at: string; state: 'starting' | 'started' | 'skipped' | 'failed'; session?: string; note?: string }
/** due is missing while paused. Runs are newest first. */
export type Schedule = Plan & { id: string; paused: boolean; due?: string; requested: boolean; runs: Run[] }

const ofSchedule = (id: string, step = ''): string => `/api/schedules/${encodeURIComponent(id)}${step && `/${step}`}`
export const loadSchedules = async (): Promise<Schedule[]> => (await call('/api/schedules')).json()
export const addSchedule = async (plan: Plan): Promise<void> => void (await call('/api/schedules', post(plan)))
export const editSchedule = async (id: string, plan: Plan): Promise<void> =>
  void (await call(ofSchedule(id), { ...post(plan), method: 'PUT' }))
export const changeSchedule = async (id: string, step: 'run' | 'pause' | 'resume' | 'remove'): Promise<void> =>
  void (await (step === 'remove' ? call(ofSchedule(id), { method: 'DELETE' }) : call(ofSchedule(id, step), { method: 'POST' })))

const withPath = (url: string, path: string): string => `${url}?path=${encodeURIComponent(path)}`

// The owner may take a while to find the folder.
const CHOOSE_TIMEOUT = 600_000
/** Opens the Mac's window to choose a folder and adds it. Returns its path, or nothing when cancelled. */
export const addProject = async (): Promise<string | undefined> => {
  const response = await call('/api/projects', { method: 'POST' }, CHOOSE_TIMEOUT)
  return response.status === 204 ? undefined : (await response.json()).path
}
export const removeProject = async (path: string): Promise<void> =>
  void (await call(withPath('/api/projects', path), { method: 'DELETE' }))

/** What every agent of a project is told when it starts. */
export type Context = { instructions: string; files: { name: string; size: number }[] }
const ofReference = (project: string, name: string): string => `/api/context/file?${new URLSearchParams({ path: project, name })}`
export const loadContext = async (project: string): Promise<Context> => (await call(withPath('/api/context', project))).json()
export const saveInstructions = async (project: string, instructions: string): Promise<void> =>
  void (await call(withPath('/api/context', project), { ...post({ instructions }), method: 'PUT' }))
export const addReference = async (project: string, file: File): Promise<void> =>
  void (await call(ofReference(project, file.name), { method: 'PUT', body: file }, UPLOAD_TIMEOUT))
export const removeReference = async (project: string, name: string): Promise<void> =>
  void (await call(ofReference(project, name), { method: 'DELETE' }))

export const folderName = (path: string): string => path.split('/').filter(Boolean).at(-1) ?? path

/** A file or folder of a project. Its path starts at the project's folder. */
export type Entry = { name: string; path: string; folder: boolean; ignored: boolean }
/** cut is true when only the start is given. */
export type Text = { content: string; cut: boolean }
/** kind is git's letter, with ? for a new file and U for a conflict. */
export type Change = { path: string; from?: string; kind: string }
export type Changes = {
  repository: boolean
  branch: string
  upstream: string
  ahead: number
  behind: number
  staged: Change[]
  unstaged: Change[]
  /** How many changes were left out. */
  more: number
}
export type Check = { name: string; workflow: string; state: 'passed' | 'failed' | 'running' | 'skipped'; url: string }
export type PullRequest = { number: number; title: string; url: string; state: string; isDraft: boolean; reviewDecision: string; mergeable: string }
export type Report = { pullRequest: PullRequest | null; checks: Check[] }

const ofSession = async <T>(name: string, what: string, query: Record<string, string> = {}): Promise<T> =>
  (await call(`/api/sessions/${encodeURIComponent(name)}/${what}?${new URLSearchParams(query)}`)).json()

// These read the folder in which a session works.
export const listFiles = (session: string, path: string): Promise<Entry[]> => ofSession(session, 'files', { path })
export const readFile = (session: string, path: string): Promise<Text> => ofSession(session, 'file', { path })
export const searchFiles = (session: string, query: string): Promise<Entry[]> => ofSession(session, 'search', { query })
export const loadChanges = (session: string): Promise<Changes> => ofSession(session, 'changes')
export const loadDiff = (session: string, { path, from = '', kind }: Change, staged: boolean): Promise<Text> =>
  ofSession(session, 'diff', { path, from, kind, staged: String(staged) })
export const loadChecks = (session: string): Promise<Report> => ofSession(session, 'checks')

/** Gives the agent a whole message, as if it was typed and sent in its terminal. */
export const sendMessage = async (session: string, text: string): Promise<void> =>
  void (await call(`/api/sessions/${encodeURIComponent(session)}/messages`, post({ text })))

// A commit can run the project's own tests first, and a push can be large.
const STEP_TIMEOUT = 300_000
export type Step = 'stage' | 'unstage' | 'commit' | 'push' | 'pull'
/** Does one step of source control and returns the new state. No paths means all files. */
export const changeSource = async (session: string, step: Step, body: { paths?: string[]; message?: string } = {}): Promise<Changes> =>
  (await call(`/api/sessions/${encodeURIComponent(session)}/changes/${step}`, post(body), STEP_TIMEOUT)).json()

export const explain = (e: unknown): string =>
  e instanceof TypeError || (e as Error).name === 'TimeoutError' ? 'Cannot reach the Mac.' : (e as Error).message
