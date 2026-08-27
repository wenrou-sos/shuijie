package domain

import "time"

type AlertFilter struct {
	SiteID     string
	Severities []Severity
	Statuses   []AlertStatus
	Since      *time.Time
}

func (f AlertFilter) Match(a Alert) bool {
	if f.SiteID != "" && a.SiteID != f.SiteID {
		return false
	}
	if len(f.Severities) > 0 && !containsSeverity(f.Severities, a.Severity) {
		return false
	}
	if len(f.Statuses) > 0 && !containsStatus(f.Statuses, a.Status) {
		return false
	}
	return f.Since == nil || !a.CreatedAt.Before(*f.Since)
}
func containsSeverity(xs []Severity, v Severity) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}
func containsStatus(xs []AlertStatus, v AlertStatus) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}
