import { FitAddon } from '@xterm/addon-fit'
import { WebglAddon } from '@xterm/addon-webgl'
import { Terminal } from '@xterm/xterm'
import { Connection, type Status } from './connection'
import { screenText, type ScreenText } from './screenText'
import { touchHold } from './touchHold'
import { touchScroll } from './touchScroll'

const REMOTE_SCROLL_EVERY = 50

export type ScreenEvents = {
  status(status: Status): void
  submitted(): void
  error(message: string): void
  atBottom(atBottom: boolean): void
  /** The owner tapped the terminal on a touch screen. */
  tap(): void
  /** The owner held a finger on the terminal, to select in its text. */
  hold(text: ScreenText): void
}

/** The terminal picture of one session, joined to its connection. */
export class Screen {
  private readonly terminal: Terminal
  private readonly fitAddon = new FitAddon()
  private readonly connection: Connection
  private readonly stopHold: () => void
  private readonly stopTouch: () => void
  private readonly disposed = new AbortController()
  private readonly touch = matchMedia('(pointer: coarse)').matches
  private ownsScroll = false
  private waitingLines = 0
  /** How far the terminal is moved up while the phone keyboard is open. */
  private offset = 0
  /** True when the owner chose the offset by scrolling. */
  private panned = false
  private scrollTimer = 0

  constructor(
    private readonly element: HTMLElement,
    name: string,
    private readonly events: ScreenEvents,
  ) {
    this.terminal = new Terminal({
      fontFamily: 'ui-monospace, Menlo, "Roboto Mono", monospace',
      fontSize: window.innerWidth < 700 ? 12 : 13,
      scrollback: 10_000,
      cursorBlink: false,
      theme: { background: '#06141a', foreground: '#e6efec', cursor: '#ff7a59', selectionBackground: '#2f5f6b' },
    })
    this.terminal.loadAddon(this.fitAddon)
    this.terminal.open(element)
    if (this.touch) {
      // Android's keyboard sends the whole sentence again with each space, which
      // the terminal takes for new text. So typing goes to the message box.
      this.terminal.textarea!.disabled = true
      element.addEventListener('click', events.tap, { signal: this.disposed.signal })
    }
    // A session has the size of the device in use.
    const use = (): void => void this.connection.send({ type: 'use' })
    element.addEventListener('pointerdown', use, { signal: this.disposed.signal })
    window.addEventListener('focus', use, { signal: this.disposed.signal })
    this.useGraphicsCard()
    this.fitAddon.fit()
    this.connection = new Connection(name, { cols: this.terminal.cols, rows: this.terminal.rows }, {
      output: (data) => this.terminal.write(data, () => this.keepVisible()),
      restart: () => this.terminal.reset(),
      status: events.status,
      ownsScroll: (owns) => (this.ownsScroll = owns),
      submitted: events.submitted,
      error: events.error,
    })
    this.terminal.onData((data) => this.connection.send({ type: 'input', data }))
    const report = (): void => events.atBottom(this.scrolledToEnd() && !(this.panned && this.offset < this.lastOffset()))
    this.terminal.onScroll(report)
    this.terminal.attachCustomWheelEventHandler((event) => {
      if (!this.ownsScroll) return true
      this.scroll(event.deltaMode === WheelEvent.DOM_DELTA_PIXEL ? event.deltaY / this.lineHeight() : event.deltaY)
      return false
    })
    this.stopHold = touchHold(element, (y) => events.hold(screenText(this.terminal.buffer.active, this.rowAt(y))))
    this.stopTouch = touchScroll(element, () => this.lineHeight(), (lines) => {
      this.scroll(lines)
      report()
    })
  }

  /** Types keys as if they were pressed on the Mac. */
  type(data: string): boolean {
    this.scrollToBottom()
    return this.connection.send({ type: 'input', data })
  }

  /** Sends a whole message. Returns false when offline. */
  submit(text: string, attachments: string[]): boolean {
    this.scrollToBottom()
    return this.connection.send({ type: 'submit', data: text, attachments })
  }

