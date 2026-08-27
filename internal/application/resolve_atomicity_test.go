package application

import (
	"context"
	"errors"
	"shuijie/internal/domain"
	"shuijie/internal/store"
	"testing"
	"time"
)

func TestResolveDoesNotCommitWithoutEvidence(t *testing.T) {
	db := store.NewMemory()
	service := New(db)
	now := time.Now().UTC()
	reading := domain.Reading{
		SiteID:     "mine-a",
		SensorID:   "water-7",
		Metric:     domain.MetricWaterLevel,
		Value:      20,
		CollectedAt: now,
		ReceivedAt:  now,
		Sequence:    1,
	}
	alert, inserted, err := service.Ingest(context.Background(), reading)
	if err != nil || !inserted {
		t.Fatalf("ingest reading: inserted=%v err=%v", inserted, err)
	}
	if _, err := service.Acknowledge(context.Background(), alert.ID, "dispatcher"); err != nil {
		t.Fatalf("acknowledge alert: %v", err)
	}
	if _, err := service.Escalate(context.Background(), alert.ID, "dispatcher"); err != nil {
		t.Fatalf("escalate alert: %v", err)
	}

	existing := domain.EvidenceBundle{AlertID: alert.ID}
	if err := existing.Add("previous sealed evidence"); err != nil {
		t.Fatalf("add existing evidence: %v", err)
	}
	if err := existing.Seal(now); err != nil {
		t.Fatalf("seal existing evidence: %v", err)
	}
	if err := db.SaveEvidence(existing); err != nil {
		t.Fatalf("seed evidence conflict: %v", err)
	}

	if _, _, err := service.Resolve(context.Background(), alert.ID, "reviewer"); !errors.Is(err, store.ErrDuplicate) {
		t.Fatalf("resolve error = %v, want duplicate evidence error", err)
	}
	persisted, err := db.GetAlert(alert.ID)
	if err != nil {
		t.Fatalf("load alert after failed resolve: %v", err)
	}
	if persisted.Status != domain.AlertEscalated {
		t.Fatalf("failed resolve committed status %q, want %q", persisted.Status, domain.AlertEscalated)
	}
	persistedEvidence, err := db.Evidence(alert.ID)
	if err != nil {
		t.Fatalf("load evidence after failed resolve: %v", err)
	}
	if persistedEvidence.Digest != existing.Digest {
		t.Fatalf("failed resolve replaced existing evidence: got %s want %s", persistedEvidence.Digest, existing.Digest)
	}
}
