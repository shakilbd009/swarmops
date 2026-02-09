// Package orchestrator manages the lifecycle and scheduling of agents.
// It starts, stops, and coordinates the agent swarm.
package orchestrator

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/shakilbd009/swarmops/pkg/agent"
	"github.com/shakilbd009/swarmops/pkg/event"
)

// Orchestrator manages a swarm of agents.
type Orchestrator struct {
	agents  map[string]agent.Agent
	bus     *event.Bus
	logger  *slog.Logger
	mu      sync.RWMutex
}

// New creates a new Orchestrator.
func New(opts ...Option) *Orchestrator {
	o := &Orchestrator{
		agents: make(map[string]agent.Agent),
		bus:    event.NewBus(),
		logger: slog.Default(),
	}
	for _, opt := range opts {
		opt(o)
	}
	return o
}

// Option configures the Orchestrator.
type Option func(*Orchestrator)

// WithLogger sets a custom logger.
func WithLogger(l *slog.Logger) Option {
	return func(o *Orchestrator) {
		o.logger = l
	}
}

// WithBus sets a custom event bus.
func WithBus(b *event.Bus) Option {
	return func(o *Orchestrator) {
		o.bus = b
	}
}

// Register adds an agent to the swarm.
func (o *Orchestrator) Register(a agent.Agent) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	if _, exists := o.agents[a.Name()]; exists {
		return fmt.Errorf("agent %q already registered", a.Name())
	}

	o.agents[a.Name()] = a
	o.logger.Info("agent registered", "agent", a.Name())
	return nil
}

// Bus returns the orchestrator's event bus for agent coordination.
func (o *Orchestrator) Bus() *event.Bus {
	return o.bus
}

// RunAgent executes a single agent's observe → decide → act loop.
func (o *Orchestrator) RunAgent(ctx context.Context, name string) ([]agent.Finding, error) {
	o.mu.RLock()
	a, exists := o.agents[name]
	o.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("agent %q not found", name)
	}

	o.logger.Info("running agent", "agent", name)
	findings, err := a.Run(ctx)
	if err != nil {
		o.logger.Error("agent failed", "agent", name, "error", err)
		return nil, err
	}

	o.logger.Info("agent completed", "agent", name, "findings", len(findings))

	// Publish findings as events for cross-agent awareness.
	for _, f := range findings {
		o.bus.Publish(event.Event{
			Type:     eventTypeForAgent(name),
			Source:   name,
			Severity: f.Severity.String(),
			Resource: f.Resource,
			Data: map[string]any{
				"description": f.Description,
				"remediation": f.Remediation,
			},
		})
	}

	return findings, nil
}

// RunAll executes all registered agents concurrently.
func (o *Orchestrator) RunAll(ctx context.Context) (map[string][]agent.Finding, error) {
	o.mu.RLock()
	agents := make(map[string]agent.Agent, len(o.agents))
	for k, v := range o.agents {
		agents[k] = v
	}
	o.mu.RUnlock()

	results := make(map[string][]agent.Finding)
	var mu sync.Mutex
	var wg sync.WaitGroup
	var firstErr error

	for name, a := range agents {
		wg.Add(1)
		go func(name string, a agent.Agent) {
			defer wg.Done()

			findings, err := o.RunAgent(ctx, name)
			mu.Lock()
			defer mu.Unlock()

			if err != nil && firstErr == nil {
				firstErr = err
			}
			if findings != nil {
				results[name] = findings
			}
		}(name, a)
	}

	wg.Wait()
	return results, firstErr
}

// Agents returns the names of all registered agents.
func (o *Orchestrator) Agents() []string {
	o.mu.RLock()
	defer o.mu.RUnlock()

	names := make([]string, 0, len(o.agents))
	for name := range o.agents {
		names = append(names, name)
	}
	return names
}

func eventTypeForAgent(name string) event.Type {
	switch name {
	case "security-sentinel":
		return event.TypeSecurityFinding
	case "cost-oracle":
		return event.TypeCostAnomaly
	case "architecture-strategist":
		return event.TypeArchitectureIssue
	case "capacity-planner":
		return event.TypeCapacityWarning
	default:
		return event.Type("agent." + name)
	}
}
