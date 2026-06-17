package config

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	OllamaHost string `envconfig:"OLLAMA_HOST" default:"http://localhost:11434"`
	Model      string `envconfig:"EDGE_MODEL" default:"qwen3.5:4b"`
}

func Load() (Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return Config{}, fmt.Errorf("processing environment config: %w", err)
	}
	return cfg, nil
}
