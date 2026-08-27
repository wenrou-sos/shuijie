package transport

import (
	"encoding/json"
	"errors"
	"net/http"
	"shuijie/internal/application"
	"shuijie/internal/domain"
	"shuijie/internal/store"
	"strings"
	"time"
)

type Server struct{ Svc *application.Service }
type readingRequest struct {
	SiteID      string        `json:"site_id"`
	SensorID    string        `json:"sensor_id"`
	Metric      domain.Metric `json:"metric"`
	Value       float64       `json:"value"`
	CollectedAt time.Time     `json:"collected_at"`
	Sequence    int64         `json:"sequence"`
}

func (s Server) Routes() *http.ServeMux {
	m := http.NewServeMux()
	m.HandleFunc("/healthz", s.health)
	m.HandleFunc("/readyz", s.health)
	m.HandleFunc("/v1/readings", s.reading)
	m.HandleFunc("/v1/alerts", s.alerts)
	m.HandleFunc("/v1/alerts/", s.alertAction)
	return m
}
func (s Server) health(w http.ResponseWriter, r *http.Request) {
	write(w, http.StatusOK, map[string]string{"status": "ok"})
}
func (s Server) reading(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var q readingRequest
	if json.NewDecoder(r.Body).Decode(&q) != nil {
		writeErr(w, 400, "invalid json")
		return
	}
	a, inserted, err := s.Svc.Ingest(r.Context(), domain.Reading{SiteID: q.SiteID, SensorID: q.SensorID, Metric: q.Metric, Value: q.Value, CollectedAt: q.CollectedAt, ReceivedAt: time.Now().UTC(), Sequence: q.Sequence})
	if err != nil {
		writeErr(w, 422, err.Error())
		return
	}
	if !inserted {
		write(w, 200, map[string]any{"deduplicated": true})
		return
	}
	write(w, 201, a)
}
func (s Server) alerts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, 405, "method not allowed")
		return
	}
	write(w, 200, s.Svc.Alerts())
}
func (s Server) alertAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 {
		writeErr(w, 404, "not found")
		return
	}
	id, action := parts[2], parts[3]
	if r.Method != http.MethodPost {
		writeErr(w, 405, "method not allowed")
		return
	}
	var a domain.Alert
	var e domain.EvidenceBundle
	var err error
	switch action {
	case "ack":
		a, err = s.Svc.Transition(r.Context(), id, domain.AlertAcknowledged, "operator")
	case "escalate":
		a, err = s.Svc.Transition(r.Context(), id, domain.AlertEscalated, "operator")
	case "resolve":
		a, e, err = s.Svc.Resolve(r.Context(), id, "operator")
	default:
		writeErr(w, 404, "unknown action")
		return
	}
	if err != nil {
		code := 409
		if errors.Is(err, storeErrNotFound) {
			code = 404
		}
		writeErr(w, code, err.Error())
		return
	}
	if action == "resolve" {
		write(w, 200, map[string]any{"alert": a, "evidence": e})
		return
	}
	write(w, 200, a)
}

var storeErrNotFound = store.ErrNotFound

func write(w http.ResponseWriter, code int, v any) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
func writeErr(w http.ResponseWriter, code int, msg string) {
	write(w, code, map[string]string{"error": msg})
}
