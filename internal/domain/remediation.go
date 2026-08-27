package domain

import (
	"errors"
	"strings"
	"time"
)

type Remediation struct {
	ID, AlertID, Zone, Instruction, Owner string
	DueAt                                 time.Time
	Status                                string
	CompletedAt                           *time.Time
	Evidence                              []string
}

func NewRemediation(id, alert, zone, instruction, owner string, due time.Time) (Remediation, error) {
	if id == "" || alert == "" || strings.TrimSpace(zone) == "" || strings.TrimSpace(instruction) == "" || owner == "" {
		return Remediation{}, errors.New("remediation fields required")
	}
	if due.IsZero() {
		return Remediation{}, errors.New("due time required")
	}
	return Remediation{ID: id, AlertID: alert, Zone: zone, Instruction: instruction, Owner: owner, DueAt: due, Status: "pending"}, nil
}
func (r *Remediation) Start(at time.Time) error {
	if r.Status != "pending" {
		return errors.New("remediation cannot start")
	}
	r.Status = "in_progress"
	return nil
}
func (r *Remediation) Complete(at time.Time, evidence string) error {
	if r.Status != "in_progress" {
		return errors.New("remediation not in progress")
	}
	if strings.TrimSpace(evidence) == "" {
		return errors.New("evidence required")
	}
	r.Status = "completed"
	r.CompletedAt = &at
	r.Evidence = append(r.Evidence, evidence)
	return nil
}
func (r Remediation) Overdue(now time.Time) bool {
	return r.Status != "completed" && now.After(r.DueAt)
}
func (r Remediation) Progress() float64 {
	if r.Status == "completed" {
		return 1
	}
	if r.Status == "in_progress" {
		return .5
	}
	return 0
}
