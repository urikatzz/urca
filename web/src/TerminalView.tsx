import { useEffect, useRef, useState, type ReactNode } from 'react'
import type { Session } from './api'
import type { Status } from './connection'
import { Icon } from './Icon'
import { Screen } from './screen'

// Drawn arrows, because Android's own are tiny.
const KEYS: { label: ReactNode; name: string; data: string }[] = [
  { label: 'Esc', name: 'Escape', data: '\x1b' },
  { label: 'Tab', name: 'Tab', data: '\t' },
  { label: <><Icon name="shift" />Tab</>, name: 'Shift Tab', data: '\x1b[Z' },
  { label: <Icon name="up" />, name: 'Up', data: '\x1b[A' },
  { label: <Icon name="down" />, name: 'Down', data: '\x1b[B' },
  { label: <Icon name="left" />, name: 'Left', data: '\x1b[D' },
  { label: <Icon name="right" />, name: 'Right', data: '\x1b[C' },
  { label: 'Enter', name: 'Enter', data: '\r' },
  { label: '^C', name: 'Control C', data: '\x03' },
]

const STATUS: Record<Status, string> = { open: '', connecting: 'Reconnecting…', gone: 'This session has ended.' }

type Props = {
  session: Session
  harnessName: string
  /** The bar above the terminal. */
  children: ReactNode
}

export function TerminalView({ session, harnessName, children }: Props) {
  const holder = useRef<HTMLDivElement>(null)
  const box = useRef<HTMLTextAreaElement>(null)
  const screen = useRef<Screen>(null)
  const sending = useRef<string>(null)
  const [status, setStatus] = useState<Status>('connecting')
  const [atBottom, setAtBottom] = useState(true)
  const [error, setError] = useState('')
  const isShell = session.harness === 'terminal'
  const prompt = isShell ? 'Type a command' : `Message ${harnessName}`
  const draftKey = `urca-draft-${session.name}`
  const [draft, setDraft] = useState(() => localStorage.getItem(draftKey) ?? '')

  useEffect(() => {
    if (draft) localStorage.setItem(draftKey, draft)
    else localStorage.removeItem(draftKey)
  }, [draft, draftKey])

  useEffect(() => {
    const element = holder.current!
    const current = new Screen(element, session.name, {
      status: setStatus,
      atBottom: setAtBottom,
      tap: () => box.current?.focus(),
      error: (message) => {
        sending.current = null
        setError(message)
      },
      // Clear the box only once the Mac has the text, and only if it was not edited since.
      submitted: () => {
        const sent = sending.current
        sending.current = null
        setDraft((now) => (now === sent ? '' : now))
      },
    })
    screen.current = current
    // With a real keyboard, a shell is typed into directly.
    if (isShell && matchMedia('(pointer: fine)').matches) current.focus()
    let width = element.clientWidth
    const observer = new ResizeObserver(() => {
      // The on-screen keyboard only changes the height. Resizing then would make
      // the CLI redraw everything, so keep the size and show the part in use.
      const keyboardOpen = document.activeElement?.matches('textarea') && matchMedia('(pointer: coarse)').matches
      if (keyboardOpen && element.clientWidth === width) {
        current.keepVisible()
        return
      }
      width = element.clientWidth
      current.fit()
    })
    observer.observe(element.parentElement!)
    return () => {
      observer.disconnect()
      current.dispose()
    }
  }, [session.name, isShell])

  const send = (): void => {
    if (sending.current !== null) return
    setError('')
    if (screen.current?.submit(draft)) sending.current = draft
    else setError('Not connected. Your text is kept here.')
  }

  return (
    <section className="view">
      {children}
      {STATUS[status] && <p className="notice" role="status">{STATUS[status]}</p>}
      {error && <p className="notice error" role="alert">{error}</p>}
      <div className="screen-frame">
        <div className="screen" ref={holder} />
        {!atBottom && (
          <button className="latest" onClick={() => { screen.current?.scrollToBottom(); setAtBottom(true) }}>↓ Latest</button>
        )}
      </div>
      <div className="keys">
        {KEYS.map((key) => (
          // Keep the focus where it is, so the phone keyboard stays as it was.
          <button key={key.name} aria-label={key.name} onPointerDown={(e) => e.preventDefault()} onClick={() => screen.current?.type(key.data)}>
            {key.label}
          </button>
        ))}
      </div>
      <form className="composer" onSubmit={(e) => { e.preventDefault(); send() }}>
        <textarea
          ref={box}
          id={`message-${session.name}`}
          rows={1}
          value={draft}
          placeholder={prompt}
          aria-label={prompt}
          onChange={(e) => {
            // In an empty box the phone's Enter key answers the agent's question.
            if (draft === '' && e.target.value === '\n') screen.current?.type('\r')
            else setDraft(e.target.value)
          }}
          onKeyDown={(e) => {
            if (e.key !== 'Enter' || e.shiftKey || e.nativeEvent.isComposing || matchMedia('(pointer: coarse)').matches) return
            e.preventDefault()
            send()
          }}
        />
        <button type="submit" aria-label="Send" onPointerDown={(e) => e.preventDefault()}><Icon name="up" /></button>
      </form>
    </section>
  )
}
