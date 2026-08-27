package application

import (
	"context"
	"shuijie/internal/domain"
	"time"
)

func (s *Service) AcceptReading(ctx context.Context, r domain.Reading) (domain.Quality, error) {
	if err := r.Validate(); err != nil {
		return domain.QualityRejected, err
	}
	return domain.DefaultQualityPolicy().Assess(r, time.Now().UTC()), nil
}
func WindowFor(s *Service, site string, metric domain.Metric, end time.Time) domain.WaterWindow {
	return domain.BuildWindow(site, metric, s.db.Readings(site, metric), end.Add(-10*time.Minute).Unix(), end.Unix())
}
