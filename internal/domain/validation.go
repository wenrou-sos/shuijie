package domain

import (
	"errors"
	"strings"
	"time"
)

var ErrInvalidSite = errors.New("invalid site")

func ValidateSiteID(v string) error {
	v = strings.TrimSpace(v)
	if len(v) < 2 || len(v) > 32 {
		return ErrInvalidSite
	}
	for _, r := range v {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return ErrInvalidSite
		}
	}
	return nil
}
func ValidateWindow(start, end time.Time) error {
	if start.IsZero() || end.IsZero() || !start.Before(end) {
		return errors.New("invalid time window")
	}
	if end.Sub(start) > 24*time.Hour {
		return errors.New("window too large")
	}
	return nil
}
func NormalizeMetric(v string) (Metric, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "water_level":
		return MetricWaterLevel, nil
	case "inflow":
		return MetricInflow, nil
	case "borehole_pressure":
		return MetricBorehole, nil
	default:
		return "", ErrInvalidReading
	}
}
