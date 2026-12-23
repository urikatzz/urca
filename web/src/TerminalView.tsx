import { useEffect, useRef, useState, type ReactNode } from 'react'
import type { Session } from './api'
import type { Status } from './connection'
import { Icon } from './Icon'
import { Screen } from './screen'
import { isComplete, suggest, type Suggestion } from './suggest'
import { Suggestions } from './Suggestions'
import { useCommands } from './useCommands'
import { usePictures } from './usePictures'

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

/** Dragging a border changes the size many times, and each one makes the agent redraw. */
const SETTLE = 120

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
  const sending = useRef<{ text: string; pictures: string[] }>(null)
  const chooser = useRef<HTMLInputElement>(null)
  const [status, setStatus] = useState<Status>('connecting')
  const [atBottom, setAtBottom] = useState(true)
  const [error, setError] = useState('')
  const isShell = session.harness === 'terminal'
  const prompt = isShell ? 'Type a command' : `Message ${harnessName}`
  const draftKey = `urca-draft-${session.name}`
  const [draft, setDraft] = useState(() => localStorage.getItem(draftKey) ?? '')
  /** The draft for which the owner chose or closed the suggestions. */
  const [settled, setSettled] = useState(draft)
  const [selected, setSelected] = useState(0)
  const isCommand = !isShell && /^\/\S*( \S*)?$/.test(draft)
  const commands = useCommands(session.name, isCommand)
  const suggestions = isCommand && draft !== settled ? suggest(draft, commands ?? []) : []
  const listId = `commands-${session.name}`
  const pictures = usePictures(session.name, setError)
  const { remove: removePictures } = pictures

  const edit = (text: string): void => {
    setDraft(text)
    setSelected(0)
  }
  const choose = ({ text }: Suggestion): void => {
    edit(text)
    // After a command with values, go on to suggest those.
    if (!text.endsWith(' ')) setSettled(text)
    box.current?.focus()
  }

  useEffect(() => {
    if (draft) localStorage.setItem(draftKey, draft)
    else localStorage.removeItem(draftKey)
  }, [draft, draftKey])

  // The screen lives longer than one render, so it reads the current function.
  const removeSent = useRef(removePictures)
  removeSent.current = removePictures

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
        if (!sent) return
        setDraft((now) => (now === sent.text ? '' : now))
        removeSent.current(sent.pictures)
      },
    })
    screen.current = current
    // With a real keyboard, a shell is typed into directly.
    if (isShell && matchMedia('(pointer: fine)').matches) current.focus()
    let width = element.clientWidth
    let settling = 0
    const observer = new ResizeObserver(() => {
      window.clearTimeout(settling)
      // The on-screen keyboard only changes the height. Resizing then would make
      // the CLI redraw everything, so keep the size and show the part in use.
      const keyboardOpen = document.activeElement?.matches('textarea') && matchMedia('(pointer: coarse)').matches
      if (keyboardOpen && element.clientWidth === width) {
        current.keepVisible()
        return
      }
      width = element.clientWidth
      settling = window.setTimeout(() => current.fit(), SETTLE)
    })
    observer.observe(element.parentElement!)
    return () => {
      observer.disconnect()
      window.clearTimeout(settling)
      current.dispose()
    }
  }, [session.name, isShell])

  const send = (): void => {
    if (sending.current !== null || pictures.uploading) return
    setError('')
    const names = pictures.list.map((p) => p.name!)
    if (screen.current?.submit(draft, names)) sending.current = { text: draft, pictures: pictures.list.map((p) => p.id) }
    else setError('Not connected. Your message is kept here.')
  }
  /** Takes pictures that were pasted or dropped. Returns false when there are none. */
  const take = (data: DataTransfer): boolean => {
    const files = [...data.files].filter((f) => f.type.startsWith('image/'))
    if (isShell || files.length === 0) return false
    setError('')
    pictures.add(files)
    box.current?.focus()
    return true
  }

  return (
    <section
      className="view"
      onPasteCapture={(e) => take(e.clipboardData) && e.preventDefault()}
      onDragOver={(e) => !isShell && e.dataTransfer.types.includes('Files') && e.preventDefault()}
      // Without this the browser would leave Urca and open the file.
      onDrop={(e) => { if (e.dataTransfer.types.includes('Files')) e.preventDefault(); take(e.dataTransfer) }}
    >
      {children}
      {STATUS[status] && <p className="notice" role="status">{STATUS[status]}</p>}
      {error && <p className="notice error" role="alert">{error}</p>}
      <div className="screen-frame">
        <div className="screen" ref={holder} />
        {!atBottom && (
          <button className="latest" onClick={() => { screen.current?.scrollToBottom(); setAtBottom(true) }}>↓ Latest</button>
        )}
        {(suggestions.length > 0 || (isCommand && !commands)) && (
          <Suggestions id={listId} items={suggestions} selected={selected} loading={!commands} onChoose={choose} />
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
      {pictures.list.length > 0 && (
        <ul className="pictures" aria-label="Pictures to send">
          {pictures.list.map((p, i) => (
            <li key={p.id} className={p.name ? '' : 'uploading'}>
              {p.thumbnail && <img src={p.thumbnail} alt={`Picture ${i + 1}`} />}
              {!p.name && <span role="status" aria-label="Uploading" />}
              <button aria-label={`Remove picture ${i + 1}`} onPointerDown={(e) => e.preventDefault()} onClick={() => pictures.remove([p.id])}><Icon name="close" /></button>
            </li>
          ))}
        </ul>
      )}
      <form className="composer" onSubmit={(e) => { e.preventDefault(); send() }}>
        {!isShell && (
          <>
            <input
              ref={chooser}
              id={`pictures-${session.name}`}
              type="file"
              accept="image/*"
              multiple
              hidden
              onChange={(e) => {
                setError('')
                pictures.add(e.target.files ?? [])
                e.target.value = '' // So that the same picture can be chosen again.
              }}
            />
            <button type="button" className="attach" aria-label="Add pictures" onClick={() => chooser.current?.click()}><Icon name="picture" /></button>
          </>
        )}
        <textarea
          ref={box}
          id={`message-${session.name}`}
          rows={1}
          value={draft}
          placeholder={prompt}
          aria-label={prompt}
          onChange={(e) => {
            // In an empty box the phone's Enter key answers the agent's question.
            if (draft === '' && pictures.list.length === 0 && e.target.value === '\n') screen.current?.type('\r')
            else edit(e.target.value)
          }}
          role="combobox"
          aria-expanded={suggestions.length > 0}
          aria-controls={listId}
          aria-activedescendant={suggestions.length > 0 ? `${listId}-${selected}` : undefined}
          autoCapitalize={draft.startsWith('/') ? 'none' : 'sentences'}
          onKeyDown={(e) => {
            if (suggestions.length > 0 && !e.nativeEvent.isComposing) {
              const step = { ArrowDown: 1, ArrowUp: -1 }[e.key]
              const accept = e.key === 'Tab' || (e.key === 'Enter' && !e.shiftKey && !isComplete(draft, suggestions))
              if (step) setSelected((selected + step + suggestions.length) % suggestions.length)
              if (accept) choose(suggestions[selected]!)
              if (e.key === 'Escape') setSettled(draft)
              if (step || accept || e.key === 'Escape') {
                e.preventDefault()
                return
              }
            }
            if (e.key !== 'Enter' || e.shiftKey || e.nativeEvent.isComposing || matchMedia('(pointer: coarse)').matches) return
            e.preventDefault()
            send()
          }}
        />
        <button type="submit" aria-label="Send" disabled={pictures.uploading} onPointerDown={(e) => e.preventDefault()}><Icon name="up" /></button>
      </form>
    </section>
  )
}
