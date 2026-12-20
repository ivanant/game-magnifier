package main

import (
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

//go:embed config.json
var embeddedConfig []byte

type appConfig struct {
	Version string `json:"version"`
}

// appVersion is loaded from config.json at startup. A config.json placed next
// to the executable overrides the embedded copy, so the version can be changed
// without rebuilding.
var appVersion = "1.0.0"

func loadConfig() {
	var cfg appConfig
	if exe, err := os.Executable(); err == nil {
		path := filepath.Join(filepath.Dir(exe), "config.json")
		if data, err := os.ReadFile(path); err == nil && parseConfig(data, &cfg) {
			appVersion = cfg.Version
			return
		}
	}
	if parseConfig(embeddedConfig, &cfg) {
		appVersion = cfg.Version
	}
}

func parseConfig(data []byte, cfg *appConfig) bool {
	if err := json.Unmarshal(data, cfg); err != nil {
		return false
	}
	cfg.Version = strings.TrimSpace(cfg.Version)
	return cfg.Version != ""
}
