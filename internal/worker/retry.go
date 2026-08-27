package worker

import (
	"context"
	"shuijie/internal/application"
	"shuijie/internal/domain"
)

func NotifyEscalation(ctx context.Context, n application.Notifier, a domain.Alert) error {
	for _, target := range a.Plan.EscalationTargets {
		if err := application.RetryNotify(ctx, n, target, a, 3); err != nil {
			return err
		}
	}
	return nil
}
