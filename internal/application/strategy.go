package application

import (
	"context"
	"errors"
	"shuijie/internal/domain"
	"time"
)

func BuildPlan(ctx context.Context, sev domain.Severity, inflow float64, registry *PumpRegistry, site string, now time.Time) (domain.DrainStrategy, error) {
	if registry == nil {
		return domain.DrainStrategy{}, errors.New("pump registry required")
	}
	select {
	case <-ctx.Done():
		return domain.DrainStrategy{}, ctx.Err()
	default:
	}
	return domain.BuildDrainStrategy(sev, inflow, registry.ForSite(site), now), nil
}
func PlanDescription(s domain.DrainStrategy) string {
	if s.Sufficient() {
		return "排水策略可执行"
	}
	return "无健康泵组，需人工接管"
}
