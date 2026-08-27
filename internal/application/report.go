package application

import (
	"context"
	"fmt"
	"shuijie/internal/domain"
	"time"
)

type SiteReport struct {
	SiteID      string
	Window      domain.WaterWindow
	Severity    domain.Severity
	OpenAlerts  int
	GeneratedAt time.Time
}

func (s *Service) BuildSiteReport(ctx context.Context, site string, metric domain.Metric, end time.Time) (SiteReport, error) {
	if err := domain.ValidateSiteID(site); err != nil {
		return SiteReport{}, err
	}
	select {
	case <-ctx.Done():
		return SiteReport{}, ctx.Err()
	default:
	}
	w := WindowFor(s, site, metric, end)
	sev := s.thresholds[metric].Classify(w.Max, domain.SeverityNormal)
	count := 0
	for _, a := range s.Alerts() {
		if a.SiteID == site && a.Active() {
			count++
		}
	}
	return SiteReport{SiteID: site, Window: w, Severity: sev, OpenAlerts: count, GeneratedAt: end}, nil
}
func (r SiteReport) Summary() string {
	return fmt.Sprintf("site=%s metric=%s samples=%d severity=%s active=%d", r.SiteID, r.Window.Metric, len(r.Window.Samples), r.Severity, r.OpenAlerts)
}
