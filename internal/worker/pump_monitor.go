package worker

import (
	"context"
	"shuijie/internal/application"
	"time"
)

type PumpMonitor struct {
	Registry *application.PumpRegistry
	Interval time.Duration
	Now      func() time.Time
}

func (m PumpMonitor) Run(ctx context.Context) {
	if m.Interval <= 0 {
		m.Interval = time.Minute
	}
	now := m.Now
	if now == nil {
		now = time.Now
	}
	t := time.NewTicker(m.Interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case at := <-t.C:
			m.Registry.Refresh(ctx, at)
			_ = now
		}
	}
}