  scrollToBottom(): void {
    this.terminal.scrollToBottom()
    this.panned = false
    this.keepVisible()
    this.events.atBottom(true)
  }

  focus(): void {
    this.terminal.focus()
  }

  /** Fills the frame and tells the Mac the new size. */
  fit(): void {
    this.element.style.height = `${this.frameHeight()}px`
    this.panned = false
    this.moveTo(0)
    this.fitAddon.fit()
    this.connection.resize(this.terminal.cols, this.terminal.rows)
  }

  /**
   * While the phone keyboard is open the frame is shorter than the terminal.
   * Moves the terminal up just enough to show its last written line.
   */
  keepVisible(): void {
    if (!this.panned) this.moveTo(this.lastOffset())
  }

  dispose(): void {
    window.clearTimeout(this.scrollTimer)
    this.disposed.abort()
    this.stopHold()
    this.stopTouch()
    this.connection.close()
    this.terminal.dispose()
  }

  private frameHeight(): number {
    return this.element.parentElement!.clientHeight
  }

  private scrolledToEnd(): boolean {
    const buffer = this.terminal.buffer.active
    return buffer.viewportY >= buffer.baseY
  }

  /** The offset that shows the last written line. It is 0 without a keyboard. */
  private lastOffset(): number {
    const hidden = this.element.clientHeight - this.frameHeight()
    if (hidden <= 0) return 0
    const used = (this.lastUsedRow() + 2) * this.lineHeight()
    return Math.min(hidden, Math.max(0, used - this.frameHeight()))
  }

  private moveTo(offset: number): void {
    this.offset = offset
    this.element.style.transform = offset ? `translateY(${-offset}px)` : ''
  }

  /**
   * Scrolls the part of the terminal that the phone keyboard hides, and returns
   * the lines that are left over.
   */
  private pan(lines: number): number {
    const last = this.lastOffset()
    // On the way down, the history comes before the end of the screen.
    if (last === 0 || (lines > 0 && !this.ownsScroll && !this.scrolledToEnd())) return lines
    const wanted = this.offset + lines * this.lineHeight()
    this.panned = true
    this.moveTo(Math.min(last, Math.max(0, wanted)))
    return Math.trunc((wanted - this.offset) / this.lineHeight())
  }

  private lastUsedRow(): number {
    const buffer = this.terminal.buffer.active
    let row = this.terminal.rows - 1
    while (row > buffer.cursorY && !buffer.getLine(buffer.viewportY + row)?.translateToString(true).trim()) row--
    return row
  }

  private lineHeight(): number {
    const screen = this.element.querySelector('.xterm-screen')
    return (screen?.clientHeight ?? 0) / this.terminal.rows || 16
  }

  /** The row of the buffer at a height on the page. */
  private rowAt(clientY: number): number {
    const top = this.element.querySelector('.xterm-screen')?.getBoundingClientRect().top ?? 0
    return this.terminal.buffer.active.viewportY + Math.floor((clientY - top) / this.lineHeight())
  }

  private scroll(wanted: number): void {
    const lines = this.pan(wanted)
    if (lines === 0) return
    if (!this.ownsScroll) {
      this.terminal.scrollLines(lines)
      return
    }
    // A full-screen CLI scrolls itself. Join steps so the Mac gets few messages.
    this.waitingLines += lines
    if (this.scrollTimer) return
    this.scrollTimer = window.setTimeout(() => {
      this.scrollTimer = 0
      const whole = Math.round(this.waitingLines)
      this.waitingLines = 0
      if (whole !== 0) this.connection.send({ type: 'scroll', lines: whole })
    }, REMOTE_SCROLL_EVERY)
  }

  private useGraphicsCard(): void {
    try {
      const webgl = new WebglAddon()
      webgl.onContextLoss(() => webgl.dispose()) // xterm.js then draws with the DOM.
      this.terminal.loadAddon(webgl)
    } catch {
      // No WebGL here: the DOM renderer stays in use.
    }
  }
}
