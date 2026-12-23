import { useEffect, useRef } from 'react'
import { folderName, type Session } from './api'
import { Icon } from './Icon'
import { SessionLabel } from './SessionLabel'

type Props = {
  current: Session
  /** All sessions of the project, oldest first, so that tabs do not move. */
  tabs: Session[]
  harnessName(id: string): string
  onBack(): void
  onSwitch(name: string): void
  onAdd(): void
  onStop(): void
  /** Only given when there is room for another pane. */
  onSplit?(): void
  /** Only given when there is more than one pane. */
  onHide?(): void
  /** Only given on a phone, where the panel has no place of its own. */
  onPanel?(): void
}

export function TabBar({ current, tabs, harnessName, onBack, onSwitch, onAdd, onStop, onSplit, onHide, onPanel }: Props) {
  const active = useRef<HTMLDivElement>(null)
  const bar = useRef<HTMLElement>(null)
  useEffect(() => {
    // Also after a split or a new tab, which leave less room for this one.
    const observer = new ResizeObserver(() => void active.current?.scrollIntoView({ block: 'nearest', inline: 'center' }))
    observer.observe(bar.current!)
    return () => observer.disconnect()
  }, [current.name, tabs.length])
  const project = folderName(current.project)
  const agent = harnessName(current.harness)

  return (
    <header className="bar">
      <button className="back" onClick={onBack} aria-label={`Back to projects from ${project}`}><Icon name="back" /><span>{project}</span></button>
      <strong className="where">{project}</strong>
      <nav ref={bar} className="tabs" aria-label={`Sessions in ${project}`}>
        {tabs.map((tab) => {
          const isCurrent = tab.name === current.name
          return (
            <div key={tab.name} ref={isCurrent ? active : undefined} className={isCurrent ? 'tab current' : 'tab'}>
              <button aria-current={isCurrent} onClick={() => !isCurrent && onSwitch(tab.name)}>
                <SessionLabel session={tab} harnessName={harnessName(tab.harness)} />
              </button>
              {isCurrent && <button className="stop" aria-label={`Stop ${agent}`} onClick={() => confirm(`Stop ${agent} in ${project}?`) && onStop()}><Icon name="close" /></button>}
            </div>
          )
        })}
      </nav>
      <button className="square" onClick={onAdd} aria-label={`New session in ${project}`}><Icon name="add" /></button>
      {onPanel && <button className="square" onClick={onPanel} aria-label="Files, changes and checks"><Icon name="panel" /></button>}
      {onSplit && <button className="quiet" onClick={onSplit} aria-label="Split"><Icon name="split" /><span className="word">Split</span></button>}
      {onHide && <button className="quiet" onClick={onHide}>Hide</button>}
    </header>
  )
}
