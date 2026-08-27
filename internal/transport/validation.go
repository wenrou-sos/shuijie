package transport

import (
	"encoding/json"
	"net/http"
	"shuijie/internal/domain"
	"strings"
)

type errorEnvelope struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Hint    string `json:"hint,omitempty"`
}

func decodeJSON(r *http.Request, dst any) error {
	if ct := r.Header.Get("content-type"); ct != "" && !strings.HasPrefix(ct, "application/json") {
		return &requestError{http.StatusUnsupportedMediaType, "content type must be application/json"}
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

type requestError struct {
	status  int
	message string
}

func (e *requestError) Error() string { return e.message }
func validateReading(r readingRequest) error {
	if err := domain.ValidateSiteID(r.SiteID); err != nil {
		return err
	}
	return (domain.Reading{SiteID: r.SiteID, SensorID: r.SensorID, Metric: r.Metric, Value: r.Value, CollectedAt: r.CollectedAt, ReceivedAt: r.CollectedAt, Sequence: r.Sequence}).Validate()
}
