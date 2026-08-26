package config

import (
	"errors"
	"strings"
	"time"
)

func (c *Config) Validate() error {
	var problems []string
	if strings.TrimSpace(c.ListenAddr) == "" {
		problems = append(problems, "listen address is empty")
	}
	if strings.TrimSpace(c.DataDir) == "" {
		problems = append(problems, "data dir is empty")
	}
	if c.DrainTimeout <= 0 {
		problems = append(problems, "drain timeout must be positive")
	}
	if c.HoldTimeout <= 0 {
		problems = append(problems, "hold timeout must be positive")
	}
	if c.StepTimeout <= 0 {
		problems = append(problems, "step timeout must be positive")
	}
	if c.StableTolerance < 0 {
		problems = append(problems, "tolerance must not be negative")
	}
	if c.StableWindow < 1 {
		problems = append(problems, "stable window must be at least 1")
	}
	if c.PollInterval <= 0 {
		problems = append(problems, "poll interval must be positive")
	}
	if len(problems) > 0 {
		return errors.New("invalid config: " + strings.Join(problems, "; "))
	}
	return nil
}

func (c *Config) WithDefaults() *Config {
	if c.PollInterval <= 0 {
		c.PollInterval = 200 * time.Millisecond
	}
	if c.StableWindow < 1 {
		c.StableWindow = 3
	}
	if c.StableTolerance < 0 {
		c.StableTolerance = 0.5
	}
	return c
}
