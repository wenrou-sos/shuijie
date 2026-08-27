package domain

import (
	"errors"
	"math"
	"time"
)

var ErrInvalidReading = errors.New("invalid sensor reading")

type Metric string

const (
	MetricWaterLevel Metric = "water_level"
	MetricInflow     Metric = "inflow"
	MetricBorehole   Metric = "borehole_pressure"
)

type Reading struct {
	SiteID, SensorID        string
	Metric                  Metric
	Value                   float64
	CollectedAt, ReceivedAt time.Time
	Sequence                int64
}

func (r Reading) Validate() error {
	if r.SiteID == "" || r.SensorID == "" || r.CollectedAt.IsZero() || r.ReceivedAt.IsZero() || r.Sequence < 0 || math.IsNaN(r.Value) || math.IsInf(r.Value, 0) {
		return ErrInvalidReading
	}
	switch r.Metric {
	case MetricWaterLevel, MetricInflow, MetricBorehole:
		return nil
	}
	return ErrInvalidReading
}
func (r Reading) Key() string { return r.SiteID + "/" + r.SensorID + "/" + timeFormatInt(r.Sequence) }
func timeFormatInt(n int64) string {
	const digits = "0123456789"
	if n == 0 {
		return "0"
	}
	b := make([]byte, 0, 20)
	for n > 0 {
		b = append([]byte{digits[n%10]}, b...)
		n /= 10
	}
	return string(b)
}
