// Package event provides the event bus for agent coordination.
// Agents publish findings and subscribe to events from other agents,
// enabling cross-domain awareness and collaboration.
package event

import (
	"sync"
	"time"
)

// Type identifies the kind of event.
type Type string

const (
	TypeSecurityFinding    Type = "security.finding"
	TypeCostAnomaly        Type = "cost.anomaly"
	TypeArchitectureIssue  Type = "architecture.issue"
	TypeCapacityWarning    Type = "capacity.warning"
	TypeIncidentDetected   Type = "incident.detected"
	TypeRemediationApplied Type = "remediation.applied"
)

// Event is a message that agents publish and subscribe to.
type Event struct {
	ID        string         // unique event ID
	Type      Type           // event type
	Source    string         // which agent published this
	Severity  string         // critical, high, medium, low, info
	Resource  string         // affected resource
	Data      map[string]any // event-specific data
	Time      time.Time      // when the event occurred
}

// Handler is a function that processes an event.
type Handler func(Event)

// Bus is a simple in-process event bus for agent coordination.
// In production, this could be backed by NATS, Redis, or Kafka.
type Bus struct {
	mu       sync.RWMutex
	handlers map[Type][]Handler
}

// NewBus creates a new event bus.
func NewBus() *Bus {
	return &Bus{
		handlers: make(map[Type][]Handler),
	}
}

// Subscribe registers a handler for a specific event type.
func (b *Bus) Subscribe(eventType Type, handler Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[eventType] = append(b.handlers[eventType], handler)
}

// Publish sends an event to all subscribed handlers.
func (b *Bus) Publish(e Event) {
	b.mu.RLock()
	handlers := b.handlers[e.Type]
	b.mu.RUnlock()

	for _, h := range handlers {
		go h(e)
	}
}
