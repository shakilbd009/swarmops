# swarmops

**Multi-agent AI system for infrastructure operations.**

> Your infrastructure team, automated.

swarmops deploys specialized AI agents that collaborate to operate your cloud infrastructure. Each agent has a focused responsibility — security, cost optimization, architecture review, capacity planning — and they coordinate autonomously to keep your infrastructure healthy.

This isn't a chatbot wrapper. These are real agents that observe your infrastructure, make decisions, and take action.

## Why

Platform engineering teams are drowning in operational work: cost reviews, security audits, drift detection, capacity planning. Most of this work follows patterns that can be encoded into autonomous agents.

swarmops gives you a team of AI agents that:
- **Observe** your infrastructure state across AWS, Azure, and GCP
- **Decide** what needs attention based on configurable policies
- **Act** by alerting, remediating, or escalating — depending on your trust level
- **Coordinate** with each other when issues span domains (e.g., a security finding that also affects cost)

## Agents

| Agent | What It Does | Status |
|-------|-------------|--------|
| **SecuritySentinel** | Monitors security posture, detects misconfigurations, suggests remediations | In Progress |
| **CostOracle** | Identifies waste, recommends right-sizing, tracks savings | Planned |
| **ArchitectureStrategist** | Reviews infrastructure changes, flags anti-patterns | Planned |
| **CapacityPlanner** | Predicts scaling needs, prevents over/under-provisioning | Planned |
| **IncidentResponder** | Triages alerts, correlates events, suggests root cause | Planned |

## Quick Start

```bash
# Install
go install github.com/shakilbd009/swarmops/cmd/swarmops@latest

# Configure (set your cloud credentials and LLM API key)
export SWARMOPS_LLM_API_KEY=your-api-key
export AWS_PROFILE=your-profile

# Run a single agent
swarmops run security-sentinel --provider aws --region us-east-1

# Run the full swarm
swarmops swarm --config swarmops.yaml
```

## Architecture

```
┌─────────────────────────────────────────────┐
│                Orchestrator                  │
│  (lifecycle, scheduling, agent coordination) │
└──────┬──────────┬──────────┬────────────────┘
       │          │          │
┌──────▼──┐ ┌────▼────┐ ┌──▼──────────┐
│ Security │ │  Cost   │ │ Architecture │  ...
│ Sentinel │ │ Oracle  │ │ Strategist   │
└──────┬──┘ └────┬────┘ └──┬──────────┘
       │          │          │
┌──────▼──────────▼──────────▼────────────────┐
│              Event Bus                       │
│  (agents publish findings, subscribe to      │
│   relevant events from other agents)         │
└──────┬──────────┬──────────┬────────────────┘
       │          │          │
┌──────▼──┐ ┌────▼────┐ ┌──▼──────┐
│   AWS   │ │  Azure  │ │   GCP   │
│ Provider│ │ Provider│ │ Provider│
└─────────┘ └─────────┘ └─────────┘
```

**Core abstractions:**
- **Agent** — observe/decide/act loop with a focused responsibility
- **Orchestrator** — manages agent lifecycle, scheduling, and coordination
- **Provider** — cloud-specific implementations (AWS, Azure, GCP)
- **Event Bus** — agents communicate findings and coordinate through events
- **LLM Backend** — pluggable AI reasoning (Claude API, OpenAI, local models)

## Example: SecuritySentinel

```go
package main

import (
	"context"
	"log"

	"github.com/shakilbd009/swarmops/pkg/agent"
	"github.com/shakilbd009/swarmops/pkg/provider/aws"
)

func main() {
	// Create an AWS provider
	p, err := aws.NewProvider(aws.WithRegion("us-east-1"))
	if err != nil {
		log.Fatal(err)
	}

	// Create and run the SecuritySentinel agent
	sentinel := agent.NewSecuritySentinel(p)
	findings, err := sentinel.Run(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	for _, f := range findings {
		log.Printf("[%s] %s: %s", f.Severity, f.Resource, f.Description)
	}
}
```

## Configuration

```yaml
# swarmops.yaml
llm:
  provider: anthropic  # anthropic | openai | local
  model: claude-sonnet-4-5-20250929

agents:
  security-sentinel:
    enabled: true
    schedule: "*/30 * * * *"  # every 30 minutes
    trust_level: alert  # alert | remediate | auto
  cost-oracle:
    enabled: true
    schedule: "0 9 * * *"  # daily at 9am
    trust_level: alert

providers:
  aws:
    regions: [us-east-1, us-west-2]
  azure:
    subscriptions: [sub-id-here]
  gcp:
    projects: [project-id-here]

events:
  output: stdout  # stdout | webhook | slack
```

## Roadmap

- [x] Core agent interface and lifecycle
- [x] Orchestrator with scheduling
- [x] Event bus for agent coordination
- [ ] SecuritySentinel agent (in progress)
- [ ] AWS provider
- [ ] CostOracle agent
- [ ] Azure provider
- [ ] GCP provider
- [ ] ArchitectureStrategist agent
- [ ] CapacityPlanner agent
- [ ] IncidentResponder agent
- [ ] K8s operator for running swarmops in-cluster
- [ ] Web dashboard for agent activity
- [ ] Slack/webhook integrations

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

Apache License 2.0. See [LICENSE](LICENSE) for details.
