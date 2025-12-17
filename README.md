# model-off

A CLI tool to run two Claude models in parallel and compare their outputs side-by-side in real-time.

## Features

- **Parallel streaming** - Both models receive the same prompt and stream responses simultaneously
- **Side-by-side display** - Split terminal view with synchronized scrolling
- **Timing metrics** - Shows init time (time to first token), streaming duration, and completion time for each model
- **Model shortcuts** - Use friendly names like `opus` or `sonnet@3.5` instead of full model IDs

## Requirements

- Go 1.21+
- Terminal width of at least 120 characters
- `ANTHROPIC_API_KEY` environment variable

## Installation

```bash
git clone https://github.com/opendoor/model-off.git
cd model-off
make build
```

## Usage

```bash
# Specify models via flag
./model-off --models opus,sonnet

# Interactive model selection
./model-off

# With options
./model-off --models opus@4.5,sonnet@4 --system "You are a helpful assistant" --temperature 0.7
```

## CLI Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--models` | (interactive) | Comma-separated model pair (e.g., `opus,sonnet@4`) |
| `--system` | (none) | System prompt applied to both models |
| `--temperature` | 1.0 | Sampling temperature (0.0-1.0) |
| `--max-tokens` | 4096 | Maximum response tokens |

## Model Shortcuts

| Shorthand | Model ID |
|-----------|----------|
| `opus` or `opus@4.5` | claude-opus-4-5-20251101 |
| `sonnet` or `sonnet@4` | claude-sonnet-4-20250514 |
| `sonnet@3.5` | claude-3-5-sonnet-20241022 |
| `haiku` or `haiku@3.5` | claude-3-5-haiku-20241022 |

## Controls

- `q` or `Ctrl+C` - Quit

## Display

The interface shows:
- **Prompt** at the top
- **Model names** as column headers
- **Timing info** below each header: `init: 1.2s | streaming: 5.3s...` or `init: 1.2s | stream: 28s | done: 15:04:35`
- **Streaming content** with auto-scroll to latest output
- **Cursor indicator** (▊) while streaming

## Development

```bash
make build    # Build binary
make run      # Build and run
make clean    # Remove binary
```
