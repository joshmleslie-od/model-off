package models

import (
	"fmt"
	"strings"
)

// Model represents a Claude model with its display name and API ID
type Model struct {
	Shorthand string // e.g., "opus@4.5"
	DisplayName string // e.g., "Opus 4.5"
	APIID     string // e.g., "claude-opus-4-5-20251101"
}

var registry = map[string]Model{
	"opus@4.5": {
		Shorthand:   "opus@4.5",
		DisplayName: "Opus 4.5",
		APIID:       "claude-opus-4-5-20251101",
	},
	"opus": {
		Shorthand:   "opus",
		DisplayName: "Opus 4.5",
		APIID:       "claude-opus-4-5-20251101",
	},
	"sonnet@4": {
		Shorthand:   "sonnet@4",
		DisplayName: "Sonnet 4",
		APIID:       "claude-sonnet-4-20250514",
	},
	"sonnet@3.5": {
		Shorthand:   "sonnet@3.5",
		DisplayName: "Sonnet 3.5",
		APIID:       "claude-3-5-sonnet-20241022",
	},
	"sonnet": {
		Shorthand:   "sonnet",
		DisplayName: "Sonnet 4",
		APIID:       "claude-sonnet-4-20250514",
	},
	"haiku@3.5": {
		Shorthand:   "haiku@3.5",
		DisplayName: "Haiku 3.5",
		APIID:       "claude-3-5-haiku-20241022",
	},
	"haiku": {
		Shorthand:   "haiku",
		DisplayName: "Haiku 3.5",
		APIID:       "claude-3-5-haiku-20241022",
	},
}

// Available returns all available model shorthands
func Available() []string {
	return []string{"opus@4.5", "opus", "sonnet@4", "sonnet@3.5", "sonnet", "haiku@3.5", "haiku"}
}

// Lookup finds a model by its shorthand
func Lookup(shorthand string) (Model, error) {
	shorthand = strings.ToLower(strings.TrimSpace(shorthand))
	if m, ok := registry[shorthand]; ok {
		return m, nil
	}
	return Model{}, fmt.Errorf("unknown model: %q (available: %s)", shorthand, strings.Join(Available(), ", "))
}

// Parse takes a comma-separated list of model shorthands and returns the models
func Parse(input string) ([]Model, error) {
	parts := strings.Split(input, ",")
	if len(parts) != 2 {
		return nil, fmt.Errorf("exactly 2 models required, got %d", len(parts))
	}

	models := make([]Model, 2)
	for i, part := range parts {
		m, err := Lookup(part)
		if err != nil {
			return nil, err
		}
		models[i] = m
	}

	return models, nil
}
