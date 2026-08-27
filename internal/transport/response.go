package transport

import (
	"encoding/json"
	"net/http"
	"time"
)

type page[T any] struct {
	Items []T       `json:"items"`
	Count int       `json:"count"`
	At    time.Time `json:"at"`
}

func writePage[T any](w http.ResponseWriter, code int, items []T) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(page[T]{Items: items, Count: len(items), At: time.Now().UTC()})
}
func requestID(r *http.Request) string {
	if v := r.Header.Get("x-request-id"); v != "" {
		return v
	}
	return time.Now().UTC().Format("20060102T150405.000000000Z")
}
