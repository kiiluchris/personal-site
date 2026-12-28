package core

// These tests are the spec. They fail until you implement core.go.
// Add your own as you go: the concurrent-key test at the bottom is a stub for you to finish.

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// seqDice returns the given numbers in order, then 0.99 forever (nothing lost).
type seqDice struct {
	vals []float64
	i    int
}

func (d *seqDice) Float64() float64 {
	if d.i >= len(d.vals) {
		return 0.99
	}
	v := d.vals[d.i]
	d.i++
	return v
}

type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time          { return c.t }
func (c *fakeClock) Advance(d time.Duration) { c.t = c.t.Add(d) }

// seqIDs returns id-1, id-2 and so on.
type seqIDs struct{ n int }

func (s *seqIDs) NewID() string {
	s.n++
	return fmt.Sprintf("id-%d", s.n)
}

func newTestService(dice Dice) (*Service, *fakeClock) {
	clock := &fakeClock{t: time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC)}
	return NewService(Config{SessionTTL: time.Hour, MaxSessions: 100}, dice, clock, &seqIDs{}), clock
}

func mustSession(t *testing.T, s *Service) string {
	t.Helper()
	id, err := s.NewSession(context.Background())
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	if id == "" {
		t.Fatal("NewSession returned an empty id")
	}
	return id
}

func pay(t *testing.T, s *Service, req PayRequest) PayResult {
	t.Helper()
	res, err := s.Pay(context.Background(), req)
	if err != nil {
		t.Fatalf("Pay(%+v): %v", req, err)
	}
	return res
}

func charges(t *testing.T, s *Service, id string) int {
	t.Helper()
	sum, err := s.Summary(context.Background(), id)
	if err != nil {
		t.Fatalf("Summary: %v", err)
	}
	return sum.Charges
}

func TestNoChaosChargesOnce(t *testing.T) {
	s, _ := newTestService(&seqDice{})
	id := mustSession(t, s)
	res := pay(t, s, PayRequest{SessionID: id, Amount: 1000, Chaos: 0.4})
	if res.Outcome != Charged || res.ChargeID == "" {
		t.Fatalf("got %v %q, want charged with an id", res.Outcome, res.ChargeID)
	}
	if got := charges(t, s, id); got != 1 {
		t.Fatalf("charges = %d, want 1", got)
	}
}

func TestRequestLostHasNoSideEffects(t *testing.T) {
	// Chaos 0.4 means each roll below 0.2 loses something. First roll: request lost.
	s, _ := newTestService(&seqDice{vals: []float64{0.1}})
	id := mustSession(t, s)
	if res := pay(t, s, PayRequest{SessionID: id, Amount: 1000, Chaos: 0.4}); res.Outcome != RequestLost {
		t.Fatalf("outcome = %v, want request_lost", res.Outcome)
	}
	if got := charges(t, s, id); got != 0 {
		t.Fatalf("charges = %d, want 0: a lost request must not charge", got)
	}
}

func TestReplyLostStillCharges(t *testing.T) {
	// First roll keeps the request, second loses the reply.
	s, _ := newTestService(&seqDice{vals: []float64{0.9, 0.1}})
	id := mustSession(t, s)
	if res := pay(t, s, PayRequest{SessionID: id, Amount: 1000, Chaos: 0.4}); res.Outcome != ReplyLost {
		t.Fatalf("outcome = %v, want reply_lost", res.Outcome)
	}
	if got := charges(t, s, id); got != 1 {
		t.Fatalf("charges = %d, want 1: the work happened even though the reply didn't arrive", got)
	}
}

func TestRetryWithoutKeyDoubleCharges(t *testing.T) {
	// Attempt 1: reply lost (charged). Attempt 2: clean. No key, so the server can't tell.
	s, _ := newTestService(&seqDice{vals: []float64{0.9, 0.1, 0.9, 0.9}})
	id := mustSession(t, s)
	pay(t, s, PayRequest{SessionID: id, Amount: 1000, Chaos: 0.4})
	pay(t, s, PayRequest{SessionID: id, Amount: 1000, Chaos: 0.4})
	if got := charges(t, s, id); got != 2 {
		t.Fatalf("charges = %d, want 2 (that's the bug the page demonstrates)", got)
	}
}

func TestRetryWithKeyReplays(t *testing.T) {
	s, _ := newTestService(&seqDice{vals: []float64{0.9, 0.1, 0.9, 0.9}})
	id := mustSession(t, s)
	first := pay(t, s, PayRequest{SessionID: id, IdempotencyKey: "pay-1", Amount: 1000, Chaos: 0.4})
	second := pay(t, s, PayRequest{SessionID: id, IdempotencyKey: "pay-1", Amount: 1000, Chaos: 0.4})
	if second.Outcome != Replayed {
		t.Fatalf("second outcome = %v, want replayed", second.Outcome)
	}
	if second.ChargeID != first.ChargeID {
		t.Fatalf("replay returned charge %q, want the original %q", second.ChargeID, first.ChargeID)
	}
	if got := charges(t, s, id); got != 1 {
		t.Fatalf("charges = %d, want 1", got)
	}
}

func TestKeysAreScopedToSessions(t *testing.T) {
	s, _ := newTestService(&seqDice{})
	a, b := mustSession(t, s), mustSession(t, s)
	pay(t, s, PayRequest{SessionID: a, IdempotencyKey: "same", Amount: 1000})
	if res := pay(t, s, PayRequest{SessionID: b, IdempotencyKey: "same", Amount: 1000}); res.Outcome != Charged {
		t.Fatalf("outcome = %v, want charged: one visitor's key must not affect another's", res.Outcome)
	}
}

func TestUnknownSession(t *testing.T) {
	s, _ := newTestService(&seqDice{})
	_, err := s.Pay(context.Background(), PayRequest{SessionID: "nope", Amount: 1000})
	if !errors.Is(err, ErrNoSession) {
		t.Fatalf("err = %v, want ErrNoSession", err)
	}
}

func TestBadInput(t *testing.T) {
	s, _ := newTestService(&seqDice{})
	id := mustSession(t, s)
	for _, req := range []PayRequest{
		{SessionID: id, Amount: 0},
		{SessionID: id, Amount: -5},
		{SessionID: id, Amount: 1000, Chaos: 0.95},
		{SessionID: id, Amount: 1000, Chaos: -0.1},
	} {
		if _, err := s.Pay(context.Background(), req); !errors.Is(err, ErrBadRequest) {
			t.Errorf("Pay(%+v) err = %v, want ErrBadRequest", req, err)
		}
	}
}

func TestSessionsExpire(t *testing.T) {
	s, clock := newTestService(&seqDice{})
	id := mustSession(t, s)
	clock.Advance(2 * time.Hour)
	if removed := s.Sweep(context.Background()); removed != 1 {
		t.Fatalf("Sweep removed %d, want 1", removed)
	}
	if _, err := s.Summary(context.Background(), id); !errors.Is(err, ErrNoSession) {
		t.Fatalf("err = %v, want ErrNoSession after expiry", err)
	}
}

func TestConcurrentSameKeyChargesOnce(t *testing.T) {
	t.Skip("TODO(chris): fire ~50 goroutines paying with the same key at once, then assert exactly one charge. Run with -race.")
}
