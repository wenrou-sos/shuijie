package domain

import (
	"errors"
	"fmt"
	"time"
)

var ErrIncidentClosed = errors.New("incident is closed")

type Incident struct {
	ID, SiteID, Title  string
	OpenedAt, ClosedAt time.Time
	Alerts             []string
	Owner              string
	Notes              []string
}

func NewIncident(id, site, title string, at time.Time) (Incident, error) {
	if id == "" || site == "" || title == "" {
		return Incident{}, errors.New("incident fields required")
	}
	return Incident{ID: id, SiteID: site, Title: title, OpenedAt: at}, nil
}
func (i *Incident) AttachAlert(a Alert) error {
	if !i.ClosedAt.IsZero() {
		return ErrIncidentClosed
	}
	if a.SiteID != i.SiteID {
		return fmt.Errorf("site mismatch")
	}
	for _, id := range i.Alerts {
		if id == a.ID {
			return nil
		}
	}
	i.Alerts = append(i.Alerts, a.ID)
	return nil
}
func (i *Incident) AddNote(note string) error {
	if !i.ClosedAt.IsZero() {
		return ErrIncidentClosed
	}
	if note == "" {
		return errors.New("empty note")
	}
	i.Notes = append(i.Notes, note)
	return nil
}
func (i *Incident) Close(at time.Time) error {
	if !i.ClosedAt.IsZero() {
		return ErrIncidentClosed
	}
	if at.Before(i.OpenedAt) {
		return errors.New("close before open")
	}
	i.ClosedAt = at
	return nil
}
func (i Incident) Duration() time.Duration {
	end := i.ClosedAt
	if end.IsZero() {
		end = time.Now().UTC()
	}
	return end.Sub(i.OpenedAt)
}
