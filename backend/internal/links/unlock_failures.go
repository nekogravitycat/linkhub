package links

import (
	"sync"
	"time"
)

// failureWindowHours is how far back get looks. Failures are kept in
// one bucket per hour, so the window is accurate to within an hour.
const failureWindowHours = 24

// UnlockFailures summarizes recent wrong-password attempts on a locked link.
// It is informational only (surfaced in the admin UI); nothing is ever blocked
// based on it, so an attacker cannot lock legitimate visitors out.
type UnlockFailures struct {
	Count  int
	LastAt time.Time
}

type failureWindow struct {
	hours  [failureWindowHours]int64 // unix hour each bucket currently represents
	counts [failureWindowHours]int
	lastAt time.Time
}

// unlockFailureTracker counts failed unlock attempts per slug, in memory.
// Counts reset on restart, which is acceptable for an observability signal.
// Only failures against existing locked links are recorded, so the number of
// keys is bounded by the number of locked links, not by attacker input.
type unlockFailureTracker struct {
	mu  sync.Mutex
	m   map[string]*failureWindow
	now func() time.Time
}

func newUnlockFailureTracker() *unlockFailureTracker {
	return &unlockFailureTracker{m: map[string]*failureWindow{}, now: time.Now}
}

func (t *unlockFailureTracker) record(slug string) {
	now := t.now()
	h := now.Unix() / 3600
	i := h % failureWindowHours

	t.mu.Lock()
	defer t.mu.Unlock()

	w, ok := t.m[slug]
	if !ok {
		w = &failureWindow{}
		t.m[slug] = w
	}
	if w.hours[i] != h {
		w.hours[i] = h
		w.counts[i] = 0
	}
	w.counts[i]++
	w.lastAt = now
}

func (t *unlockFailureTracker) get(slug string) UnlockFailures {
	h := t.now().Unix() / 3600

	t.mu.Lock()
	defer t.mu.Unlock()

	w, ok := t.m[slug]
	if !ok {
		return UnlockFailures{}
	}

	var res UnlockFailures
	for i := range w.hours {
		if h-w.hours[i] < failureWindowHours {
			res.Count += w.counts[i]
		}
	}
	if res.Count == 0 {
		// Everything aged out; drop the entry so idle slugs cost nothing.
		delete(t.m, slug)
		return UnlockFailures{}
	}
	res.LastAt = w.lastAt
	return res
}

func (t *unlockFailureTracker) reset(slug string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.m, slug)
}
