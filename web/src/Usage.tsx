import { useEffect, useState } from 'react'
import { loadUsage } from './api'
import { Badge } from './Badge'
import { left, level, resetTime, windowName, type Account } from './limits'

const REFRESH = 120_000

type Props = {
  /** False while the list is hidden, so that nothing is asked then. */
  visible: boolean
  harnessName(id: string): string
}

/** What is left of the owner's plans. */
export function Usage({ visible, harnessName }: Props) {
  const [accounts, setAccounts] = useState<Account[]>([])
  useEffect(() => {
    if (!visible) return
    // The last values stay when the Mac cannot be reached. The list reports that.
    const read = (): void => void (document.visibilityState === 'visible' && loadUsage().then(setAccounts, () => undefined))
    read()
    const timer = setInterval(read, REFRESH)
    document.addEventListener('visibilitychange', read)
    return () => {
      clearInterval(timer)
      document.removeEventListener('visibilitychange', read)
    }
  }, [visible])
  if (accounts.length === 0) return null
  const now = new Date()
  return (
    <section className="usage" aria-label="Plan limits">
      {accounts.map((a) => (
        <div key={a.harness} className="account">
          <Badge harness={a.harness} name={harnessName(a.harness)} />
          {a.windows.length === 0 && <p className="hint">Could not read the {harnessName(a.harness)} limits.</p>}
          {a.windows.map((w) => {
            const percent = left(w)
            const reset = resetTime(w, now)
            return (
              <div key={windowName(w)} className={`limit ${level(percent)}`}>
                <span><small>{windowName(w)}</small><b>{percent}% left</b></span>
                <meter min={0} max={100} value={percent} aria-label={`${harnessName(a.harness)}, ${windowName(w)}: ${percent}% left`} />
                {reset && <small><span className="word">Resets </span>{reset}</small>}
              </div>
            )
          })}
        </div>
      ))}
    </section>
  )
}
