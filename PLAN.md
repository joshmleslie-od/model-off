# Model-Off: Claude Model Comparison Tool

A CLI tool to run two Claude models in parallel and compare their outputs side-by-side.

## MVP Features

### Model Selection
- **CLI flag**: `--models opus@4.5,sonnet@4.5`
- **Shorthand**: `--models opus,sonnet` (defaults to latest versions)
- **Interactive fallback**: When no `--models` flag, prompt user to select
- Model ID mapping:
  - `opus@4.5` → `claude-opus-4-5-20251101`
  - `sonnet@4.5` → `claude-sonnet-4-5-20250514`
  - `sonnet@3.5` → `claude-3-5-sonnet-20241022`
  - `haiku@3.5` → `claude-3-5-haiku-20241022`

### Parallel Streaming
- Use goroutines to call Anthropic API for both models simultaneously
- Stream responses in real-time as tokens arrive
- Both models receive identical prompts

### Side-by-Side Display
- Split terminal into two columns
- Label each column with model name
- **Terminal width check**: Minimum 120 characters wide
  - If narrower, display warning: "Terminal too narrow for side-by-side view. Please resize to at least 120 chars wide."
  - Exit gracefully or offer sequential fallback

### Basic UX
- Prompt input at bottom
- Ctrl+C to exit
- Clear visual separation between model outputs

## Architecture

```
cmd/
  model-off/
    main.go           # Entry point, CLI parsing
internal/
  api/
    client.go         # Anthropic API client wrapper
    stream.go         # Streaming response handler
  display/
    terminal.go       # Terminal size detection, layout
    renderer.go       # Side-by-side rendering logic
  models/
    registry.go       # Model ID mapping and validation
  config/
    flags.go          # CLI flag definitions
```

### Key Dependencies
- `github.com/anthropics/anthropic-sdk-go` - Official Anthropic Go SDK
- `github.com/charmbracelet/bubbletea` - Terminal UI framework (or similar)
- `golang.org/x/term` - Terminal size detection

## Stretch Goals (Post-MVP)

### Phase 2: Diff Mode
- `--diff` flag to highlight differences between outputs
- Use diffing algorithm on final outputs
- Color-code: green for model A unique, blue for model B unique, white for shared

### Phase 3: Interactive Follow-up
- Left/right arrow keys to select which model to continue conversation with
- Visual indicator showing which model is "active"
- Maintain separate conversation histories per model

### Phase 4: Judge Mode
- `--judge` flag enables third model evaluation
- Full-width panel below the two columns
- Judge model receives both outputs + original prompt
- Provides structured comparison/scoring

### Phase 5: Logging
- `--logging` flag enables output capture
- Default: `./model-off-{timestamp}.txt` in current directory
- Custom path: `--logging path/to/output.txt`
- Log format: timestamp, models used, prompt, both responses, (judge output if enabled)

## CLI Interface

```bash
# Basic usage
model-off --models opus@4.5,sonnet@4.5

# Interactive model selection
model-off

# With future flags
model-off --models opus,sonnet --diff --judge --logging ./logs/
```

## Configuration Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--models` | interactive | Comma-separated model list (e.g., `opus@4.5,sonnet@4.5`) |
| `--system` | none | System prompt applied to both models |
| `--temperature` | 1.0 | Sampling temperature (0.0-1.0) |
| `--max-tokens` | 4096 | Maximum response tokens |

**API Key**: Read from `ANTHROPIC_API_KEY` environment variable
