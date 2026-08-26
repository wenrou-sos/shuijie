package domain

import (
	"errors"
	"sort"
	"time"
)

type Assignment struct {
	ID, AlertID, Role, Person string
	AcceptedAt                *time.Time
	CompletedAt               *time.Time
	Status                    string
}

func (a *Assignment) Accept(person string, at time.Time) error {
	if a.Status != "pending" {
		return errors.New("assignment not pending")
	}
	if person == "" {
		return errors.New("person required")
	}
	a.Person = person
	a.AcceptedAt = &at
	a.Status = "accepted"
	return nil
}
func (a *Assignment) Complete(at time.Time) error {
	if a.Status != "accepted" {
		return errors.New("assignment not accepted")
	}
	a.CompletedAt = &at
	a.Status = "completed"
	return nil
}
func SortAssignments(xs []Assignment) {
	sort.Slice(xs, func(i, j int) bool { return xs[i].ID < xs[j].ID })
}
