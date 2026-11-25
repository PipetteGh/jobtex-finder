package agents

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/jobtex-finder/backend/internal/db"
)

// ActivityEvent represents a real-time execution event streamed over SSE to dashboards.
type ActivityEvent struct {
	ID        string         `json:"id"`
	Timestamp time.Time      `json:"timestamp"`
	TaskID    string         `json:"task_id,omitempty"`
	WorkerID  string         `json:"worker_id,omitempty"`
	AgentRole string         `json:"agent_role"`
	EventType string         `json:"event_type"`
	Severity  string         `json:"severity"` // info, success, warning, error
	Message   string         `json:"message"`
	Data      map[string]any `json:"data,omitempty"`
}

// EventHub broadcasts live execution activity over SSE and optionally bridges Redis Pub/Sub.
type EventHub struct {
	mu      sync.RWMutex
	subs    map[string]chan ActivityEvent
	history []ActivityEvent
	maxHist int
	store   *db.Store
}

func NewEventHub(store *db.Store) *EventHub {
	return &EventHub{
		subs:    map[string]chan ActivityEvent{},
		history: make([]ActivityEvent, 0, 200),
		maxHist: 300,
		store:   store,
	}
}

// Publish records an event into history, PostgreSQL worker_traces (if task-scoped), Redis Pub/Sub (if configured), and all SSE listeners.
func (h *EventHub) Publish(ctx context.Context, ev ActivityEvent) {
	if ev.ID == "" {
		ev.ID = uuid.NewString()
	}
	if ev.Timestamp.IsZero() {
		ev.Timestamp = time.Now().UTC()
	}
	if ev.Severity == "" {
		ev.Severity = "info"
	}

	h.mu.Lock()
	h.history = append(h.history, ev)
	if len(h.history) > h.maxHist {
		h.history = h.history[len(h.history)-h.maxHist:]
	}
	for _, ch := range h.subs {
		select {
		case ch <- ev:
		default:
		}
	}
	h.mu.Unlock()

	if h.store != nil && ev.TaskID != "" {
		var intentID *string
		if id, ok := ev.Data["intent_id"].(string); ok && id != "" {
			intentID = &id
		}
		_, _ = h.store.Pool.Exec(ctx, `
			INSERT INTO worker_traces (task_id, intent_id, worker_id, agent_role, event_type, message, data)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
		`, ev.TaskID, intentID, nonEmpty(ev.WorkerID, ev.AgentRole), ev.AgentRole, ev.EventType, ev.Message, nonNilMap(ev.Data))
	}
	if h.store != nil && h.store.Redis != nil {
		if b, err := json.Marshal(ev); err == nil {
			_ = h.store.Redis.Publish(ctx, "jobtex:events", b).Err()
		}
	}
}

// Subscribe creates a buffered channel receiving live ActivityEvents plus an unsubscribe closure.
func (h *EventHub) Subscribe() (<-chan ActivityEvent, func()) {
	id := uuid.NewString()
	ch := make(chan ActivityEvent, 128)
	h.mu.Lock()
	h.subs[id] = ch
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		delete(h.subs, id)
		close(ch)
		h.mu.Unlock()
	}
}

// Recent returns the most recent in-memory activity events (newest last).
func (h *EventHub) Recent(limit int) []ActivityEvent {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if limit <= 0 || limit >= len(h.history) {
		out := make([]ActivityEvent, len(h.history))
		copy(out, h.history)
		return out
	}
	out := make([]ActivityEvent, limit)
	copy(out, h.history[len(h.history)-limit:])
	return out
}

func nonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func nonNilMap(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}
