package config

import (
	"os"
	"time"
)

type Config struct {
	Addr               string
	EscalationInterval time.Duration
}

func Load() Config {
	c := Config{Addr: ":8080", EscalationInterval: 30 * time.Second}
	if v := os.Getenv("SHUIJIE_ADDR"); v != "" {
		c.Addr = v
	}
	if v := os.Getenv("SHUIJIE_ESCALATION_INTERVAL"); v != "" {
		if d, e := time.ParseDuration(v); e == nil && d > 0 {
			c.EscalationInterval = d
		}
	}
	return c
}
