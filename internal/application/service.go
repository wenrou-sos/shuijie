package application

import (
	"context"
	"fmt"
	"shuijie/internal/domain"
	"shuijie/internal/store"
	"sync/atomic"
	"time"
)

type Service struct {
	db         *store.Memory
	id         uint64
	thresholds map[domain.Metric]domain.Threshold
	plans      map[domain.Severity]domain.ResponsePlan
}

func New(db *store.Memory) *Service {
	return &Service{
		db: db,
		thresholds: map[domain.Metric]domain.Threshold{
			domain.MetricWaterLevel: domain.DefaultThreshold(domain.MetricWaterLevel),
			domain.MetricInflow:     domain.DefaultThreshold(domain.MetricInflow),
			domain.MetricBorehole:   domain.DefaultThreshold(domain.MetricBorehole),
		},
		plans: map[domain.Severity]domain.ResponsePlan{
			domain.SeverityWatch:    domain.PlanFor(domain.SeverityWatch),
			domain.SeverityWarning:  domain.PlanFor(domain.SeverityWarning),
			domain.SeverityCritical: domain.PlanFor(domain.SeverityCritical),
		},
	}
}
func (s *Service) Ingest(ctx context.Context, r domain.Reading) (domain.Alert, bool, error) {
	inserted, err := s.db.PutReading(ctx, r)
	if err != nil {
		return domain.Alert{}, false, err
	}
	if !inserted {
		return domain.Alert{}, false, nil
	}
	now := time.Now().UTC()
	w := domain.BuildWindow(r.SiteID, r.Metric, s.db.Readings(r.SiteID, r.Metric), now.Add(-10*time.Minute).Unix(), now.Unix())
	sev := s.thresholds[r.Metric].Classify(w.Max, domain.SeverityNormal)
	if sev == domain.SeverityNormal {
		return domain.Alert{}, true, nil
	}
	a := domain.Alert{ID: fmt.Sprintf("a-%d", atomic.AddUint64(&s.id, 1)), SiteID: r.SiteID, Rule: string(r.Metric), Severity: sev, Status: domain.AlertOpen, WindowEnd: time.Unix(w.EndUnix, 0), CreatedAt: now, UpdatedAt: now, Version: 1, Plan: s.plans[sev].Clone()}
	a, err = s.db.CreateAlert(a)
	return a, true, err
}
func (s *Service) Transition(ctx context.Context, id string, next domain.AlertStatus, actor string) (domain.Alert, error) {
	a, err := s.db.GetAlert(id)
	if err != nil {
		return domain.Alert{}, err
	}
	old := a.Version
	if err = a.Transition(next, actor, time.Now().UTC()); err != nil {
		return domain.Alert{}, err
	}
	if err = s.db.UpdateAlert(a, old); err != nil {
		return domain.Alert{}, err
	}
	return a, nil
}
func (s *Service) Resolve(ctx context.Context, id, actor string) (domain.Alert, domain.EvidenceBundle, error) {
	a, err := s.db.GetAlert(id)
	if err != nil {
		return domain.Alert{}, domain.EvidenceBundle{}, err
	}
	old := a.Version
	now := time.Now().UTC()
	if err = a.Transition(domain.AlertResolved, actor, now); err != nil {
		return domain.Alert{}, domain.EvidenceBundle{}, err
	}
	e, err := buildResolutionEvidence(a, actor, now)
	if err != nil {
		return domain.Alert{}, domain.EvidenceBundle{}, err
	}
	// Persist the transition and the sealed evidence together: the store
	// commits both only when they succeed, so a duplicate-evidence or
	// version-conflict error leaves the prior alert state and existing
	// evidence in place rather than marking the alert resolved.
	resolved, saved, err := s.db.ResolveAlert(a, old, e)
	if err != nil {
		return domain.Alert{}, domain.EvidenceBundle{}, err
	}
	return resolved, saved, nil
}

func buildResolutionEvidence(a domain.Alert, actor string, sealedAt time.Time) (domain.EvidenceBundle, error) {
	evidence := domain.EvidenceBundle{AlertID: a.ID}
	entries := []string{
		fmt.Sprintf("alert=%s severity=%s actor=%s", a.ID, a.Severity, actor),
		fmt.Sprintf("plan-zones=%v pumps=%v", a.Plan.EvacuationZones, a.Plan.Pumps),
	}
	for _, entry := range entries {
		if err := evidence.Add(entry); err != nil {
			return domain.EvidenceBundle{}, err
		}
	}
	if err := evidence.Seal(sealedAt); err != nil {
		return domain.EvidenceBundle{}, err
	}
	return evidence, nil
}
