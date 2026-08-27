package store

import (
	"shuijie/internal/domain"
	"sort"
	"time"
)

func (m *Memory) FindAlerts(f domain.AlertFilter) []domain.Alert {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []domain.Alert{}
	for _, a := range m.alerts {
		if f.Match(a) {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out
}
func (m *Memory) ReadingsBetween(site string, metric domain.Metric, start, end time.Time) []domain.Reading {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []domain.Reading{}
	for _, r := range m.readings {
		if r.SiteID == site && r.Metric == metric && !r.CollectedAt.Before(start) && !r.CollectedAt.After(end) {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CollectedAt.Before(out[j].CollectedAt) })
	return out
}
