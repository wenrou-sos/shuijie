package application

import (
	"shuijie/internal/domain"
	"sort"
)

func FilterAlerts(as []domain.Alert, f domain.AlertFilter) []domain.Alert {
	out := make([]domain.Alert, 0)
	for _, a := range as {
		if f.Match(a) {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}
