package store

import (
	"shuijie/internal/domain"
	"sort"
)

func (m *Memory) CreateIncident(incident domain.Incident) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.incidents[incident.ID]; exists {
		return ErrDuplicate
	}
	m.incidents[incident.ID] = cloneIncident(incident)
	return nil
}

func (m *Memory) GetIncident(id string) (domain.Incident, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	incident, ok := m.incidents[id]
	if !ok {
		return domain.Incident{}, ErrNotFound
	}
	return cloneIncident(incident), nil
}

func (m *Memory) UpdateIncident(incident domain.Incident) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.incidents[incident.ID]; !ok {
		return ErrNotFound
	}
	m.incidents[incident.ID] = cloneIncident(incident)
	return nil
}

func (m *Memory) ListIncidents(site string, includeClosed bool) []domain.Incident {
	m.mu.RLock()
	defer m.mu.RUnlock()
	incidents := make([]domain.Incident, 0, len(m.incidents))
	for _, incident := range m.incidents {
		if site != "" && incident.SiteID != site {
			continue
		}
		if !includeClosed && !incident.ClosedAt.IsZero() {
			continue
		}
		incidents = append(incidents, cloneIncident(incident))
	}
	sort.Slice(incidents, func(i, j int) bool {
		if incidents[i].OpenedAt.Equal(incidents[j].OpenedAt) {
			return incidents[i].ID < incidents[j].ID
		}
		return incidents[i].OpenedAt.After(incidents[j].OpenedAt)
	})
	return incidents
}

func cloneIncident(incident domain.Incident) domain.Incident {
	incident.Alerts = append([]string(nil), incident.Alerts...)
	incident.Notes = append([]string(nil), incident.Notes...)
	return incident
}
