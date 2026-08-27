package application

import (
	"context"
	"errors"
	"shuijie/internal/domain"
	"sync"
	"time"
)

type PumpRegistry struct {
	mu    sync.RWMutex
	items map[string]domain.Pump
}

func NewPumpRegistry() *PumpRegistry { return &PumpRegistry{items: map[string]domain.Pump{}} }
func (r *PumpRegistry) Upsert(p domain.Pump) error {
	if p.ID == "" || p.SiteID == "" || p.Capacity < 0 {
		return errors.New("invalid pump")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[p.ID] = p
	return nil
}
func (r *PumpRegistry) Heartbeat(id string, state domain.PumpState, capacity float64, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.items[id]
	if !ok {
		return errors.New("pump not found")
	}
	if err := p.Heartbeat(state, capacity, at); err != nil {
		return err
	}
	r.items[id] = p
	return nil
}
func (r *PumpRegistry) ForSite(site string) []domain.Pump {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []domain.Pump{}
	for _, p := range r.items {
		if p.SiteID == site {
			out = append(out, p)
		}
	}
	return out
}
func (r *PumpRegistry) Refresh(ctx context.Context, now time.Time) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for id, p := range r.items {
		select {
		case <-ctx.Done():
			return n
		default:
		}
		if p.State == domain.PumpRunning && now.Sub(p.LastHeartbeat) > 2*time.Minute {
			p.State = domain.PumpFault
			p.FaultCode = "heartbeat_timeout"
			r.items[id] = p
			n++
		}
	}
	return n
}
