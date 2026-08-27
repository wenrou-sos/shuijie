package config

import (
	"errors"
	"strings"
	"time"
)

func (c Config) Validate() error {
	if strings.TrimSpace(c.Addr) == "" {
		return errors.New("address required")
	}
	if c.EscalationInterval < time.Second {
		return errors.New("escalation interval too short")
	}
	return nil
}
func (c Config) Development() map[string]string {
	return map[string]string{"address": c.Addr, "escalation_interval": c.EscalationInterval.String(), "storage": "memory", "mode": "development"}
}
