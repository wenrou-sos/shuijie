package store

import (
	"sync"
	"time"
)

type AuditEvent struct {
	At                          time.Time
	Kind, Entity, Actor, Detail string
}
type EventLog struct {
	mu    sync.RWMutex
	items []AuditEvent
}

func (l *EventLog) Append(e AuditEvent) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.items = append(l.items, e)
}
func (l *EventLog) List(entity string) []AuditEvent {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := []AuditEvent{}
	for _, e := range l.items {
		if entity == "" || e.Entity == entity {
			out = append(out, e)
		}
	}
	return out
}
func (l *EventLog) Since(at time.Time) []AuditEvent {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := []AuditEvent{}
	for _, e := range l.items {
		if !e.At.Before(at) {
			out = append(out, e)
		}
	}
	return out
}
