package application

import (
	"shuijie/internal/domain"
	"time"
)

type EscalationPolicy struct {
	AckDeadline time.Duration
	MaxLevel    domain.Severity
}

func DefaultEscalationPolicy() EscalationPolicy {
	return EscalationPolicy{AckDeadline: 10 * time.Minute, MaxLevel: domain.SeverityCritical}
}
func ShouldEscalate(a domain.Alert, now time.Time, p EscalationPolicy) bool {
	return a.Status == domain.AlertOpen && now.Sub(a.CreatedAt) >= p.AckDeadline
}
