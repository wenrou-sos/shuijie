package worker

import (
	"context"
	"shuijie/internal/application"
	"shuijie/internal/domain"
	"shuijie/internal/observability"
	"time"
)

type Escalator struct {
	Service  *application.Service
	Interval time.Duration
	Now      func() time.Time
}

func (e Escalator) Run(ctx context.Context) {
	now := e.Now
	if now == nil {
		now = time.Now
	}
	ticker := time.NewTicker(e.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case t := <-ticker.C:
			e.Scan(ctx, t)
		}
	}
}
func (e Escalator) Scan(ctx context.Context, now time.Time) int {
	n := 0
	for _, a := range e.Service.Alerts() {
		if application.ShouldEscalate(a, now, application.DefaultEscalationPolicy()) {
			if _, err := e.Service.Transition(ctx, a.ID, domain.AlertEscalated, "escalator"); err == nil {
				n++
				observability.Log("alert.escalated", a.ID, "ack deadline exceeded")
			}
		}
	}
	return n
}
