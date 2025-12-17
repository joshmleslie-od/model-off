package config

import (
	"flag"
	"fmt"
	"os"
)

// Config holds all CLI configuration
type Config struct {
	Models      string
	System      string
	Temperature float64
	MaxTokens   int
	APIKey      string
}

// Parse parses CLI flags and environment variables
func Parse() (*Config, error) {
	cfg := &Config{}

	flag.StringVar(&cfg.Models, "models", "", "Comma-separated model list (e.g., opus@4.5,sonnet@4.5)")
	flag.StringVar(&cfg.System, "system", "", "System prompt applied to both models")
	flag.Float64Var(&cfg.Temperature, "temperature", 1.0, "Sampling temperature (0.0-1.0)")
	flag.IntVar(&cfg.MaxTokens, "max-tokens", 4096, "Maximum response tokens")

	flag.Parse()

	cfg.APIKey = os.Getenv("ANTHROPIC_API_KEY")
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("ANTHROPIC_API_KEY environment variable is required")
	}

	if cfg.Temperature < 0 || cfg.Temperature > 1 {
		return nil, fmt.Errorf("temperature must be between 0.0 and 1.0")
	}

	if cfg.MaxTokens < 1 {
		return nil, fmt.Errorf("max-tokens must be positive")
	}

	return cfg, nil
}
