package main

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed config.json
var embeddedConfig []byte

type appConfig struct {
	Version string `json:"version"`
}

// appVersion is read from the config.json embedded at build time.
var appVersion = "1.0.0"

func loadConfig() {
	var cfg appConfig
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
