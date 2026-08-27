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

func PlanFor(s Severity) ResponsePlan {
	switch s {
	case SeverityCritical:
		return ResponsePlan{EvacuationZones: []string{"-800m运输巷", "中央水仓"}, Pumps: []PumpAction{{"pump-main", "drain", 1, 60}, {"pump-backup", "standby", 2, 30}}, ConfirmWithinMinutes: 5, EscalationTargets: []string{"mine-manager", "rescue-team"}, Version: 1}
	case SeverityWarning:
		return ResponsePlan{EvacuationZones: []string{"-800m运输巷"}, Pumps: []PumpAction{{"pump-main", "drain", 1, 30}}, ConfirmWithinMinutes: 10, EscalationTargets: []string{"shift-lead"}, Version: 1}
	case SeverityWatch:
		return ResponsePlan{EvacuationZones: []string{"water-monitoring-zone"}, Pumps: []PumpAction{{"pump-main", "ready", 1, 15}}, ConfirmWithinMinutes: 20, EscalationTargets: []string{"shift-lead"}, Version: 1}
	default:
		return ResponsePlan{ConfirmWithinMinutes: 30, Version: 1}
	}
}
