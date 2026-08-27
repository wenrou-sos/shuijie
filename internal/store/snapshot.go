package store

import (
	"encoding/json"
	"shuijie/internal/domain"
)

type Snapshot struct {
	Readings []domain.Reading `json:"readings"`
	Alerts   []domain.Alert   `json:"alerts"`
}

func (m *Memory) Snapshot() ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s := Snapshot{}
	for _, r := range m.readings {
		s.Readings = append(s.Readings, r)
	}
	for _, a := range m.alerts {
		s.Alerts = append(s.Alerts, a)
	}
	return json.Marshal(s)
}
func (m *Memory) Count() (int, int) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.readings), len(m.alerts)
}
