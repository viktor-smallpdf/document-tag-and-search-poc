package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/smallpdf/document-tag-and-search-poc/internal/config"
	"github.com/smallpdf/document-tag-and-search-poc/internal/ollama"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	slog.SetDefault(logger)

	if err := run(context.Background()); err != nil {
		logger.Error("poc failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	slog.Info("connecting to ollama", "host", cfg.OllamaHost, "model", cfg.Model)

	client, err := ollama.New(cfg)
	if err != nil {
		return fmt.Errorf("creating ollama client: %w", err)
	}

	const prompt = "Reply with OK if you can read this."

	resp, err := client.Generate(ctx, prompt)
	if err != nil {
		return fmt.Errorf("running verification prompt: %w", err)
	}

	slog.Info("ollama responded", "prompt", prompt, "response", resp)

	return nil
}
