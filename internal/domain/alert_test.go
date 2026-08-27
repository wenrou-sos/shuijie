package domain

import (
	"testing"
	"time"
)

func TestAlertTransitions(t *testing.T) {
	a := Alert{Status: AlertOpen, Version: 1}
	if err := a.Transition(AlertResolved, "x", time.Now()); err == nil {
		t.Fatal("illegal transition accepted")
	}
	if err := a.Transition(AlertAcknowledged, "x", time.Now()); err != nil || a.AcknowledgedBy != "x" {
		t.Fatalf("ack failed: %v", err)
	}
}
func TestEvidenceDigestStable(t *testing.T) {
	a := EvidenceBundle{AlertID: "a"}
	_ = a.Add("one")
	_ = a.Add("two")
	if err := a.Seal(time.Now()); err != nil || len(a.Digest) != 64 {
		t.Fatal("not sealed")
	}
	if err := a.Add("three"); err == nil {
		t.Fatal("sealed evidence mutated")
	}
}
