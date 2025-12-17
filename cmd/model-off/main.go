package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/opendoor/model-off/internal/api"
	"github.com/opendoor/model-off/internal/config"
	"github.com/opendoor/model-off/internal/display"
	"github.com/opendoor/model-off/internal/models"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Parse config
	cfg, err := config.Parse()
	if err != nil {
		return err
	}

	// Check terminal width
	if err := display.CheckWidth(); err != nil {
		return err
	}

	// Get models
	var selectedModels []models.Model
	if cfg.Models != "" {
		selectedModels, err = models.Parse(cfg.Models)
		if err != nil {
			return err
		}
	} else {
		selectedModels, err = interactiveModelSelect()
		if err != nil {
			return err
		}
	}

	// Get prompt
	prompt, err := readPrompt()
	if err != nil {
		return err
	}

	// Create API client
	client := api.NewClient(cfg.APIKey)

	// Create display model
	displayModel := display.NewModel(
		selectedModels[0].DisplayName,
		selectedModels[1].DisplayName,
		prompt,
	)

	// Create bubbletea program
	p := tea.NewProgram(displayModel, tea.WithAltScreen())

	// Start streaming from both models
	ctx := context.Background()

	leftChan := make(chan api.StreamResponse)
	rightChan := make(chan api.StreamResponse)

	go client.Stream(ctx, api.StreamRequest{
		Model:       selectedModels[0].APIID,
		System:      cfg.System,
		Prompt:      prompt,
		MaxTokens:   cfg.MaxTokens,
		Temperature: cfg.Temperature,
	}, leftChan)

	go client.Stream(ctx, api.StreamRequest{
		Model:       selectedModels[1].APIID,
		System:      cfg.System,
		Prompt:      prompt,
		MaxTokens:   cfg.MaxTokens,
		Temperature: cfg.Temperature,
	}, rightChan)

	// Forward stream updates to bubbletea
	go func() {
		for resp := range leftChan {
			p.Send(display.StreamUpdate{
				ModelIndex: 0,
				Text:       resp.Text,
				Done:       resp.Done,
				Error:      resp.Error,
			})
		}
	}()

	go func() {
		for resp := range rightChan {
			p.Send(display.StreamUpdate{
				ModelIndex: 1,
				Text:       resp.Text,
				Done:       resp.Done,
				Error:      resp.Error,
			})
		}
	}()

	// Run the UI
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("UI error: %w", err)
	}

	return nil
}

func interactiveModelSelect() ([]models.Model, error) {
	available := models.Available()
	fmt.Println("Available models:")
	for i, m := range available {
		fmt.Printf("  %d. %s\n", i+1, m)
	}

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("\nSelect first model (number or name): ")
	first, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	first = strings.TrimSpace(first)

	fmt.Print("Select second model (number or name): ")
	second, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	second = strings.TrimSpace(second)

	// Handle numeric selection
	first = resolveSelection(first, available)
	second = resolveSelection(second, available)

	return models.Parse(first + "," + second)
}

func resolveSelection(input string, available []string) string {
	// Try to parse as number
	var num int
	if _, err := fmt.Sscanf(input, "%d", &num); err == nil {
		if num >= 1 && num <= len(available) {
			return available[num-1]
		}
	}
	return input
}

func readPrompt() (string, error) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("\nEnter your prompt: ")
	prompt, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(prompt), nil
}
