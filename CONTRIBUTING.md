# Contributing to swarmops

Thanks for your interest in contributing to swarmops.

## Getting Started

1. Fork the repository
2. Clone your fork: `git clone git@github.com:YOUR_USERNAME/swarmops.git`
3. Create a branch: `git checkout -b feature/your-feature`
4. Make your changes
5. Run tests: `go test -v -race ./...`
6. Commit and push
7. Open a pull request

## Development Setup

```bash
# Requirements
go 1.23+

# Build
go build ./...

# Test
go test -v -race ./...

# Lint (requires golangci-lint)
golangci-lint run
```

## What to Work On

Check the [Issues](https://github.com/shakilbd009/swarmops/issues) page. Issues labeled `good first issue` are a great starting point.

## Guidelines

- Follow Go conventions (`gofmt`, `go vet`, `golangci-lint`)
- Write tests for new functionality
- Keep PRs focused — one feature or fix per PR
- Update documentation if your change affects the API or user-facing behavior

## Architecture

The codebase is organized around these core abstractions:

- **Agent** (`pkg/agent/`) — observe/decide/act loop for a focused responsibility
- **Orchestrator** (`pkg/orchestrator/`) — manages agent lifecycle and coordination
- **Provider** (`pkg/provider/`) — cloud-specific implementations
- **Event Bus** (`pkg/event/`) — inter-agent communication
- **Config** (`pkg/config/`) — configuration loading and validation

When adding a new agent, implement the `agent.Agent` interface and register it with the orchestrator.

When adding a new cloud provider, implement the `provider.Provider` interface.
