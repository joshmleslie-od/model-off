package api

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

// Client wraps the Anthropic API client
type Client struct {
	client anthropic.Client
}

// NewClient creates a new API client
func NewClient(apiKey string) *Client {
	client := anthropic.NewClient(option.WithAPIKey(apiKey))
	return &Client{client: client}
}

// StreamRequest contains parameters for a streaming request
type StreamRequest struct {
	Model       string
	System      string
	Prompt      string
	MaxTokens   int
	Temperature float64
}

// StreamResponse sends chunks of text as they arrive
type StreamResponse struct {
	Text  string
	Done  bool
	Error error
}

// Stream sends a message and streams the response to the provided channel
func (c *Client) Stream(ctx context.Context, req StreamRequest, out chan<- StreamResponse) {
	defer close(out)

	messages := []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock(req.Prompt)),
	}

	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(req.Model),
		MaxTokens: int64(req.MaxTokens),
		Messages:  messages,
	}

	if req.System != "" {
		params.System = []anthropic.TextBlockParam{
			{Text: req.System},
		}
	}

	if req.Temperature > 0 {
		params.Temperature = anthropic.Float(req.Temperature)
	}

	stream := c.client.Messages.NewStreaming(ctx, params)

	for stream.Next() {
		event := stream.Current()

		// Check for content block delta events
		if event.Type == "content_block_delta" {
			if event.Delta.Text != "" {
				out <- StreamResponse{Text: event.Delta.Text}
			}
		}
	}

	if err := stream.Err(); err != nil {
		out <- StreamResponse{Error: err}
		return
	}

	out <- StreamResponse{Done: true}
}
