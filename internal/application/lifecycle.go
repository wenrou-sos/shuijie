package application

import (
	"context"
	"errors"
	"shuijie/internal/domain"
	"time"
)

var ErrAlreadyAcknowledged = errors.New("alert already acknowledged")

func (s *Service) Acknowledge(ctx context.Context, id, actor string) (domain.Alert, error) {
	a, e := s.db.GetAlert(id)
	if e != nil {
		return domain.Alert{}, e
	}
	if a.Status == domain.AlertAcknowledged {
		return a, ErrAlreadyAcknowledged
	}
	return s.Transition(ctx, id, domain.AlertAcknowledged, actor)
}
func (s *Service) Escalate(ctx context.Context, id, actor string) (domain.Alert, error) {
	a, e := s.db.GetAlert(id)
	if e != nil {
		return domain.Alert{}, e
	}
	if a.Status == domain.AlertEscalated {
		return a, nil
	}
	return s.Transition(ctx, id, domain.AlertEscalated, actor)
}
func (s *Service) Archive(ctx context.Context, id, actor string) (domain.Alert, error) {
	a, e := s.db.GetAlert(id)
	if e != nil {
		return domain.Alert{}, e
	}
	if a.Status != domain.AlertResolved {
		return domain.Alert{}, domain.ErrInvalidTransition
	}
	return s.Transition(ctx, id, domain.AlertArchived, actor)
}
func IsStale(a domain.Alert, now time.Time, max time.Duration) bool {
	return now.Sub(a.UpdatedAt) > max
}
