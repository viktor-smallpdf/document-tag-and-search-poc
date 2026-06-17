package ollama

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/ollama/ollama/api"

	"github.com/smallpdf/document-tag-and-search-poc/internal/config"
)

type Client struct {
	api   *api.Client
	model string
}

func New(cfg config.Config) (*Client, error) {
	base, err := url.Parse(cfg.OllamaHost)
	if err != nil {
		return nil, fmt.Errorf("parsing ollama host %q: %w", cfg.OllamaHost, err)
	}

	return &Client{
		api:   api.NewClient(base, http.DefaultClient),
		model: cfg.Model,
	}, nil
}

func (c *Client) Generate(ctx context.Context, prompt string) (string, error) {
	stream := false
	req := &api.GenerateRequest{
		Model:  c.model,
		Prompt: prompt,
		Stream: &stream,
	}

	slog.Debug("sending generate request", "model", c.model)

	var sb strings.Builder
	err := c.api.Generate(ctx, req, func(resp api.GenerateResponse) error {
		sb.WriteString(resp.Response)
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("generating response: %w", err)
	}

	return sb.String(), nil
}
