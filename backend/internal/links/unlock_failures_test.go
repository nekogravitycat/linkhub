package links

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func newTestTracker(now *time.Time) *unlockFailureTracker {
	t := newUnlockFailureTracker()
	t.now = func() time.Time { return *now }
	return t
}

func TestUnlockFailures_CountsWithinWindow(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	tr := newTestTracker(&now)

	tr.record("a")
	now = now.Add(5 * time.Hour)
	tr.record("a")
	tr.record("b")

	got := tr.get("a")
	assert.Equal(t, 2, got.Count)
	assert.Equal(t, now, got.LastAt)
	assert.Equal(t, 1, tr.get("b").Count)
	assert.Equal(t, 0, tr.get("missing").Count)
}

func TestUnlockFailures_AgesOut(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	tr := newTestTracker(&now)

	tr.record("a")
	now = now.Add(10 * time.Hour)
	tr.record("a")

	now = now.Add(15 * time.Hour) // first failure is now 25h old
	assert.Equal(t, 1, tr.get("a").Count)

	now = now.Add(10 * time.Hour) // both aged out
	assert.Equal(t, 0, tr.get("a").Count)
	_, kept := tr.m["a"]
	assert.False(t, kept, "fully aged-out entries are dropped")
}

func TestUnlockFailures_BucketReuseAfterWrap(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	tr := newTestTracker(&now)

	tr.record("a")
	tr.record("a")
	now = now.Add(24 * time.Hour) // same bucket index, a day later
	tr.record("a")
	assert.Equal(t, 1, tr.get("a").Count)
}

func TestUnlockFailures_Reset(t *testing.T) {
	now := time.Now()
	tr := newTestTracker(&now)
	tr.record("a")
	tr.reset("a")
	assert.Equal(t, 0, tr.get("a").Count)
}
