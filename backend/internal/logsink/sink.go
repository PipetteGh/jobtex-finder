package logsink

import (
	"io"
	"strings"
	"sync"
	"time"
)

// Entry is a single structured backend log line buffered for live UI inspection.
type Entry struct {
	Seq       int64     `json:"seq"`
	Timestamp time.Time `json:"timestamp"`
	Level     string    `json:"level"`
	Line      string    `json:"line"`
}

// Sink captures live backend log output into a ring buffer and fans out to SSE subscribers.
type Sink struct {
	mu      sync.RWMutex
	entries []Entry
	maxSize int
	seq     int64
	subs    map[int64]chan Entry
	nextSub int64
	mirror  io.Writer
}

func New(mirror io.Writer, maxSize int) *Sink {
	if maxSize <= 0 {
		maxSize = 500
	}
	return &Sink{
		entries: make([]Entry, 0, maxSize),
		maxSize: maxSize,
		subs:    map[int64]chan Entry{},
		mirror:  mirror,
	}
}

// Write implements io.Writer so Go's standard logger pipes directly into Sink and stdout.
func (s *Sink) Write(p []byte) (int, error) {
	if s.mirror != nil {
		_, _ = s.mirror.Write(p)
	}
	raw := strings.TrimSpace(string(p))
	if raw == "" {
		return len(p), nil
	}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		lvl := "info"
		low := strings.ToLower(line)
		if strings.Contains(low, "error") || strings.Contains(low, "fail") {
			lvl = "error"
		} else if strings.Contains(low, "warn") {
			lvl = "warn"
		}
		s.mu.Lock()
		s.seq++
		e := Entry{Seq: s.seq, Timestamp: time.Now().UTC(), Level: lvl, Line: line}
		s.entries = append(s.entries, e)
		if len(s.entries) > s.maxSize {
			s.entries = s.entries[len(s.entries)-s.maxSize:]
		}
		for _, ch := range s.subs {
			select {
			case ch <- e:
			default:
			}
		}
		s.mu.Unlock()
	}
	return len(p), nil
}

// Recent returns the last limit buffered log entries.
func (s *Sink) Recent(limit int) []Entry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit >= len(s.entries) {
		out := make([]Entry, len(s.entries))
		copy(out, s.entries)
		return out
	}
	out := make([]Entry, limit)
	copy(out, s.entries[len(s.entries)-limit:])
	return out
}

// Subscribe streams live backend log entries for SSE consumers.
func (s *Sink) Subscribe() (<-chan Entry, func()) {
	ch := make(chan Entry, 64)
	s.mu.Lock()
	s.nextSub++
	id := s.nextSub
	s.subs[id] = ch
	s.mu.Unlock()
	return ch, func() {
		s.mu.Lock()
		delete(s.subs, id)
		close(ch)
		s.mu.Unlock()
	}
}
