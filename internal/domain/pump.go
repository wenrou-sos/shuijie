package domain

import "time"

type PumpState string

const (
	PumpStopped     PumpState = "stopped"
	PumpRunning     PumpState = "running"
	PumpFault       PumpState = "fault"
	PumpMaintenance PumpState = "maintenance"
)

type Pump struct {
	ID, SiteID    string
	State         PumpState
	Capacity      float64
	LastHeartbeat time.Time
	FaultCode     string
	RunHours      float64
}

func (p Pump) Healthy(now time.Time) bool {
	return p.State == PumpRunning && now.Sub(p.LastHeartbeat) <= 2*time.Minute && p.Capacity > 0
}
func (p *Pump) Heartbeat(state PumpState, capacity float64, at time.Time) error {
	if capacity < 0 {
		return ErrInvalidReading
	}
	p.State = state
	p.Capacity = capacity
	p.LastHeartbeat = at
	if state != PumpFault {
		p.FaultCode = ""
	}
	return nil
}
func SelectPumps(pumps []Pump, needed float64, now time.Time) []PumpAction {
	out := []PumpAction{}
	for i := range pumps {
		if needed <= 0 {
			break
		}
		if pumps[i].Healthy(now) {
			out = append(out, PumpAction{PumpID: pumps[i].ID, Mode: "drain", Priority: i + 1, Minutes: 30})
			needed -= pumps[i].Capacity
		}
	}
	return out
}
