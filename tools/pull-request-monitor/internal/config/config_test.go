package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAppliesDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(`[[repositories]]
owner = "acme"
name = "project"
`), 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PollInterval != "1h" || cfg.RebaseRequestCooldown != "24h" || cfg.DatabasePath != "/data/monitor.sqlite" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadRequiresRepositories(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(`dry_run = true`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected missing repository error")
	}
}
