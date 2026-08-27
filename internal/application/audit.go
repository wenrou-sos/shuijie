package application

import (
	"fmt"
	"shuijie/internal/domain"
	"shuijie/internal/store"
	"sync"
	"time"
)

type AuditService struct {
	Log *store.EventLog
	mu  sync.Mutex
}

func NewAuditService() *AuditService { return &AuditService{Log: &store.EventLog{}} }
func (a *AuditService) Record(kind, entity, actor, detail string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Log.Append(store.AuditEvent{At: time.Now().UTC(), Kind: kind, Entity: entity, Actor: actor, Detail: detail})
}
func (a *AuditService) RecordAlert(alert domain.Alert, actor string) {
	a.Record("alert.state", alert.ID, actor, fmt.Sprintf("status=%s severity=%s version=%d", alert.Status, alert.Severity, alert.Version))
}
func (a *AuditService) ForAlert(id string) []store.AuditEvent { return a.Log.List(id) }
