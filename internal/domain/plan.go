package domain

type PumpAction struct {
	PumpID   string
	Mode     string
	Priority int
	Minutes  int
}
type ResponsePlan struct {
	EvacuationZones      []string
	Pumps                []PumpAction
	ConfirmWithinMinutes int
	EscalationTargets    []string
	Version              int64
}

var responsePlanTemplates = map[Severity]ResponsePlan{
	SeverityCritical: {
		EvacuationZones:      []string{"-800m运输巷", "中央水仓"},
		Pumps:                []PumpAction{{"pump-main", "drain", 1, 60}, {"pump-backup", "standby", 2, 30}},
		ConfirmWithinMinutes: 5,
		EscalationTargets:    []string{"mine-manager", "rescue-team"},
		Version:              1,
	},
	SeverityWarning: {
		EvacuationZones:      []string{"-800m运输巷"},
		Pumps:                []PumpAction{{"pump-main", "drain", 1, 30}},
		ConfirmWithinMinutes: 10,
		EscalationTargets:    []string{"shift-lead"},
		Version:              1,
	},
	SeverityWatch: {
		EvacuationZones:      []string{"water-monitoring-zone"},
		Pumps:                []PumpAction{{"pump-main", "ready", 1, 15}},
		ConfirmWithinMinutes: 20,
		EscalationTargets:    []string{"shift-lead"},
		Version:              1,
	},
}

func PlanFor(s Severity) ResponsePlan {
	if plan, ok := responsePlanTemplates[s]; ok {
		return plan.Clone()
	}
	return ResponsePlan{ConfirmWithinMinutes: 30, Version: 1}
}

// Clone returns a deep copy of the plan. EvacuationZones, Pumps and
// EscalationTargets are backed by fresh slices, so mutating the returned
// plan (e.g. redacting a zone, altering a pump action, or rewriting an
// escalation contact) never propagates to the shared template, the
// service-level plan registry, or any other alert created by the same or
// a later service instance. ConfirmWithinMinutes and Version are scalar
// and are preserved verbatim.
func (p ResponsePlan) Clone() ResponsePlan {
	clone := p
	clone.EvacuationZones = append([]string(nil), p.EvacuationZones...)
	clone.EscalationTargets = append([]string(nil), p.EscalationTargets...)
	pumps := make([]PumpAction, len(p.Pumps))
	copy(pumps, p.Pumps)
	clone.Pumps = pumps
	return clone
}
