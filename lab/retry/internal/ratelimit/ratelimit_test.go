package ratelimit

// These tests are the spec. They fail until you implement ratelimit.go.

import (
	"testing"
	"time"
)

var start = time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC)

// allowed makes n requests at the same instant and counts how many got through.
func allowed(l *Limiter, key string, n int, at time.Time) int {
	ok := 0
	for range n {
		if l.Allow(key, at) {
			ok++
		}
	}
	return ok
}

func TestBurstThenRefuse(t *testing.T) {
	l := New(60, 5)
	if got := allowed(l, "a", 8, start); got != 5 {
		t.Fatalf("allowed %d of 8 at once, want 5", got)
	}
}

func TestRecoversOverTime(t *testing.T) {
	l := New(60, 5) // one a second
	allowed(l, "a", 5, start)
	if got := allowed(l, "a", 5, start.Add(2*time.Second)); got != 2 {
		t.Fatalf("allowed %d two seconds later, want 2", got)
	}
}

func TestPartialRecoveryAddsUp(t *testing.T) {
	l := New(60, 1)
	allowed(l, "a", 1, start)
	if l.Allow("a", start.Add(500*time.Millisecond)) {
		t.Fatal("allowed after half a second, want refused")
	}
	if !l.Allow("a", start.Add(time.Second)) {
		t.Fatal("refused after a full second: being refused must not reset progress")
	}
}

func TestQuietClientsDontSaveUpExtra(t *testing.T) {
	l := New(60, 5)
	allowed(l, "a", 1, start)
	if got := allowed(l, "a", 20, start.Add(time.Hour)); got != 5 {
		t.Fatalf("allowed %d after an hour away, want 5", got)
	}
}

func TestClientsAreIndependent(t *testing.T) {
	l := New(60, 2)
	allowed(l, "a", 5, start)
	if got := allowed(l, "b", 5, start); got != 2 {
		t.Fatalf("b got %d, want 2: a's requests must not count against b", got)
	}
}

func TestForgetDropsOnlyIdleClients(t *testing.T) {
	l := New(60, 2)
	l.Allow("idle", start)
	l.Allow("active", start.Add(10*time.Minute))
	if got := l.Forget(start.Add(5 * time.Minute)); got != 1 {
		t.Fatalf("forgot %d clients, want 1", got)
	}
}

func TestConcurrentClientNeverExceedsBurst(t *testing.T) {
	t.Skip("TODO(chris): many goroutines, one key, one instant. How many should get through? Run with -race.")
}
