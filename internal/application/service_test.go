package application

import (
	"context"
	"shuijie/internal/domain"
	"shuijie/internal/store"
	"testing"
	"time"
)

func TestIngestIsIdempotent(t *testing.T) {
	s := New(store.NewMemory())
	r := domain.Reading{SiteID: "a", SensorID: "w", Metric: domain.MetricWaterLevel, Value: 20, CollectedAt: time.Now().UTC(), ReceivedAt: time.Now().UTC(), Sequence: 1}
	if _, ok, e := s.Ingest(context.Background(), r); e != nil || !ok {
		t.Fatalf("first: %v", e)
	}
	if _, ok, e := s.Ingest(context.Background(), r); e != nil || ok {
		t.Fatalf("duplicate: %v %v", ok, e)
	}
	if len(s.Alerts()) != 1 {
		t.Fatal("duplicate alert")
	}
}
func TestResolveSealsEvidence(t *testing.T) {
	s := New(store.NewMemory())
	r := domain.Reading{SiteID: "a", SensorID: "w", Metric: domain.MetricWaterLevel, Value: 20, CollectedAt: time.Now().UTC(), ReceivedAt: time.Now().UTC(), Sequence: 1}
	a, _, _ := s.Ingest(context.Background(), r)
	if _, err := s.Transition(context.Background(), a.ID, domain.AlertAcknowledged, "op"); err != nil {
		t.Fatalf("ack: %v", err)
	}
	if _, err := s.Transition(context.Background(), a.ID, domain.AlertEscalated, "op"); err != nil {
		t.Fatalf("escalate: %v", err)
	}
	_, e, err := s.Resolve(context.Background(), a.ID, "op")
	if err != nil || e.Digest == "" {
		t.Fatalf("resolve: %v", err)
	}
}
