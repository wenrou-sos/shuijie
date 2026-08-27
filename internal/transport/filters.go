package transport

import (
	"fmt"
	"net/url"
	"shuijie/internal/domain"
	"strings"
)

func filterFromQuery(q url.Values) domain.AlertFilter {
	f := domain.AlertFilter{SiteID: strings.TrimSpace(q.Get("site_id"))}
	for _, v := range q["severity"] {
		if s, e := domain.ParseSeverity(v); e == nil {
			f.Severities = append(f.Severities, s)
		}
	}
	for _, v := range q["status"] {
		f.Statuses = append(f.Statuses, domain.AlertStatus(strings.TrimSpace(v)))
	}
	return f
}
func pagination(q url.Values) (int, int) {
	limit, offset := 50, 0
	if q.Get("limit") != "" {
		if _, e := fmt.Sscanf(q.Get("limit"), "%d", &limit); e != nil {
			limit = 50
		}
	}
	if q.Get("offset") != "" {
		if _, e := fmt.Sscanf(q.Get("offset"), "%d", &offset); e != nil {
			offset = 0
		}
	}
	if limit < 1 {
		limit = 1
	}
	if limit > 200 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
func slicePage[T any](items []T, limit, offset int) []T {
	if offset >= len(items) {
		return []T{}
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	return items[offset:end]
}
