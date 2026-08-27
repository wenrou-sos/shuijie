package domain

import (
	"sort"
	"time"
)

type DrainStrategy struct {
	RequiredCapacity float64
	Actions          []PumpAction
	GeneratedAt      time.Time
	Reason           string
}

func BuildDrainStrategy(sev Severity, inflow float64, pumps []Pump, now time.Time) DrainStrategy {
	required := inflow * 1.25
	if sev == SeverityCritical {
		required = inflow * 1.5
	}
	actions := SelectPumps(pumps, required, now)
	sort.Slice(actions, func(i, j int) bool { return actions[i].Priority < actions[j].Priority })
	reason := "normal inflow margin"
	if sev == SeverityCritical {
		reason = "critical emergency margin"
	}
	return DrainStrategy{RequiredCapacity: required, Actions: actions, GeneratedAt: now, Reason: reason}
}
func (s DrainStrategy) Sufficient() bool {
	var total float64
	for _, a := range s.Actions {
		if a.Minutes > 0 {
			total++
		}
	}
	return total > 0
}
