// Package config loads Kompass runtime configuration from a YAML file with
// environment-variable overrides for the values that commonly differ between
// local, CI and cloud environments.
package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config is the top-level Kompass configuration.
type Config struct {
	Server   Server   `yaml:"server"`
	Poll     Poll     `yaml:"poll"`
	Spanner  Spanner  `yaml:"spanner"`
	Services []string `yaml:"services"`
}

// Server holds HTTP server settings.
type Server struct {
	Addr string `yaml:"addr"`
}

// Poll holds health-polling settings.
type Poll struct {
	Interval time.Duration `yaml:"interval"`
	Timeout  time.Duration `yaml:"timeout"`
}

// Spanner holds Cloud Spanner connection settings. When EmulatorHost is set
// (or the SPANNER_EMULATOR_HOST env var is present) the client talks to the
// local emulator instead of Google Cloud.
type Spanner struct {
	Project      string `yaml:"project"`
	Instance     string `yaml:"instance"`
	Database     string `yaml:"database"`
	EmulatorHost string `yaml:"emulator_host"`
}

// DatabaseName returns the fully-qualified Spanner database path.
func (s Spanner) DatabaseName() string {
	return fmt.Sprintf("projects/%s/instances/%s/databases/%s", s.Project, s.Instance, s.Database)
}

// InstanceName returns the fully-qualified Spanner instance path.
func (s Spanner) InstanceName() string {
	return fmt.Sprintf("projects/%s/instances/%s", s.Project, s.Instance)
}

// Default returns a Config populated with sensible defaults.
func Default() Config {
	return Config{
		Server: Server{Addr: ":8080"},
		Poll:   Poll{Interval: 30 * time.Second, Timeout: 5 * time.Second},
		Spanner: Spanner{
			Project:  "kompass-dev",
			Instance: "kompass",
			Database: "catalog",
		},
	}
}

// Load reads configuration from path, applies defaults for unset fields and
// then applies environment-variable overrides. A missing file is not an error:
// defaults plus environment overrides are returned instead.
func Load(path string) (Config, error) {
	cfg := Default()

	if path != "" {
		data, err := os.ReadFile(path)
		switch {
		case err == nil:
			if err := yaml.Unmarshal(data, &cfg); err != nil {
				return Config{}, fmt.Errorf("parse config %q: %w", path, err)
			}
		case os.IsNotExist(err):
			// Fall through to defaults + env overrides.
		default:
			return Config{}, fmt.Errorf("read config %q: %w", path, err)
		}
	}

	applyEnv(&cfg)

	if cfg.Poll.Interval <= 0 {
		cfg.Poll.Interval = 30 * time.Second
	}
	if cfg.Poll.Timeout <= 0 {
		cfg.Poll.Timeout = 5 * time.Second
	}
	return cfg, nil
}

// applyEnv overrides configuration with environment variables when present.
func applyEnv(cfg *Config) {
	if v := os.Getenv("KOMPASS_ADDR"); v != "" {
		cfg.Server.Addr = v
	}
	if v := os.Getenv("SPANNER_PROJECT"); v != "" {
		cfg.Spanner.Project = v
	}
	if v := os.Getenv("SPANNER_INSTANCE"); v != "" {
		cfg.Spanner.Instance = v
	}
	if v := os.Getenv("SPANNER_DATABASE"); v != "" {
		cfg.Spanner.Database = v
	}
	if v := os.Getenv("SPANNER_EMULATOR_HOST"); v != "" {
		cfg.Spanner.EmulatorHost = v
	}
}
