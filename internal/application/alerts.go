package application

import (
	"shuijie/internal/domain"
	"shuijie/internal/store"
)

func (s *Service) Alerts() []domain.Alert { return s.db.ListAlerts() }
func (s *Service) DB() *store.Memory      { return s.db }
