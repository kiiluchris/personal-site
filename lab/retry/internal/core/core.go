// Package core is the heart of the retry playground: sessions, idempotency and chaos.
//
// YOUR CODE. The types and signatures below are the contract the HTTP layer and the tests
// rely on; the bodies are yours. core_test.go is the spec. Make it pass, then add your own
// tests (the concurrency one is the fun one).
package core

import (
	"context"
	"errors"
	"time"
)

// Outcome is what happened to one attempt, as the client will experience it.
type Outcome int

const (
	// Charged: the server processed the payment and the reply arrived.
	Charged Outcome = iota + 1
	// Replayed: the key was seen before; the first result is returned, nothing new is charged.
	Replayed
	// RequestLost: chaos dropped the request before the server did anything. No side effects.
	RequestLost
	// ReplyLost: the server did the work (maybe charged), then chaos dropped the reply.
	ReplyLost
)

func (o Outcome) String() string {
	switch o {
	case Charged:
		return "charged"
	case Replayed:
		return "replayed"
	case RequestLost:
		return "request_lost"
	case ReplyLost:
		return "reply_lost"
	}
	return "unknown"
}

var (
	// ErrNoSession means the session doesn't exist or has expired.
	ErrNoSession = errors.New("core: no such session")
	// ErrBadRequest means the input can't be processed (amount, chaos or key out of range).
	ErrBadRequest = errors.New("core: bad request")
)

// PayRequest is one attempt from the client.
type PayRequest struct {
	SessionID string
	// IdempotencyKey is empty when the client didn't send one.
	IdempotencyKey string
	// Amount in the smallest currency unit (KES). Must be positive and small: this is a toy.
	Amount int64
	// Chaos is the total loss probability in [0, 0.8]. Half of it is spent on losing the
	// request, half on losing the reply, matching the browser simulation.
	Chaos float64
}

// PayResult is the server's view of one attempt.
type PayResult struct {
	Outcome  Outcome
	ChargeID string // set for Charged, Replayed and (if a charge happened) ReplyLost
}

// Summary is the source of truth the page shows after each payment.
type Summary struct {
	Charges  int // how many times money actually moved
	Attempts int // how many requests reached the server, lost or not
}

// Dice decides chaos. Tests pass a fixed sequence; production uses math/rand.
//
// TODO(chris): may two goroutines roll at the same time? Decide who guarantees that, the Dice or
// the Service, and write it here. IDs raises the same question. The test fakes have to keep
// whatever you promise.
type Dice interface {
	// Float64 returns a number in [0, 1).
	Float64() float64
}

// Clock lets tests control time for session expiry.
type Clock interface {
	Now() time.Time
}

// IDs supplies session and charge IDs. Production's are unguessable; a simulation's come from
// its seed, so the same seed gives the same trace.
type IDs interface {
	// NewID returns an ID it has never returned before.
	NewID() string
}

// Config tunes the service.
type Config struct {
	SessionTTL  time.Duration // sessions (and their keys) disappear after this; e.g. 1h
	MaxSessions int           // hard cap so memory can't grow without bound; e.g. 10_000
}

// Service is what the HTTP layer calls.
type Service struct {
	cfg   Config
	dice  Dice
	clock Clock
	ids   IDs
	// TODO(chris): your state goes here. What does a session need to remember, and what
	// happens when two requests touch it at once?
}

// NewService builds a Service. Keep the signature: tests and main.go use it.
func NewService(cfg Config, dice Dice, clock Clock, ids IDs) *Service {
	// TODO(chris): initialise your state.
	return &Service{cfg: cfg, dice: dice, clock: clock, ids: ids}
}

// NewSession creates an empty sandbox for one visitor and returns its ID.
// The ID comes from IDs, never from crypto/rand directly. Respect MaxSessions.
func (s *Service) NewSession(ctx context.Context) (string, error) {
	// TODO(chris)
	return "", errors.New("not implemented")
}

// Pay handles one attempt. What must be true, whatever order you do things in:
//
//   - bad input is ErrBadRequest; an unknown or expired session is ErrNoSession
//   - RequestLost leaves no charge behind and remembers no key
//   - ReplyLost means the work was done, even though the client never hears about it
//   - a key already used in this session never charges again, and returns the first ChargeID
//   - two attempts with the same key at the same moment still charge once
//   - every valid attempt counts towards Summary.Attempts, lost or not
//
// Working out the order that makes all of these hold is the lesson.
func (s *Service) Pay(ctx context.Context, req PayRequest) (PayResult, error) {
	// TODO(chris)
	return PayResult{}, errors.New("not implemented")
}

// Summary reports what really happened in a session.
func (s *Service) Summary(ctx context.Context, sessionID string) (Summary, error) {
	// TODO(chris)
	return Summary{}, errors.New("not implemented")
}

// Sweep deletes expired sessions. main.go calls it every minute.
// Hint: expiry is measured from when the session was last used, not when it was created.
func (s *Service) Sweep(ctx context.Context) (removed int) {
	// TODO(chris)
	return 0
}
