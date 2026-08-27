package domain

import (
	"errors"
	"time"
)

type AlertStatus string

const (
	AlertOpen         AlertStatus = "open"
	AlertAcknowledged AlertStatus = "acknowledged"
	AlertEscalated    AlertStatus = "escalated"
	AlertResolved     AlertStatus = "resolved"
	AlertArchived     AlertStatus = "archived"
)

var ErrInvalidTransition = errors.New("invalid alert transition")

type Alert struct {
	ID, SiteID, Rule     string
	Severity             Severity
	Status               AlertStatus
	WindowEnd            time.Time
	CreatedAt, UpdatedAt time.Time
	AcknowledgedBy       string
	Version              int64
	Plan                 ResponsePlan
}

func (a *Alert) Transition(next AlertStatus, actor string, now time.Time) error {
	valid := a.Status == AlertOpen && (next == AlertAcknowledged || next == AlertEscalated) || a.Status == AlertAcknowledged && next == AlertEscalated || a.Status == AlertEscalated && next == AlertResolved || a.Status == AlertResolved && next == AlertArchived
	if !valid {
		return ErrInvalidTransition
	}
	a.Status = next
	a.UpdatedAt = now
	a.Version++
	if next == AlertAcknowledged {
		a.AcknowledgedBy = actor
	}
	return nil
}
func (a Alert) Active() bool { return a.Status != AlertArchived && a.Status != AlertResolved }
