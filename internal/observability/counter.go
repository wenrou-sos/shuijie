package observability

import (
	"sync"
	"sync/atomic"
)

type Counters struct {
	readings, alerts, duplicates uint64
	mu                           sync.RWMutex
	lastError                    string
}

func (c *Counters) Reading()   { atomic.AddUint64(&c.readings, 1) }
func (c *Counters) Alert()     { atomic.AddUint64(&c.alerts, 1) }
func (c *Counters) Duplicate() { atomic.AddUint64(&c.duplicates, 1) }
func (c *Counters) Values() (uint64, uint64, uint64, string) {
	return atomic.LoadUint64(&c.readings), atomic.LoadUint64(&c.alerts), atomic.LoadUint64(&c.duplicates), c.Error()
}
func (c *Counters) SetError(e error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e == nil {
		c.lastError = ""
	} else {
		c.lastError = e.Error()
	}
}
func (c *Counters) Error() string { c.mu.RLock(); defer c.mu.RUnlock(); return c.lastError }
