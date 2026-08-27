package domain

type Severity string

const (
	SeverityNormal   Severity = "normal"
	SeverityWatch    Severity = "watch"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

type Threshold struct {
	WatchEnter, WarningEnter, CriticalEnter float64
	CriticalExit, WarningExit, WatchExit    float64
}

func (t Threshold) Classify(v float64, previous Severity) Severity {
	switch previous {
	case SeverityCritical:
		if v >= t.CriticalExit {
			return SeverityCritical
		}
	case SeverityWarning:
		if v >= t.WarningExit {
			return SeverityWarning
		}
	case SeverityWatch:
		if v >= t.WatchExit {
			return SeverityWatch
		}
	}
	if v >= t.CriticalEnter {
		return SeverityCritical
	}
	if v >= t.WarningEnter {
		return SeverityWarning
	}
	if v >= t.WatchEnter {
		return SeverityWatch
	}
	return SeverityNormal
}
func DefaultThreshold(metric Metric) Threshold {
	switch metric {
	case MetricInflow:
		return Threshold{WatchEnter: 20, WarningEnter: 50, CriticalEnter: 100, CriticalExit: 80, WarningExit: 40, WatchExit: 15}
	case MetricBorehole:
		return Threshold{WatchEnter: 5, WarningEnter: 10, CriticalEnter: 20, CriticalExit: 16, WarningExit: 8, WatchExit: 3}
	default:
		return Threshold{WatchEnter: 8, WarningEnter: 12, CriticalEnter: 18, CriticalExit: 15, WarningExit: 10, WatchExit: 6}
	}
}
