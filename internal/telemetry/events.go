package telemetry

import (
	"sync"
	"time"
)

type Event struct {
	Name       string
	At         time.Time
	Attributes map[string]string
	Success    bool
	Duration   time.Duration
}

type EventLog struct {
	mu     sync.RWMutex
	events []Event
	limit  int
}

func NewEventLog(limit int) *EventLog {
	if limit <= 0 {
		limit = 256
	}
	return &EventLog{events: make([]Event, 0, limit), limit: limit}
}

func (log *EventLog) Append(event Event) {
	log.mu.Lock()
	defer log.mu.Unlock()
	if len(log.events) >= log.limit {
		copy(log.events, log.events[1:])
		log.events = log.events[:log.limit-1]
	}
	if event.At.IsZero() {
		event.At = time.Now()
	}
	log.events = append(log.events, event)
}

func (log *EventLog) All() []Event {
	log.mu.RLock()
	defer log.mu.RUnlock()
	return append([]Event(nil), log.events...)
}

func (log *EventLog) ByName(name string) []Event {
	filtered := make([]Event, 0)
	for _, event := range log.All() {
		if event.Name == name {
			filtered = append(filtered, event)
		}
	}
	return filtered
}

func (log *EventLog) SuccessCount() int {
	count := 0
	for _, event := range log.All() {
		if event.Success {
			count++
		}
	}
	return count
}

func (log *EventLog) FailureCount() int {
	return len(log.All()) - log.SuccessCount()
}

func (log *EventLog) DurationTotal() time.Duration {
	var total time.Duration
	for _, event := range log.All() {
		total += event.Duration
	}
	return total
}

func (log *EventLog) Clear() {
	log.mu.Lock()
	defer log.mu.Unlock()
	log.events = log.events[:0]
}
