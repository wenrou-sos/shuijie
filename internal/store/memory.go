package store

import (
	"context"
	"errors"
	"shuijie/internal/domain"
	"sync"
)

var ErrDuplicate = errors.New("duplicate record")
var ErrNotFound = errors.New("not found")

type Memory struct {
	mu        sync.RWMutex
	readings  map[string]domain.Reading
	alerts    map[string]domain.Alert
	evidence  map[string]domain.EvidenceBundle
	incidents map[string]domain.Incident
}

func NewMemory() *Memory {
	return &Memory{
		readings:  map[string]domain.Reading{},
		alerts:    map[string]domain.Alert{},
		evidence:  map[string]domain.EvidenceBundle{},
		incidents: map[string]domain.Incident{},
	}
}
func (m *Memory) PutReading(ctx context.Context, r domain.Reading) (bool, error) {
	if err := r.Validate(); err != nil {
		return false, err
	}
	select {
	case <-ctx.Done():
		return false, ctx.Err()
	default:
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.readings[r.Key()]; ok {
		return false, nil
	}
	m.readings[r.Key()] = r
	return true, nil
}
func (m *Memory) Readings(site string, metric domain.Metric) []domain.Reading {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []domain.Reading{}
	for _, r := range m.readings {
		if r.SiteID == site && r.Metric == metric {
			out = append(out, r)
		}
	}
	return out
}
func (m *Memory) CreateAlert(a domain.Alert) (domain.Alert, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, x := range m.alerts {
		if x.SiteID == a.SiteID && x.Rule == a.Rule && x.WindowEnd.Equal(a.WindowEnd) && x.Active() {
			return x, nil
		}
	}
	m.alerts[a.ID] = a
	return a, nil
}
func (m *Memory) GetAlert(id string) (domain.Alert, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	a, ok := m.alerts[id]
	if !ok {
		return domain.Alert{}, ErrNotFound
	}
	return a, nil
}
func (m *Memory) UpdateAlert(a domain.Alert, expected int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cur, ok := m.alerts[a.ID]
	if !ok {
		return ErrNotFound
	}
	if cur.Version != expected {
		return ErrDuplicate
	}
	m.alerts[a.ID] = a
	return nil
}
func (m *Memory) ListAlerts() []domain.Alert {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.Alert, 0, len(m.alerts))
	for _, a := range m.alerts {
		out = append(out, a)
	}
	return out
}
// ResolveAlert commits the alert transition and the sealed evidence
// together. It persists the updated alert and the evidence only when
// both steps can succeed, so a storage conflict on either step leaves
// the pre-existing alert state and evidence untouched. The version
// mismatch and existing-evidence cases surface as ErrDuplicate, and a
// missing alert surfaces as ErrNotFound, matching UpdateAlert and
// SaveEvidence semantics.
func (m *Memory) ResolveAlert(a domain.Alert, expected int64, e domain.EvidenceBundle) (domain.Alert, domain.EvidenceBundle, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cur, ok := m.alerts[a.ID]
	if !ok {
		return domain.Alert{}, domain.EvidenceBundle{}, ErrNotFound
	}
	if cur.Version != expected {
		return domain.Alert{}, domain.EvidenceBundle{}, ErrDuplicate
	}
	if _, exists := m.evidence[e.AlertID]; exists {
		return domain.Alert{}, domain.EvidenceBundle{}, ErrDuplicate
	}
	m.alerts[a.ID] = a
	m.evidence[e.AlertID] = e
	return a, e, nil
}
func (m *Memory) SaveEvidence(e domain.EvidenceBundle) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.evidence[e.AlertID]; ok {
		return ErrDuplicate
	}
	m.evidence[e.AlertID] = e
	return nil
}

func (m *Memory) Evidence(alertID string) (domain.EvidenceBundle, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	evidence, ok := m.evidence[alertID]
	if !ok {
		return domain.EvidenceBundle{}, ErrNotFound
	}
	evidence.Entries = append([]string(nil), evidence.Entries...)
	return evidence, nil
}
