package main

import (
	"flag"
	"fmt"
	"time"
)

// Config holds the operator-facing startup options.
type Config struct {
	Addr      string
	DataDir   string
	Demo      bool
	DemoStart string
}

// ParseConfig reads command line flags.
func ParseConfig(args []string) (Config, error) {
	fs := flag.NewFlagSet("rsuctl", flag.ContinueOnError)
	cfg := Config{}
	fs.StringVar(&cfg.Addr, "addr", "127.0.0.1:8080", "console listen address")
	fs.StringVar(&cfg.DataDir, "data", "./data", "durable data directory")
	fs.BoolVar(&cfg.Demo, "demo", false, "seed demo intersections, RSUs and certificates")
	fs.StringVar(&cfg.DemoStart, "demo-start", "2026-08-24T08:00:00+08:00", "demo clock start (RFC3339)")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if cfg.Addr == "" {
		return Config{}, fmt.Errorf("addr must not be empty")
	}
	if cfg.DataDir == "" {
		return Config{}, fmt.Errorf("data dir must not be empty")
	}
	if cfg.Demo {
		if _, err := time.Parse(time.RFC3339, cfg.DemoStart); err != nil {
			return Config{}, fmt.Errorf("invalid demo-start: %w", err)
		}
	}
	return cfg, nil
}
