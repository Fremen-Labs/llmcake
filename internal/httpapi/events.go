package httpapi

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"llmcake/internal/jsonx"
	"llmcake/internal/ledger"
)

const (
	maxEventSubs        = 32
	eventChannelBufSize = 8
	defaultKeepalive    = 25 * time.Second
)

type liveEvent struct {
	Kind     string `json:"kind"`
	CakeName string `json:"cake_name,omitempty"`
	BotID    string `json:"bot_id,omitempty"`
	BotName  string `json:"bot_name,omitempty"`
	Seq      uint64 `json:"seq,omitempty"`
}

// ledgerPollInterval is how often the server checks whether another process
// (the CLI, an MCP server, or a prompt hook writing the same home) appended a
// claim to the ledger, so open bakery pages still update in real time.
const ledgerPollInterval = time.Second

// ledgerWatch remembers the ledger file state the live event stream has
// already accounted for.
type ledgerWatch struct {
	mu      sync.Mutex
	started bool
	size    int64
	mod     time.Time
	seq     uint64
	count   int
}

type eventBroker struct {
	mu        sync.Mutex
	subs      map[chan []byte]struct{}
	maxSubs   int
	keepalive time.Duration
}

func newEventBroker() *eventBroker {
	return &eventBroker{
		subs:      make(map[chan []byte]struct{}),
		maxSubs:   maxEventSubs,
		keepalive: defaultKeepalive,
	}
}

func (b *eventBroker) subscribe() (chan []byte, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.subs) >= b.maxSubs {
		return nil, false
	}
	ch := make(chan []byte, eventChannelBufSize)
	b.subs[ch] = struct{}{}
	return ch, true
}

func (b *eventBroker) unsubscribe(ch chan []byte) {
	b.mu.Lock()
	delete(b.subs, ch)
	b.mu.Unlock()
}

func (b *eventBroker) count() int {
	b.mu.Lock()
	n := len(b.subs)
	b.mu.Unlock()
	return n
}

func (b *eventBroker) publish(ev liveEvent) {
	if b == nil {
		return
	}
	raw, err := jsonx.Encode(ev)
	if err != nil {
		return
	}
	payload := bytes.TrimSpace(raw)
	frame := make([]byte, 0, len(payload)+24)
	frame = append(frame, "event: update\ndata: "...)
	frame = append(frame, payload...)
	frame = append(frame, "\n\n"...)

	b.mu.Lock()
	for ch := range b.subs {
		select {
		case ch <- frame:
		default:
			// Drop for slow subscribers so mutations are never blocked.
		}
	}
	b.mu.Unlock()
}

// noteLedgerSeq records a claim this server just wrote and announced, so the
// ledger watcher does not announce it a second time.
func (s *Server) noteLedgerSeq(seq uint64) {
	s.ledger.mu.Lock()
	if seq > s.ledger.seq {
		s.ledger.seq = seq
		s.ledger.count++
	}
	s.ledger.mu.Unlock()
}

func (s *Server) ledgerPath() string {
	home := s.backend.Home()
	if home == "" {
		return ""
	}
	return filepath.Join(home, "ledger.jsonl")
}

// startLedgerWatch begins watching the ledger once, on the first SSE client.
func (s *Server) startLedgerWatch() {
	s.ledger.mu.Lock()
	if s.ledger.started || s.ledgerPath() == "" {
		s.ledger.mu.Unlock()
		return
	}
	s.ledger.started = true
	s.ledger.mu.Unlock()
	s.syncLedger(context.Background(), false)
	go func() {
		t := time.NewTicker(ledgerPollInterval)
		defer t.Stop()
		for range t.C {
			s.syncLedger(context.Background(), true)
		}
	}()
}

// syncLedger compares the ledger file with the last observed state. When it
// changed and holds claims newer than any this server announced, it publishes
// a "claim" event carrying the newest claim's cake and bot.
func (s *Server) syncLedger(ctx context.Context, announce bool) {
	path := s.ledgerPath()
	st, err := os.Stat(path)
	var size int64
	var mod time.Time
	if err == nil {
		size, mod = st.Size(), st.ModTime()
	}
	s.ledger.mu.Lock()
	unchanged := size == s.ledger.size && mod.Equal(s.ledger.mod)
	s.ledger.mu.Unlock()
	if unchanged {
		return
	}
	scan, err := ledger.Read(ctx, s.backend.Home())
	if err != nil {
		return
	}
	var newest ledger.Record
	for _, rec := range scan.Records {
		if rec.Seq >= newest.Seq {
			newest = rec
		}
	}
	s.ledger.mu.Lock()
	s.ledger.size, s.ledger.mod = size, mod
	fresh := newest.Seq > s.ledger.seq
	if fresh {
		s.ledger.seq = newest.Seq
	}
	s.ledger.count = len(scan.Records)
	s.ledger.mu.Unlock()
	if !announce || !fresh {
		return
	}
	bid, bname := normalizeBotIdentity(newest.BotID, newest.BotName)
	if newest.BotID == "" && newest.BotName == "" {
		bname = ""
	}
	s.broker.publish(liveEvent{Kind: "claim", CakeName: newest.CakeName, BotID: bid, BotName: bname, Seq: newest.Seq})
}

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeErr(w, http.StatusMethodNotAllowed, "method-not-allowed", "")
		return
	}
	if s.broker == nil {
		s.writeErr(w, http.StatusServiceUnavailable, "busy", "")
		return
	}
	ch, ok := s.broker.subscribe()
	if !ok {
		s.writeErr(w, http.StatusServiceUnavailable, "busy", "")
		return
	}
	defer s.broker.unsubscribe(ch)
	s.startLedgerWatch()

	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{})

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-store")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write([]byte(": connected\n\n")); err != nil {
		return
	}
	_ = rc.Flush()

	interval := s.broker.keepalive
	if interval <= 0 {
		interval = defaultKeepalive
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case frame := <-ch:
			if _, err := w.Write(frame); err != nil { // #nosec G705 -- JSON-encoded SSE frame with Content-Type text/event-stream
				return
			}
			_ = rc.Flush()
		case <-ticker.C:
			if _, err := w.Write([]byte(": ping\n\n")); err != nil {
				return
			}
			_ = rc.Flush()
		}
	}
}
