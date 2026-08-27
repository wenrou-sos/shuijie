package domain

import "time"

type Quality string

const (
	QualityGood     Quality = "good"
	QualityLate     Quality = "late"
	QualityRejected Quality = "rejected"
)

type QualityPolicy struct {
	MaxLateness time.Duration
	MaxFuture   time.Duration
}

func (p QualityPolicy) Assess(r Reading, received time.Time) Quality {
	if r.CollectedAt.After(received.Add(p.MaxFuture)) {
		return QualityRejected
	}
	if received.Sub(r.CollectedAt) > p.MaxLateness {
		return QualityLate
	}
	return QualityGood
}
func DefaultQualityPolicy() QualityPolicy {
	return QualityPolicy{MaxLateness: 2 * time.Minute, MaxFuture: 10 * time.Second}
}
