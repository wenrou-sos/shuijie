package domain

import "fmt"

func (s Severity) Rank() int {
	switch s {
	case SeverityNormal:
		return 0
	case SeverityWatch:
		return 1
	case SeverityWarning:
		return 2
	case SeverityCritical:
		return 3
	}
	return -1
}
func MaxSeverity(a, b Severity) Severity {
	if a.Rank() >= b.Rank() {
		return a
	}
	return b
}
func (s Severity) String() string { return string(s) }
func ParseSeverity(v string) (Severity, error) {
	s := Severity(v)
	if s.Rank() < 0 {
		return "", fmt.Errorf("unknown severity %q", v)
	}
	return s, nil
}
