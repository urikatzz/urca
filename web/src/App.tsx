import { useCallback, useEffect, useState } from 'react'
import { addProject, explain, folderName, launch, loadState, removeProject, removeWorktree, SignedOut, stop, type Place, type Session, type State } from './api'
import { areas, close, NOTHING, open, ownerOf, panesOf, place, replace } from './layout'
import { useDrag } from './drag'
import { DropZone } from './DropZone'
import { Dialog } from './Dialog'
import { NewSession } from './NewSession'
import { Icon } from './Icon'
import { ProjectList } from './ProjectList'
import { Resizer } from './Resizer'
import { PanelTabs, SidePanel } from './SidePanel'
import { Schedules } from './Schedules'
import { SignIn } from './SignIn'
import { appColumns, DEFAULTS, LIMITS, shares, type Tab } from './sizes'
import { TabBar } from './TabBar'
import { TerminalView } from './TerminalView'
import { Usage } from './Usage'
import { useLayout } from './useLayout'
import { usePanelKeys } from './usePanelKeys'
import { useSizes } from './useSizes'
import { useWide } from './useWide'

const REFRESH = 3_000

export function App() {
  const [state, setState] = useState<State>()
  const [signedOut, setSignedOut] = useState(false)
  /** Why the Mac cannot be reached. It goes away by itself. */
  const [error, setError] = useState('')
  /** The outcome of something the owner did. It stays until it is tapped. */
  const [message, setMessage] = useState('')
  /** The window to choose a folder is open on the Mac. */
  const [choosing, setChoosing] = useState(false)
  /** The project to start another session in. */
  const [startingIn, setStartingIn] = useState('')
  const [layout, changeLayout] = useLayout()
  const wide = useWide()
  /** The session whose tab is being dragged. */
  const [dragged, setDragged] = useDrag()
  const [sizes, resize] = useSizes()
  /** The panel of a phone, which covers the terminal. */
  const [sheet, setSheet] = useState(false)
  const [scheduling, setScheduling] = useState(false)
  const showTab = useCallback((tab: Tab): void => resize({ tab, panelOpen: true }), [resize])
  usePanelKeys(sizes, resize, wide)

  const report = useCallback((e: unknown, show: (text: string) => void): void => {
    if (e instanceof SignedOut) setSignedOut(true)
    else show(explain(e))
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
  const choose = async (): Promise<void> => {
    setChoosing(true)
    await attempt(async () => {
      const path = await addProject()
      if (!path) return
      await refresh()
      setStartingIn(path)
    })
    setChoosing(false)
  }
  const start = (harness: string, project: string, place: Place): Promise<void> =>
    attempt(async () => {
      const created = await launch({ harness, project, ...place })
      await refresh()
      changeLayout((now) => open(now, created.name))
    })
  const onScreen = panesOf(layout)
  const tabsOf = (project: string): Session[] =>
    state.sessions.filter((s) => s.project === project).sort((a, b) => a.startedAt.localeCompare(b.startedAt) || a.name.localeCompare(b.name))
  /** The sessions on screen. A phone shows one pane, which then has all tabs. */
  const visible = wide ? onScreen : [onScreen[layout.focus] ?? '']
  /** The tabs of the pane that shows a session. Each session is a tab in one pane only. */
  const tabsWith = ({ name, project }: Session): Session[] => {
    const tabs = tabsOf(project)
    const fronts = visible.filter((front) => tabs.some((s) => s.name === front))
    return tabs.filter((s) => ownerOf(layout, s.name, fronts) === name)
  }
  /** The tab next to a session in its pane. */
  const nextTo = (session: Session): string | undefined => {
    const tabs = tabsWith(session)
    const at = tabs.findIndex((s) => s.name === session.name)
    return (tabs[at - 1] ?? tabs[at + 1])?.name
  }
  /** Stops a session and shows the tab next to it. */
  const end = (session: Session, pane: number): Promise<void> =>
    attempt(async () => {
      const next = nextTo(session)
      await stop(session.name)
      changeLayout((now) => replace(now, pane, next))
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
  const places = areas(layout)
  const panes = onScreen.map((name, index) => ({ session: find(name), index })).filter((p) => wide || p.index === layout.focus)
  const viewing = panes.some((p) => p.session)

  /** The panel follows the pane in use. */
  const inUse = find(onScreen[layout.focus] ?? '') ?? panes.find((p) => p.session)?.session
  const twoColumns = wide && layout.columns.length > 1
  /** The columns with one pane above another. */
  const stacked = wide ? layout.columns.flatMap((column, x) => (column.length > 1 ? [x] : [])) : []
  const area = wide
    ? { gridTemplateColumns: twoColumns ? shares(sizes.column) : undefined, gridTemplateRows: stacked.length > 0 ? shares(sizes.row) : undefined }
    : undefined
  const middle = twoColumns ? `${sizes.column * 100}%` : '100%'
  const moving = wide && dragged ? find(dragged) : undefined

  return (
    <div className={viewing ? 'app viewing' : 'app'} style={wide ? { gridTemplateColumns: appColumns(sizes) } : undefined}>
      {wide && sizes.listHidden && (
        <div className="rail">
          <button className="square" title="Show projects" aria-label="Show projects" onClick={() => resize({ listHidden: false })}><Icon name="sidebar" /></button>
        </div>
      )}
      {!(wide && sizes.listHidden) && <aside>
        <header>
          <img src="/icon.svg" alt="" width="32" height="32" />
          <h1>Urca</h1>
          {state.atMac && <button aria-label="Add project" disabled={choosing} onClick={() => void choose()}><Icon name="add" /><span>Add<span className="word"> project</span></span></button>}
          {wide && <button className="square" title="Hide projects" aria-label="Hide projects" onClick={() => resize({ listHidden: true })}><Icon name="sidebar" /></button>}
        </header>
        {error && <p className="notice error" role="alert">{error}</p>}
        <Usage visible={wide || !viewing} harnessName={harnessName} />
        <button className="project" onClick={() => setScheduling(true)}><Icon name="clock" /><strong>Schedules</strong><Icon name="go" /></button>
        <ProjectList
          state={state}
          shown={onScreen}
          onOpen={(name) => changeLayout((now) => open(now, name))}
          onDrag={wide ? setDragged : undefined}
          onStart={setStartingIn}
        />
      </aside>}
      <main style={area}>
        {panes.map(({ session, index }) => {
          const focus = (): void => changeLayout((now) => (now.focus === index ? now : { ...now, focus: index }))
          const several = panes.length > 1
          const closePane = several ? () => changeLayout((now) => close(now, index)) : undefined
          return (
            <div key={session?.name ?? `empty-${index}`} className={several && index === layout.focus ? 'pane focused' : 'pane'} style={wide ? places[index] : undefined} onPointerDownCapture={focus} onFocusCapture={focus}>
              {session ? (
                <TerminalView session={session} harnessName={harnessName(session.harness)}>
                  <TabBar
                    current={session}
                    tabs={tabsWith(session)}
                    harnessName={harnessName}
                    onBack={() => changeLayout(() => NOTHING)}
                    onSwitch={(name) => changeLayout((now) => open({ ...now, focus: index }, name))}
                    onAdd={() => setStartingIn(session.project)}
                    onStop={() => void end(session, index)}
                    onDrag={wide ? setDragged : undefined}
                    onPanel={wide ? undefined : () => setSheet(true)}
                  />
                </TerminalView>
              ) : (
                <div className="empty">
                  <img src="/icon.svg" alt="" width="72" height="72" />
                  <p>Choose a session on the left, or a project to start one.</p>
                  {closePane && <button onClick={closePane}>Close this pane</button>}
                </div>
              )}
              {moving && (
                <DropZone
                  result={(side) => place(layout, moving.name, index, side, nextTo(moving))}
                  onDrop={(next) => { setDragged(''); changeLayout(() => next) }}
                />
              )}
            </div>
          )
        })}
        {twoColumns && (
          <Resizer
            label="Width of the panes" axis="x" value={sizes.column} limits={LIMITS.column} step={0.02}
            style={{ left: `${sizes.column * 100}%` }}
            measure={(p, box) => (p.clientX - box.left) / box.width}
            onChange={(column) => resize({ column })} onReset={() => resize({ column: DEFAULTS.column })}
          />
        )}
        {stacked.length > 0 && (
          <Resizer
            label="Height of the panes" axis="y" value={sizes.row} limits={LIMITS.row} step={0.02}
            style={{
              top: `${sizes.row * 100}%`,
              left: stacked[0] === 1 ? middle : 0,
              width: stacked.length === 2 || !twoColumns ? '100%' : stacked[0] === 1 ? `calc(100% - ${middle})` : middle,
            }}
            measure={(p, box) => (p.clientY - box.top) / box.height}
            onChange={(row) => resize({ row })} onReset={() => resize({ row: DEFAULTS.row })}
          />
        )}
      </main>
      {wide && (sizes.panelOpen
        ? <SidePanel key={inUse?.worktree || inUse?.project} session={inUse} harnessName={harnessName} tab={sizes.tab} onTab={showTab} onHide={() => resize({ panelOpen: false })} />
        : <div className="rail"><PanelTabs onTab={showTab} /></div>)}
      {wide && !sizes.listHidden && (
        <Resizer
          label="Width of the projects" axis="x" value={sizes.list} limits={LIMITS.list} step={16}
          style={{ left: `min(${sizes.list}px, 35vw)` }}
          measure={(p, box) => p.clientX - box.left}
          onChange={(list) => resize({ list })} onReset={() => resize({ list: DEFAULTS.list })}
        />
      )}
      {wide && sizes.panelOpen && (
        <Resizer
          label="Width of the side panel" axis="x" value={sizes.panel} limits={LIMITS.panel} step={-16}
          style={{ left: `calc(100% - min(${sizes.panel}px, 40vw))` }}
          measure={(p, box) => box.right - p.clientX}
          onChange={(panel) => resize({ panel })} onReset={() => resize({ panel: DEFAULTS.panel })}
        />
      )}
      {sheet && !wide && inUse && (
        <Dialog title={folderName(inUse.worktree || inUse.project)} className="tall" onClose={() => setSheet(false)}>
          <SidePanel key={inUse.worktree || inUse.project} session={inUse} harnessName={harnessName} tab={sizes.tab} onTab={showTab} />
        </Dialog>
      )}
      {message && <button className="message" role="alert" aria-live="assertive" onClick={() => setMessage('')}>{message}<span aria-hidden="true"><Icon name="close" /></span></button>}
      {scheduling && (
        <Schedules
          state={state}
          project={inUse?.project}
          onOpen={(name) => { setScheduling(false); changeLayout((now) => open(now, name)) }}
          onClose={() => setScheduling(false)}
        />
      )}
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
    </div>
  )
}
