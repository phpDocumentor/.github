package config

import (
	"fmt"
	"time"

	"github.com/BurntSushi/toml"
)

type Config struct {
	PollInterval          string       `toml:"poll_interval"`
	RebaseRequestCooldown string       `toml:"rebase_request_cooldown"`
	DryRun                bool         `toml:"dry_run"`
	DatabasePath          string       `toml:"database_path"`
	DashboardAddress      string       `toml:"dashboard_address"`
	Repositories          []Repository `toml:"repositories"`
}

type Repository struct {
	Owner   string `toml:"owner"`
	Name    string `toml:"name"`
	Enabled *bool  `toml:"enabled"`
}

func Load(path string) (Config, error) {
	var cfg Config
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return Config{}, fmt.Errorf("decode %s: %w", path, err)
	}
	if cfg.PollInterval == "" {
		cfg.PollInterval = "1h"
	}
	if cfg.RebaseRequestCooldown == "" {
		cfg.RebaseRequestCooldown = "24h"
	}
	if cfg.DatabasePath == "" {
		cfg.DatabasePath = "/data/monitor.sqlite"
	}
	if cfg.DashboardAddress == "" {
		cfg.DashboardAddress = ":8080"
	}
	if _, err := time.ParseDuration(cfg.PollInterval); err != nil {
		return Config{}, fmt.Errorf("invalid poll_interval: %w", err)
	}
	if _, err := time.ParseDuration(cfg.RebaseRequestCooldown); err != nil {
		return Config{}, fmt.Errorf("invalid rebase_request_cooldown: %w", err)
	}
	if len(cfg.Repositories) == 0 {
		return Config{}, fmt.Errorf("at least one repository is required")
	}
	for _, repository := range cfg.Repositories {
		if repository.Owner == "" || repository.Name == "" {
			return Config{}, fmt.Errorf("repository owner and name are required")
		}
	}
	return cfg, nil
}

func (r Repository) IsEnabled() bool {
	return r.Enabled == nil || *r.Enabled
}
