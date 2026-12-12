// Package config reads settings from environment variables.
package config

import (
	"fmt"
	"strconv"
	"time"
)

// Config holds the process settings.
type Config struct {
	Port     string         // PORT, default 8080
	Location *time.Location // TZ, the zone that decides "today's puzzle"; default America/New_York
}

// FromEnv builds a Config from getenv (os.Getenv in production).
func FromEnv(getenv func(string) string) (Config, error) {
	port := getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return Config{}, fmt.Errorf("PORT must be 1-65535")
	}
	tz := getenv("TZ")
	if tz == "" {
		tz = "America/New_York"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return Config{}, fmt.Errorf("TZ is not a known time zone")
	}
	return Config{Port: port, Location: loc}, nil
}
