package agent

import (
	"context"
	"fmt"
	"time"

	"github.com/shakilbd009/swarmops/pkg/event"
	"github.com/shakilbd009/swarmops/pkg/provider"
)

// Base provides common functionality for all agents.
// Embed this in concrete agent implementations to get default behavior.
type Base struct {
	name        string
	description string
	trustLevel  TrustLevel
	provider    provider.Provider
	bus         *event.Bus
}

// BaseConfig holds configuration for creating a Base agent.
type BaseConfig struct {
	Name        string
	Description string
	TrustLevel  TrustLevel
	Provider    provider.Provider
	Bus         *event.Bus
}

// NewBase creates a new Base with the given configuration.
func NewBase(cfg BaseConfig) Base {
	return Base{
		name:        cfg.Name,
		description: cfg.Description,
		trustLevel:  cfg.TrustLevel,
		provider:    cfg.Provider,
		bus:         cfg.Bus,
	}
}

func (b *Base) Name() string        { return b.name }
func (b *Base) Description() string { return b.description }
func (b *Base) TrustLevel() TrustLevel { return b.trustLevel }
func (b *Base) Provider() provider.Provider { return b.provider }

// Publish sends an event to the event bus if one is configured.
func (b *Base) Publish(e event.Event) {
	if b.bus != nil {
		b.bus.Publish(e)
	}
}

// RunLoop executes the observe → decide → act pattern.
// Concrete agents should implement Observe, Decide, and Act,
// then call this from their Run method.
func RunLoop(ctx context.Context, a Agent) ([]Finding, error) {
	observations, err := a.Observe(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s observe: %w", a.Name(), err)
	}

	if len(observations) == 0 {
		return []Finding{{
			AgentName:   a.Name(),
			Severity:    SeverityInfo,
			Description: "No observations to analyze",
			Time:        time.Now(),
		}}, nil
	}

	decisions, err := a.Decide(ctx, observations)
	if err != nil {
		return nil, fmt.Errorf("%s decide: %w", a.Name(), err)
	}

	findings, err := a.Act(ctx, decisions)
	if err != nil {
		return nil, fmt.Errorf("%s act: %w", a.Name(), err)
	}

	return findings, nil
}
