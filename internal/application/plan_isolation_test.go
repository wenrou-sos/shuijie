package application_test

import (
	"context"
	"shuijie/internal/application"
	"shuijie/internal/domain"
	"shuijie/internal/store"
	"testing"
	"time"
)

func TestAlertPlansRemainIsolatedAcrossRequestsAndServices(t *testing.T) {
	ctx := context.Background()
	firstService := application.New(store.NewMemory())
	first := ingestCriticalAlert(t, ctx, firstService, "north-site", "north-sensor", 1)

	first.Plan.EvacuationZones[0] = "redacted-zone"
	first.Plan.Pumps[0].Mode = "disabled"
	first.Plan.EscalationTargets[0] = "preview-only"

	sameService := ingestCriticalAlert(t, ctx, firstService, "south-site", "south-sensor", 2)
	assertCriticalPlan(t, "same service", sameService.Plan)

	secondService := application.New(store.NewMemory())
	crossService := ingestCriticalAlert(t, ctx, secondService, "east-site", "east-sensor", 3)
	assertCriticalPlan(t, "new service", crossService.Plan)
}

func ingestCriticalAlert(t *testing.T, ctx context.Context, svc *application.Service, site, sensor string, sequence int64) domain.Alert {
	t.Helper()
	now := time.Now().UTC()
	alert, inserted, err := svc.Ingest(ctx, domain.Reading{
		SiteID: site, SensorID: sensor, Metric: domain.MetricWaterLevel,
		Value: 30, CollectedAt: now, ReceivedAt: now, Sequence: sequence,
	})
	if err != nil {
		t.Fatalf("ingest critical reading: %v", err)
	}
	if !inserted || alert.Status != domain.AlertOpen || alert.Severity != domain.SeverityCritical {
		t.Fatalf("unexpected ingest result: inserted=%v alert=%+v", inserted, alert)
	}
	return alert
}

func assertCriticalPlan(t *testing.T, scope string, plan domain.ResponsePlan) {
	t.Helper()
	if len(plan.EvacuationZones) != 2 || plan.EvacuationZones[0] != "-800m运输巷" || plan.EvacuationZones[1] != "中央水仓" {
		t.Fatalf("%s reused mutated evacuation zones: %v", scope, plan.EvacuationZones)
	}
	if len(plan.Pumps) != 2 || plan.Pumps[0].PumpID != "pump-main" || plan.Pumps[0].Mode != "drain" {
		t.Fatalf("%s reused mutated pump actions: %+v", scope, plan.Pumps)
	}
	if len(plan.EscalationTargets) != 2 || plan.EscalationTargets[0] != "mine-manager" || plan.EscalationTargets[1] != "rescue-team" {
		t.Fatalf("%s reused mutated escalation targets: %v", scope, plan.EscalationTargets)
	}
}
