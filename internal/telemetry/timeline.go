package telemetry

import (
	"sync"
	"time"
)

type Event struct {
	At      time.Time `json:"at"`
	Kind    string    `json:"kind"`
	Subject string    `json:"subject"`
	Detail  string    `json:"detail"`
}
type Timeline struct {
	mu     sync.RWMutex
	events []Event
}

func New() *Timeline { return &Timeline{events: make([]Event, 0, 128)} }
func (t *Timeline) Record(kind, subject, detail string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.events = append(t.events, Event{At: time.Now().UTC(), Kind: kind, Subject: subject, Detail: detail})
}
func (t *Timeline) Count(kind string) int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	total := 0
	for _, event := range t.events {
		if event.Kind == kind {
			total++
		}
	}
	return total
}
func (t *Timeline) Recent(limit int) []Event {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if limit <= 0 {
		return []Event{}
	}
	start := len(t.events) - limit
	if start < 0 {
		start = 0
	}
	return append([]Event(nil), t.events[start:]...)
}
func (t *Timeline) Subject(id string) []Event {
	t.mu.RLock()
	defer t.mu.RUnlock()
	items := []Event{}
	for _, event := range t.events {
		if event.Subject == id {
			items = append(items, event)
		}
	}
	return items
}
