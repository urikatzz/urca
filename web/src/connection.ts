export type Status = 'connecting' | 'open' | 'gone'

type Handlers = {
  output(data: Uint8Array): void
  /** A new connection redraws everything, so the old screen must go first. */
  restart(): void
  status(status: Status): void
  ownsScroll(owns: boolean): void
  submitted(): void
  error(message: string): void
}

type Outgoing =
  | { type: 'input'; data: string }
  | { type: 'submit'; data: string; attachments: string[] }
  | { type: 'resize'; cols: number; rows: number }
  | { type: 'scroll'; lines: number }
  | { type: 'ping' | 'use' }

const FIRST_RETRY = 300
const LAST_RETRY = 5_000
const PROBE_TIMEOUT = 2_500

/** One viewer of a session. It reconnects by itself until it is closed. */
export class Connection {
  private socket?: WebSocket
  private retry = FIRST_RETRY
  private timer?: number
  private probe?: number
  private closed = false

  constructor(
    private readonly name: string,
    private size: { cols: number; rows: number },
    private readonly on: Handlers,
  ) {
    document.addEventListener('visibilitychange', this.wake)
    window.addEventListener('online', this.wake)
    this.open()
  }

  /** Returns false when offline, so that the caller can keep the text. */
  send(message: Outgoing): boolean {
    if (this.socket?.readyState !== WebSocket.OPEN) return false
    this.socket.send(JSON.stringify(message))
    return true
  }

  resize(cols: number, rows: number): void {
    if (cols === this.size.cols && rows === this.size.rows) return
    this.size = { cols, rows }
    this.send({ type: 'resize', cols, rows })
  }

  close(): void {
    this.closed = true
    document.removeEventListener('visibilitychange', this.wake)
    window.removeEventListener('online', this.wake)
    this.drop()
  }

  private open(): void {
    this.drop()
    this.on.status('connecting')
    const { cols, rows } = this.size
    const base = location.origin.replace(/^http/, 'ws')
    const socket = new WebSocket(
      `${base}/api/sessions/${encodeURIComponent(this.name)}/terminal?cols=${cols}&rows=${rows}`,
    )
    socket.binaryType = 'arraybuffer'
    this.socket = socket
    socket.onopen = () => {
      this.retry = FIRST_RETRY
      this.on.restart()
      this.on.status('open')
      // The size may have changed while connecting.
      this.send({ type: 'resize', ...this.size })
    }
    socket.onmessage = (event) => this.receive(event.data)
    socket.onclose = () => void this.reconnect()
  }

  private receive(data: ArrayBuffer | string): void {
    window.clearTimeout(this.probe)
    if (typeof data !== 'string') {
      this.on.output(new Uint8Array(data))
      return
    }
    const message = JSON.parse(data)
    if (message.type === 'mode') this.on.ownsScroll(message.ownsScroll)
    if (message.type === 'submitted') this.on.submitted()
    if (message.type === 'error') this.on.error(message.error)
  }

  private async reconnect(): Promise<void> {
    if (this.closed) return
    this.on.status('connecting')
    if (await this.sessionIsGone()) {
      this.on.status('gone')
      return
    }
    if (this.closed) return
    this.timer = window.setTimeout(() => this.open(), this.retry)
    this.retry = Math.min(this.retry * 2, LAST_RETRY)
  }

  private async sessionIsGone(): Promise<boolean> {
    try {
      const response = await fetch('/api/state', { signal: AbortSignal.timeout(5_000) })
      if (!response.ok) return response.status === 401
      const state: { sessions: { name: string }[] } = await response.json()
      return !state.sessions.some((s) => s.name === this.name)
    } catch {
      return false
    }
  }

  /**
   * Phones drop sockets in the background without saying so. On return, ask for
   * an answer and reconnect at once if none comes.
   */
  private readonly wake = (): void => {
    if (this.closed || document.visibilityState !== 'visible') return
    if (!this.send({ type: 'ping' })) {
      if (this.socket?.readyState !== WebSocket.CONNECTING) this.open()
      return
    }
    window.clearTimeout(this.probe)
    this.probe = window.setTimeout(() => this.open(), PROBE_TIMEOUT)
  }

  private drop(): void {
    window.clearTimeout(this.timer)
    window.clearTimeout(this.probe)
    if (!this.socket) return
    this.socket.onopen = this.socket.onmessage = this.socket.onclose = null
    this.socket.close()
    this.socket = undefined
  }
}
