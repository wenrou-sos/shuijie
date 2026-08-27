package application

import (
	"shuijie/internal/domain"
	"shuijie/internal/store"
	"sort"
)

type Summary struct {
	Total, Active, Critical int
	BySite                  map[string]int
}

func BuildSummary(db *store.Memory) Summary {
	as := db.ListAlerts()
	s := Summary{Total: len(as), BySite: map[string]int{}}
	for _, a := range as {
		if a.Active() {
			s.Active++
		}
		if a.Severity == domain.SeverityCritical {
			s.Critical++
		}
		s.BySite[a.SiteID]++
	}
	sort.Strings(func() []string {
		r := make([]string, 0, len(s.BySite))
		for k := range s.BySite {
			r = append(r, k)
		}
		return r
	}())
	return s
}
