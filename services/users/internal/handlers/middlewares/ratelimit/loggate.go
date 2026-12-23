package ratelimit

import (
	"sync"
	"time"
)

type logSlot struct {
	key   string
	until time.Time
}

// logGate suppresses duplicate refusal log lines until an identity's budget has
// recovered. A fixed ring keeps the gate bounded no matter how many identities
// are refused; duplicate lines across replicas are bounded by the replica count.
type logGate struct {
	mu    sync.Mutex
	slots []logSlot
	next  int
}

func newLogGate() *logGate {
	return &logGate{slots: make([]logSlot, refusalLogSlots)}
}

func (g *logGate) allow(key string, hold time.Duration, now time.Time) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, slot := range g.slots {
		if slot.key == key && slot.until.After(now) {
			return false
		}
	}
	if hold <= 0 {
		hold = time.Second
	}
	g.slots[g.next] = logSlot{key: key, until: now.Add(hold)}
	g.next = (g.next + 1) % len(g.slots)
	return true
}
