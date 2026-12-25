import { useEffect, useRef } from 'react'
import { Dialog } from './Dialog'
import type { ScreenText } from './screenText'

/**
 * The terminal is a picture, in which a phone cannot select. This shows its text
 * as ordinary text, so that the phone's own selection and Copy work. It does not
 * change while the agent goes on printing.
 */
export function SelectText({ text, onClose }: { text: ScreenText; onClose(): void }) {
  const pressed = useRef<HTMLElement>(null)
  useEffect(() => {
    // Newer browsers return a promise here, which React would take for a cleanup.
    void pressed.current?.scrollIntoView({ block: 'center' })
  }, [])
  return (
    <Dialog title="Select text" className="tall" onClose={onClose}>
      <p className="hint">Press and hold a word, then drag the handles.</p>
      <pre className="selectable" tabIndex={0}>{text.before}<mark ref={pressed}>{text.line}</mark>{text.after}</pre>
    </Dialog>
  )
}
