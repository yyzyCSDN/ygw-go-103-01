package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	ListenAddr      string
	DataDir         string
	DrainTimeout    time.Duration
	HoldTimeout     time.Duration
	StepTimeout     time.Duration
	StableTolerance float64
	StableWindow    int
	PollInterval    time.Duration
}

func Load() *Config {
	return &Config{
		ListenAddr:      getenv("PHARMA_LISTEN", "0.0.0.0:8090"),
		DataDir:         getenv("PHARMA_DATA", "data"),
		DrainTimeout:    durationEnv("PHARMA_DRAIN_TIMEOUT", 8*time.Second),
		HoldTimeout:     durationEnv("PHARMA_HOLD_TIMEOUT", 15*time.Second),
		StepTimeout:     durationEnv("PHARMA_STEP_TIMEOUT", 20*time.Second),
		StableTolerance: floatEnv("PHARMA_TOLERANCE", 0.5),
		StableWindow:    intEnv("PHARMA_STABLE_WINDOW", 3),
		PollInterval:    durationEnv("PHARMA_POLL_INTERVAL", 200*time.Millisecond),
	}
}

func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(raw)
	if err != nil {
		return fallback
	}
	return parsed
}

func floatEnv(key string, fallback float64) float64 {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func intEnv(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return parsed
}
