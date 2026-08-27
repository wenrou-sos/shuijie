package domain

import (
	"testing"
	"time"
)

func TestThresholdHysteresis(t *testing.T) {
	th := DefaultThreshold(MetricWaterLevel)
	if got := th.Classify(16, SeverityCritical); got != SeverityCritical {
		t.Fatalf("critical should hold, got %s", got)
	}
	if got := th.Classify(14, SeverityCritical); got != SeverityWarning {
		t.Fatalf("critical should step down to warning, got %s", got)
	}
}
func TestWindowUsesEventTime(t *testing.T) {
	now := time.Unix(1000, 0)
	rs := []Reading{{SiteID: "a", Metric: MetricInflow, Value: 1, CollectedAt: now.Add(-20 * time.Second)}, {SiteID: "a", Metric: MetricInflow, Value: 3, CollectedAt: now}}
	w := BuildWindow("a", MetricInflow, rs, 990, 1000)
	if len(w.Samples) != 1 || w.Max != 3 {
		t.Fatalf("unexpected window %#v", w)
	}
}
