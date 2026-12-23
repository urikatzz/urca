import { useCallback, useEffect, useState } from 'react'
import { AddProject } from './AddProject'
import { launch, loadState, removeProject, removeWorktree, SignedOut, stop, type Place, type Session, type State } from './api'
import { close, MOST_PANES, NOTHING, open, replace, split } from './layout'
import { NewSession } from './NewSession'
import { Icon } from './Icon'
import { ProjectList } from './ProjectList'
import { SignIn } from './SignIn'
import { TabBar } from './TabBar'
import { TerminalView } from './TerminalView'
import { Usage } from './Usage'
import { useLayout } from './useLayout'
import { useWide } from './useWide'

const REFRESH = 3_000

export function App() {
  const [state, setState] = useState<State>()
  const [signedOut, setSignedOut] = useState(false)
  /** Why the Mac cannot be reached. It goes away by itself. */
  const [error, setError] = useState('')
  /** The outcome of something the owner did. It stays until it is tapped. */
  const [message, setMessage] = useState('')
  const [adding, setAdding] = useState(false)
  /** The project to start another session in. */
  const [startingIn, setStartingIn] = useState('')
  const [layout, changeLayout] = useLayout()
  const wide = useWide()

  const report = useCallback((e: unknown, show: (text: string) => void): void => {
    if (e instanceof SignedOut) setSignedOut(true)
    else show(e instanceof TypeError || (e as Error).name === 'TimeoutError' ? 'Cannot reach the Mac.' : (e as Error).message)
  }, [])

  const refresh = useCallback(async (): Promise<void> => {
    try {
      setState(await loadState())
      setSignedOut(false)
      setError('')
    } catch (e) {
      report(e, setError)
    }
  }, [report])

  useEffect(() => {
    void refresh()
    const whenVisible = (): void => void (document.visibilityState === 'visible' && refresh())
    const timer = setInterval(whenVisible, REFRESH)
    document.addEventListener('visibilitychange', whenVisible)
    return () => {
      clearInterval(timer)
      document.removeEventListener('visibilitychange', whenVisible)
    }
  }, [refresh])

  if (signedOut) return <SignIn onDone={() => void refresh()} />
  if (!state) return <p className="loading">{error || 'Connecting to your Mac…'}</p>

  const attempt = async (action: () => Promise<void>): Promise<void> => {
    setMessage('')
    try {
      await action()
    } catch (e) {
      report(e, setMessage)
    }
  }
  const start = (harness: string, project: string, place: Place): Promise<void> =>
    attempt(async () => {
      const created = await launch({ harness, project, ...place })
      await refresh()
      changeLayout((now) => open(now, created.name))
    })
  const tabsOf = (project: string): Session[] =>
    state.sessions.filter((s) => s.project === project).sort((a, b) => a.startedAt.localeCompare(b.startedAt) || a.name.localeCompare(b.name))
  /** Stops a session and shows the tab next to it. */
  const end = ({ name, project }: Session, pane: number): Promise<void> =>
    attempt(async () => {
      const tabs = tabsOf(project)
      const at = tabs.findIndex((s) => s.name === name)
      const next = [...tabs.slice(0, at).reverse(), ...tabs.slice(at + 1)].find((s) => !layout.panes.includes(s.name))
      await stop(name)
      changeLayout((now) => replace(now, pane, next?.name))
      await refresh()
    })
  const deleteWorktree = (path: string): void =>
    void attempt(async () => {
      const kept = await removeWorktree(path)
      if (kept) setMessage(`Worktree deleted. Its branch ${kept} is kept, because it has commits that are not merged.`)
      await refresh()
    })
  const harnessName = (id: string): string => state.harnesses.find((h) => h.id === id)?.name ?? id

  const find = (name: string) => state.sessions.find((s) => s.name === name)
  // A phone shows one terminal at a time, whatever the address says.
  const panes = layout.panes.map((name, index) => ({ session: find(name), index })).filter((p) => wide || p.index === layout.focus)
  const viewing = panes.some((p) => p.session)

  return (
    <div className={viewing ? 'app viewing' : 'app'}>
      <aside>
        <header>
          <img src="/icon.svg" alt="" width="32" height="32" />
          <h1>Urca</h1>
          <button onClick={() => setAdding(true)}><Icon name="add" />Add project</button>
        </header>
        {error && <p className="notice error" role="alert">{error}</p>}
        <Usage visible={wide || !viewing} harnessName={harnessName} />
        <ProjectList
          state={state}
          shown={layout.panes}
          onOpen={(name) => changeLayout((now) => open(now, name))}
          onStart={setStartingIn}
        />
      </aside>
      <main data-panes={panes.length}>
        {panes.map(({ session, index }) => {
          const focus = (): void => changeLayout((now) => (now.focus === index ? now : { ...now, focus: index }))
          const several = panes.length > 1
          const closePane = several ? () => changeLayout((now) => close(now, index)) : undefined
          return (
            <div key={session?.name ?? `empty-${index}`} className={several && index === layout.focus ? 'pane focused' : 'pane'} onPointerDownCapture={focus} onFocusCapture={focus}>
              {session ? (
                <TerminalView session={session} harnessName={harnessName(session.harness)}>
                  <TabBar
                    current={session}
                    tabs={tabsOf(session.project)}
                    harnessName={harnessName}
                    onBack={() => changeLayout(() => NOTHING)}
                    onSwitch={(name) => changeLayout((now) => open({ ...now, focus: index }, name))}
                    onAdd={() => setStartingIn(session.project)}
                    onStop={() => void end(session, index)}
                    onSplit={wide && panes.length < MOST_PANES ? () => changeLayout(split) : undefined}
                    onHide={closePane}
                  />
                </TerminalView>
              ) : (
                <div className="empty">
                  <img src="/icon.svg" alt="" width="72" height="72" />
                  <p>Choose a session on the left, or a project to start one.</p>
                  {closePane && <button onClick={closePane}>Close this pane</button>}
                </div>
              )}
            </div>
          )
        })}
      </main>
      {message && <button className="message" role="alert" aria-live="assertive" onClick={() => setMessage('')}>{message}<span aria-hidden="true"><Icon name="close" /></span></button>}
      {startingIn && (
        <NewSession
          state={state}
          project={startingIn}
          onLaunch={(harness, place) => start(harness, startingIn, place)}
          onRemoveWorktree={(path) => { setStartingIn(''); deleteWorktree(path) }}
          onRemoveProject={() => { setStartingIn(''); void attempt(async () => { await removeProject(startingIn); await refresh() }) }}
          onClose={() => setStartingIn('')}
        />
      )}
      {adding && <AddProject listed={state.projects.map((p) => p.path)} onAdded={refresh} onStart={(path) => { setAdding(false); setStartingIn(path) }} onClose={() => setAdding(false)} />}
    </div>
  )
}
