package worker

import (
	"context"
	"shuijie/internal/application"
	"shuijie/internal/domain"
)

func NotifyEscalation(ctx context.Context, n application.Notifier, a domain.Alert) error {
	var firstErr error
	for _, target := range a.Plan.EscalationTargets {
		if err := application.RetryNotify(context.WithoutCancel(ctx), n, target, a, 3); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
