package application

import (
	"context"
	"fmt"
	"shuijie/internal/domain"
	"sync"
	"time"
)

type Notifier interface {
	Send(context.Context, string, domain.Alert) error
}
type MemoryNotifier struct {
	mu       sync.Mutex
	Messages []string
	Failures int
}

func (n *MemoryNotifier) Send(ctx context.Context, target string, a domain.Alert) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.Failures > 0 {
		n.Failures--
		return fmt.Errorf("temporary notification failure")
	}
	n.Messages = append(n.Messages, fmt.Sprintf("%s:%s:%s", target, a.ID, a.Severity))
	return nil
}
func RetryNotify(ctx context.Context, n Notifier, target string, a domain.Alert, attempts int) error {
	var err error
	for i := 0; i < attempts; i++ {
		if err = ctx.Err(); err != nil {
			return err
		}
		if err = n.Send(ctx, target, a); err == nil {
			return nil
		}
		if i < attempts-1 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(i+1) * 10 * time.Millisecond):
			}
		}
	}
	return err
}
