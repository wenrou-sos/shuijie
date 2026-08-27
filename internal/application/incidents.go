package application

import (
	"context"
	"errors"
	"shuijie/internal/domain"
	"strings"
	"time"
)

var ErrIncidentSiteMismatch = errors.New("alert and incident belong to different sites")

func (s *Service) OpenIncident(ctx context.Context, id, site, title, owner string, at time.Time) (domain.Incident, error) {
	if err := contextError(ctx); err != nil {
		return domain.Incident{}, err
	}
	incident, err := domain.NewIncident(id, site, strings.TrimSpace(title), at)
	if err != nil {
		return domain.Incident{}, err
	}
	if strings.TrimSpace(owner) == "" {
		return domain.Incident{}, errors.New("incident owner required")
	}
	incident.Owner = owner
	if err := s.db.CreateIncident(incident); err != nil {
		return domain.Incident{}, err
	}
	return incident, nil
}

func (s *Service) AttachAlertToIncident(ctx context.Context, incidentID, alertID string) (domain.Incident, error) {
	if err := contextError(ctx); err != nil {
		return domain.Incident{}, err
	}
	incident, err := s.db.GetIncident(incidentID)
	if err != nil {
		return domain.Incident{}, err
	}
	alert, err := s.db.GetAlert(alertID)
	if err != nil {
		return domain.Incident{}, err
	}
	if alert.SiteID != incident.SiteID {
		return domain.Incident{}, ErrIncidentSiteMismatch
	}
	if err := incident.AttachAlert(alert); err != nil {
		return domain.Incident{}, err
	}
	if err := s.db.UpdateIncident(incident); err != nil {
		return domain.Incident{}, err
	}
	return incident, nil
}

func (s *Service) AddIncidentNote(ctx context.Context, incidentID, note string) (domain.Incident, error) {
	if err := contextError(ctx); err != nil {
		return domain.Incident{}, err
	}
	incident, err := s.db.GetIncident(incidentID)
	if err != nil {
		return domain.Incident{}, err
	}
	if err := incident.AddNote(strings.TrimSpace(note)); err != nil {
		return domain.Incident{}, err
	}
	if err := s.db.UpdateIncident(incident); err != nil {
		return domain.Incident{}, err
	}
	return incident, nil
}

func (s *Service) CloseIncident(ctx context.Context, incidentID string, at time.Time) (domain.Incident, error) {
	if err := contextError(ctx); err != nil {
		return domain.Incident{}, err
	}
	incident, err := s.db.GetIncident(incidentID)
	if err != nil {
		return domain.Incident{}, err
	}
	for _, alertID := range incident.Alerts {
		alert, getErr := s.db.GetAlert(alertID)
		if getErr != nil {
			return domain.Incident{}, getErr
		}
		if alert.Active() {
			return domain.Incident{}, errors.New("incident has active alerts")
		}
	}
	if err := incident.Close(at); err != nil {
		return domain.Incident{}, err
	}
	if err := s.db.UpdateIncident(incident); err != nil {
		return domain.Incident{}, err
	}
	return incident, nil
}

func (s *Service) Incidents(site string, includeClosed bool) []domain.Incident {
	return s.db.ListIncidents(site, includeClosed)
}

func contextError(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}
