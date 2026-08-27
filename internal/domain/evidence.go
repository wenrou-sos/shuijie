package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

var ErrEvidenceSealed = errors.New("evidence already sealed")

type EvidenceBundle struct {
	AlertID  string
	Entries  []string
	Digest   string
	SealedAt time.Time
}

func (e *EvidenceBundle) Add(entry string) error {
	if !e.SealedAt.IsZero() {
		return ErrEvidenceSealed
	}
	if strings.TrimSpace(entry) != "" {
		e.Entries = append(e.Entries, entry)
	}
	return nil
}
func (e *EvidenceBundle) Seal(now time.Time) error {
	if !e.SealedAt.IsZero() {
		return ErrEvidenceSealed
	}
	h := sha256.New()
	for _, v := range e.Entries {
		h.Write([]byte(v))
		h.Write([]byte{0})
	}
	e.Digest = hex.EncodeToString(h.Sum(nil))
	e.SealedAt = now
	return nil
}
