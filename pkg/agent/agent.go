// Package agent defines the core agent interface and types for swarmops.
// Every agent follows the observe → decide → act pattern.
package agent

import (
	"context"
	"time"
)

// Agent is the core interface that all swarmops agents implement.
// Each agent has a focused responsibility and operates autonomously.
type Agent interface {
	// Name returns the agent's identifier.
	Name() string

	// Description returns a human-readable description of what this agent does.
	Description() string

	// Observe gathers the current state from infrastructure providers.
	Observe(ctx context.Context) ([]Observation, error)

	// Decide analyzes observations and determines what actions to take.
	// This is where LLM reasoning happens.
	Decide(ctx context.Context, observations []Observation) ([]Decision, error)

	// Act executes the decisions, respecting the configured trust level.
	Act(ctx context.Context, decisions []Decision) ([]Finding, error)

	// Run executes the full observe → decide → act loop once.
	Run(ctx context.Context) ([]Finding, error)
}

// TrustLevel controls how much autonomy an agent has.
type TrustLevel int

const (
	// TrustAlert means the agent only reports findings. No automated action.
	TrustAlert TrustLevel = iota

	// TrustRemediate means the agent can suggest and queue remediations for approval.
	TrustRemediate

	// TrustAuto means the agent can take action autonomously within defined guardrails.
	TrustAuto
)

func (t TrustLevel) String() string {
	switch t {
	case TrustAlert:
		return "alert"
	case TrustRemediate:
		return "remediate"
	case TrustAuto:
		return "auto"
	default:
		return "unknown"
	}
}

// Observation represents a piece of infrastructure state gathered during the observe phase.
type Observation struct {
	Source    string            // which provider/service produced this
	Resource string            // the resource identifier (ARN, resource ID, etc.)
	Type     string            // the type of observation (security_group, instance, cost, etc.)
	Data     map[string]any    // the raw observation data
	Metadata map[string]string // additional context
	Time     time.Time         // when the observation was made
}

// Decision represents an agent's determination about what should happen.
type Decision struct {
	Action      string         // what action to take
	Resource    string         // which resource to act on
	Reason      string         // why this action was decided (LLM reasoning)
	Severity    Severity       // how critical is this
	Confidence  float64        // 0.0 to 1.0, how confident the agent is
	Remediation *Remediation   // optional: proposed fix
}

// Remediation represents a proposed fix for an issue.
type Remediation struct {
	Description string // human-readable description of the fix
	Command     string // the command or API call to execute
	Reversible  bool   // can this be undone
	Risk        string // what could go wrong
}

// Finding is the output of an agent's run — a complete record of what was found and done.
type Finding struct {
	AgentName   string    // which agent produced this
	Severity    Severity  // critical, high, medium, low, info
	Resource    string    // the affected resource
	Description string    // what was found
	Remediation string    // what should be done (or what was done)
	ActionTaken string    // what the agent actually did (if trust level allowed)
	Time        time.Time // when this finding was produced
}

// Severity represents the criticality of a finding.
type Severity int

const (
	SeverityInfo Severity = iota
	SeverityLow
	SeverityMedium
	SeverityHigh
	SeverityCritical
)

func (s Severity) String() string {
	switch s {
	case SeverityInfo:
		return "INFO"
	case SeverityLow:
		return "LOW"
	case SeverityMedium:
		return "MEDIUM"
	case SeverityHigh:
		return "HIGH"
	case SeverityCritical:
		return "CRITICAL"
	default:
		return "UNKNOWN"
	}
}
