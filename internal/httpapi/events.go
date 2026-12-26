package httpapi

import (
	"bytes"
	"net/http"
	"sync"
	"time"

	"llmcake/internal/jsonx"
)

const (
	maxEventSubs        = 32
	eventChannelBufSize = 8
	defaultKeepalive    = 25 * time.Second
)

type liveEvent struct {
	Kind     string `json:"kind"`
	CakeName string `json:"cake_name,omitempty"`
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
