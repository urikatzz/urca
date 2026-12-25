package server

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/coder/websocket"

	"urca/internal/session"
)

const (
	maxMessage = 1 << 20
	// Output that arrives within this time travels together. A redraw is many
	// small writes, and sending each one alone is slow on a phone connection.
	batchWindow  = 8 * time.Millisecond
	maxPending   = 1 << 20
	writeTimeout = 15 * time.Second
	pingEvery    = 25 * time.Second
	// How long output must pause before asking tmux who handles scrolling.
	settleTime = 250 * time.Millisecond
)

// viewerMessage is what the browser sends. Terminal output goes the other way
// as binary messages, and control messages go as JSON text.
type viewerMessage struct {
	Type  string `json:"type"`
	Data  string `json:"data"`
	Cols  int    `json:"cols"`
	Rows  int    `json:"rows"`
	Lines int    `json:"lines"`
	// Attachments are names that the server gave when they were uploaded.
	Attachments []string `json:"attachments"`
}

type controlMessage struct {
	Type       string `json:"type"`
	OwnsScroll bool   `json:"ownsScroll"`
	Error      string `json:"error,omitempty"`
}

func (s *server) terminal(w http.ResponseWriter, r *http.Request) {
	cols, _ := strconv.Atoi(r.URL.Query().Get("cols")) // The host replaces invalid sizes.
	rows, _ := strconv.Atoi(r.URL.Query().Get("rows"))
	term, err := s.sessions.Attach(r.Context(), r.PathValue("name"), cols, rows)
	if err != nil {
		fail(w, r, err)
		return
	}
	defer term.Close()
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		// Access.Network has already compared the full origin with the allowed ones.
		InsecureSkipVerify: true,
		CompressionMode:    websocket.CompressionContextTakeover,
	})
	if err != nil {
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(maxMessage)
	v := &viewer{conn: conn, term: term, output: newBatch(), attachments: s.catalog.Attachments}
	v.serve(r.Context(), rows)
}

// viewer connects one browser to one terminal.
type viewer struct {
	conn        *websocket.Conn
	term        session.Terminal
	output      *batch
	attachments Attachments
}

func (v *viewer) serve(ctx context.Context, rows int) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	v.sendHistory(ctx, rows)
	var tasks sync.WaitGroup
	for _, task := range []func(context.Context){v.readTerminal, v.writeOutput, v.keepAlive} {
		tasks.Go(func() {
			defer cancel()
			task(ctx)
		})
	}
	v.readBrowser(ctx)
	cancel()
	_ = v.term.Close() // Unblocks readTerminal.
	v.output.close()
	tasks.Wait()
	_ = v.conn.Close(websocket.StatusNormalClosure, "")
}

// sendHistory fills the browser's scrollback, then pushes it above the screen
// that tmux is about to draw.
func (v *viewer) sendHistory(ctx context.Context, rows int) {
	history, err := v.term.History(ctx)
	if err != nil {
		log.Printf("read history: %v", err)
	}
	if len(history) == 0 {
		return
	}
	for range min(max(rows-1, 0), 300) { // The cursor is already on a new line.
		history = append(history, '\r', '\n')
	}
	_ = v.write(ctx, websocket.MessageBinary, history) // A broken connection ends serve anyway.
}

func (v *viewer) readTerminal(context.Context) {
	buf := make([]byte, 32<<10)
	for {
		n, err := v.term.Read(buf)
		if n > 0 && !v.output.add(buf[:n]) {
			return
		}
		if err != nil {
			return
		}
	}
}

func (v *viewer) writeOutput(ctx context.Context) {
	var lastSent time.Time
	settled := time.NewTimer(settleTime)
	defer settled.Stop()
	var known *bool
	for {
		select {
		case <-ctx.Done():
			return
		case <-settled.C:
			known = v.reportScrolling(ctx, known)
		case <-v.output.ready:
			// The first bytes after a pause are usually an echo, so send them at once.
			if time.Since(lastSent) < 2*batchWindow {
				time.Sleep(batchWindow)
			}
			if v.write(ctx, websocket.MessageBinary, v.output.take()) != nil {
				return
			}
			lastSent = time.Now()
			settled.Reset(settleTime)
		}
	}
}

func (v *viewer) reportScrolling(ctx context.Context, known *bool) *bool {
	owns, err := v.term.OwnsScroll(ctx)
	if err != nil || (known != nil && *known == owns) {
		return known
	}
	v.control(ctx, controlMessage{Type: "mode", OwnsScroll: owns})
	return &owns
}

func (v *viewer) keepAlive(ctx context.Context) {
	ticker := time.NewTicker(pingEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			pingCtx, cancel := context.WithTimeout(ctx, writeTimeout)
			err := v.conn.Ping(pingCtx)
			cancel()
			if err != nil {
				return
			}
		}
	}
}

func (v *viewer) readBrowser(ctx context.Context) {
	for {
		kind, data, err := v.conn.Read(ctx)
		if err != nil {
			return
		}
		var m viewerMessage
		if kind != websocket.MessageText || json.Unmarshal(data, &m) != nil {
			continue
		}
		if err := v.handle(ctx, m); err != nil {
			log.Printf("terminal %s: %v", m.Type, err)
			v.control(ctx, controlMessage{Type: "error", Error: "The Mac could not do that: " + m.Type})
		}
	}
}

func (v *viewer) handle(ctx context.Context, m viewerMessage) error {
	switch m.Type {
	case "input":
		_, err := v.term.Write([]byte(m.Data))
		return err
	case "submit":
		var attached []session.Attachment
		for _, name := range m.Attachments {
			found, err := v.attachments.Find(name)
			if err != nil {
				v.control(ctx, controlMessage{Type: "error", Error: err.Error()})
				return nil
			}
			attached = append(attached, found)
		}
		if err := v.term.Submit(ctx, m.Data, attached...); err != nil {
			return err
		}
		v.control(ctx, controlMessage{Type: "submitted"})
		return nil
	case "use":
		return v.term.Use(ctx)
	case "resize":
		return v.term.Resize(m.Cols, m.Rows)
	case "scroll":
		return v.term.Scroll(ctx, m.Lines)
	case "ping":
		v.control(ctx, controlMessage{Type: "pong"})
	}
	return nil
}

func (v *viewer) control(ctx context.Context, m controlMessage) {
	data, err := json.Marshal(m)
	if err != nil {
		return
	}
	_ = v.write(ctx, websocket.MessageText, data) // A broken connection ends serve anyway.
}

func (v *viewer) write(ctx context.Context, kind websocket.MessageType, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	return v.conn.Write(ctx, kind, data)
}

// batch collects output until the connection can take it. When it is full the
// terminal waits, so a slow phone cannot use up memory.
type batch struct {
	mu     sync.Mutex
	space  *sync.Cond
	data   []byte
	closed bool
	ready  chan struct{}
}

func newBatch() *batch {
	b := &batch{ready: make(chan struct{}, 1)}
	b.space = sync.NewCond(&b.mu)
	return b
}

func (b *batch) add(p []byte) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	for len(b.data) > maxPending && !b.closed {
		b.space.Wait()
	}
	if b.closed {
		return false
	}
	b.data = append(b.data, p...)
	select {
	case b.ready <- struct{}{}:
	default:
	}
	return true
}

func (b *batch) take() []byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	data := b.data
	b.data = nil
	b.space.Signal()
	return data
}

func (b *batch) close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed = true
	b.space.Broadcast()
}
