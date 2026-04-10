// Package config handles loading .context-graph.yml configuration.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config holds the tool configuration.
type Config struct {
	Exclude      []string `json:"exclude"`
	Languages    []string `json:"languages"`
	MaxDepth     int      `json:"max_depth"`
	IncludeTests bool     `json:"include_tests"`
}

// DefaultExclude is the default list of directories to skip.
var DefaultExclude = []string{
	"node_modules", "vendor", ".git", "dist", "build", ".next",
	"__pycache__", ".venv", "venv", ".idea", ".vscode",
	"coverage", ".turbo", ".cache", "tmp",
}

// Load reads config from .context-graph.json in the given root, or returns defaults.
func Load(root string) Config {
	cfg := Config{
		Exclude:  DefaultExclude,
		MaxDepth: 10,
	}

	path := filepath.Join(root, ".context-graph.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg
	}

	_ = json.Unmarshal(data, &cfg)
	if len(cfg.Exclude) == 0 {
		cfg.Exclude = DefaultExclude
	}
	if cfg.MaxDepth == 0 {
		cfg.MaxDepth = 10
	}
	return cfg
}
