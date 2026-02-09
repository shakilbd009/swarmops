package event

import (
	"sync"
	"testing"
	"time"
)

func TestBusPublishSubscribe(t *testing.T) {
	bus := NewBus()

	var received []Event
	var mu sync.Mutex

	bus.Subscribe(TypeSecurityFinding, func(e Event) {
		mu.Lock()
		received = append(received, e)
		mu.Unlock()
	})

	bus.Publish(Event{
		ID:       "test-1",
		Type:     TypeSecurityFinding,
		Source:   "security-sentinel",
		Severity: "HIGH",
		Resource: "sg-12345",
		Time:     time.Now(),
	})

	// Give the goroutine time to process.
	time.Sleep(50 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()

	if len(received) != 1 {
		t.Fatalf("expected 1 event, got %d", len(received))
	}

	if received[0].ID != "test-1" {
		t.Errorf("expected event ID %q, got %q", "test-1", received[0].ID)
	}
}

func TestBusNoSubscribers(t *testing.T) {
	bus := NewBus()

	// Should not panic when publishing with no subscribers.
	bus.Publish(Event{
		Type:   TypeCostAnomaly,
		Source: "cost-oracle",
	})
}

func TestBusMultipleSubscribers(t *testing.T) {
	bus := NewBus()

	var count int
	var mu sync.Mutex

	for range 3 {
		bus.Subscribe(TypeSecurityFinding, func(_ Event) {
			mu.Lock()
			count++
			mu.Unlock()
		})
	}

	bus.Publish(Event{Type: TypeSecurityFinding})

	time.Sleep(50 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()

	if count != 3 {
		t.Errorf("expected 3 handlers called, got %d", count)
	}
}
