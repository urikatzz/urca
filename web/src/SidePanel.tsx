import type { Session } from './api'
import { Checks } from './Checks'
import { Explorer } from './Explorer'
import { Icon, type IconName } from './Icon'
import { TABS, type Tab } from './sizes'
import { SourceControl } from './SourceControl'

const ABOUT: Record<Tab, { name: string; keys: string; icon: IconName }> = {
  explorer: { name: 'Explorer', keys: ' (⌘⇧E)', icon: 'files' },
  source: { name: 'Source Control', keys: ' (⌘⇧G)', icon: 'branch' },
  checks: { name: 'Checks', keys: '', icon: 'checks' },
}

/** The buttons of the panel. Without a current tab the panel is closed. */
export const PanelTabs = ({ current, onTab }: { current?: Tab; onTab(tab: Tab): void }) => (
  <>
    {TABS.map((tab) => {
      const { name, keys, icon } = ABOUT[tab]
      return (
        <button key={tab} className="square" title={name + keys} aria-label={name} aria-pressed={tab === current} onClick={() => onTab(tab)}>
          <Icon name={icon} />
        </button>
      )
    })}
  </>
)

type Props = {
  /** The session whose folder is shown. */
  session?: Session
  harnessName(id: string): string
  tab: Tab
  onTab(tab: Tab): void
  onHide?(): void
}

/** The files, changes and checks of the folder in which a session works. */
export function SidePanel({ session, harnessName, tab, onTab, onHide }: Props) {
  const Content = { explorer: Explorer, source: SourceControl, checks: Checks }[tab]
  return (
    <section className="panel" aria-label={ABOUT[tab].name}>
      <header>
        <PanelTabs current={tab} onTab={onTab} />
        {onHide && <button className="square hide" title="Hide panel" aria-label="Hide panel" onClick={onHide}><Icon name="panel" /></button>}
      </header>
      {session ? <Content session={session.name} folder={session.worktree || session.project} agent={session.harness === 'terminal' || session.ended ? '' : harnessName(session.harness)} /> : <p className="hint">Open a session to see the files of its project.</p>}
    </section>
  )
}
