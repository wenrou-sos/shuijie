package worker

import (
	"context"
	"errors"
	"fmt"
	"shuijie/internal/domain"
	"sync"
	"testing"
)

type cancelingFailureNotifier struct {
	mu     sync.Mutex
	cancel context.CancelFunc
	calls  []string
}

func (n *cancelingFailureNotifier) Send(_ context.Context, target string, _ domain.Alert) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.calls = append(n.calls, target)
	if len(n.calls) == 1 {
		n.cancel()
	}
	return fmt.Errorf("notification backend unavailable")
}

func (n *cancelingFailureNotifier) Calls() []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]string(nil), n.calls...)
}

func TestNotifyEscalationStopsWhenContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	notifier := &cancelingFailureNotifier{cancel: cancel}
	alert := domain.Alert{
		ID: "alert-cancel-1",
		Plan: domain.ResponsePlan{EscalationTargets: []string{
			"shift-lead",
			"mine-manager",
			"rescue-team",
		}},
	}

	err := NotifyEscalation(ctx, notifier, alert)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
	if calls := notifier.Calls(); len(calls) != 1 || calls[0] != "shift-lead" {
		t.Fatalf("notification delivery continued after cancellation: %v", calls)
	}
}
