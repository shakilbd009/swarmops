// Package config handles swarmops configuration loading and validation.
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config is the top-level swarmops configuration.
type Config struct {
	LLM       LLMConfig              `yaml:"llm"`
	Agents    map[string]AgentConfig  `yaml:"agents"`
	Providers map[string]ProviderConfig `yaml:"providers"`
	Events    EventConfig             `yaml:"events"`
}

// LLMConfig specifies which LLM backend to use.
type LLMConfig struct {
	Provider string `yaml:"provider"` // anthropic, openai, local
	Model    string `yaml:"model"`
	APIKey   string `yaml:"api_key"` // or use SWARMOPS_LLM_API_KEY env var
}

// AgentConfig configures an individual agent.
type AgentConfig struct {
	Enabled    bool   `yaml:"enabled"`
	Schedule   string `yaml:"schedule"`    // cron expression
	TrustLevel string `yaml:"trust_level"` // alert, remediate, auto
}

// ProviderConfig configures a cloud provider.
type ProviderConfig struct {
	Regions       []string `yaml:"regions"`
	Subscriptions []string `yaml:"subscriptions"` // Azure
	Projects      []string `yaml:"projects"`      // GCP
}

// EventConfig configures event output.
type EventConfig struct {
	Output     string `yaml:"output"`      // stdout, webhook, slack
	WebhookURL string `yaml:"webhook_url"`
}

// Load reads configuration from a YAML file.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	// Override API key from environment if set.
	if envKey := os.Getenv("SWARMOPS_LLM_API_KEY"); envKey != "" {
		cfg.LLM.APIKey = envKey
	}

	return &cfg, nil
}

// Default returns a sensible default configuration.
func Default() *Config {
	return &Config{
		LLM: LLMConfig{
			Provider: "anthropic",
			Model:    "claude-sonnet-4-5-20250929",
		},
		Agents: map[string]AgentConfig{
			"security-sentinel": {
				Enabled:    true,
				Schedule:   "*/30 * * * *",
				TrustLevel: "alert",
			},
		},
		Events: EventConfig{
			Output: "stdout",
		},
	}
}
