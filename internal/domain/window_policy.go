package domain

import (
	"sort"
	"time"
)

type WindowPolicy struct {
	Width, Step time.Duration
	MaxLate     time.Duration
}

func DefaultWindowPolicy() WindowPolicy {
	return WindowPolicy{Width: 10 * time.Minute, Step: time.Minute, MaxLate: 3 * time.Minute}
}
func (p WindowPolicy) Bounds(end time.Time) (time.Time, time.Time) { return end.Add(-p.Width), end }
func (p WindowPolicy) Include(r Reading, end time.Time) bool {
	start, finish := p.Bounds(end)
	return !r.CollectedAt.Before(start) && !r.CollectedAt.After(finish) && r.CollectedAt.Before(end.Add(p.MaxLate))
}
func SortReadings(rs []Reading) {
	sort.Slice(rs, func(i, j int) bool {
		if rs[i].CollectedAt.Equal(rs[j].CollectedAt) {
			return rs[i].Sequence < rs[j].Sequence
		}
		return rs[i].CollectedAt.Before(rs[j].CollectedAt)
	})
}
