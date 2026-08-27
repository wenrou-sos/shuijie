package transport

import (
	"errors"
	"net/url"
	"strings"
)

var ErrBadPath = errors.New("bad resource path")

func parseAlertPath(raw string) (string, string, error) {
	u, err := url.PathUnescape(raw)
	if err != nil {
		return "", "", ErrBadPath
	}
	p := strings.Split(strings.Trim(u, "/"), "/")
	if len(p) != 4 || p[0] != "v1" || p[1] != "alerts" || p[2] == "" || p[3] == "" {
		return "", "", ErrBadPath
	}
	return p[2], p[3], nil
}
func allowedAction(v string) bool {
	switch v {
	case "ack", "escalate", "resolve", "archive":
		return true
	}
	return false
}
