// Package ratelimit decides whether a client may make another request right now.
//
// Each client is limited by GCRA: one stored time per client, and no background work.
package ratelimit

import (
	"errors"
	"sync"
	"time"
)

// Limiter limits each client separately.
//
// tats holds each client's theoretical arrival time: the moment it would be fully rested.
// A client with no entry and a client whose time has passed are treated the same.
// mu guards tats; interval and limit never change after New.
type Limiter struct {
	mu              sync.Mutex
	tats            map[string]time.Time
	interval, limit time.Duration
}

// New allows perMinute requests per client over time, with bursts of up to burst.
// It panics unless both are positive and perMinute is below 10,000.
func New(perMinute, burst int) *Limiter {
	if perMinute <= 0 || burst <= 0 {
		panic(errors.New("perMinute and burst must be positive"))
	}

	if perMinute >= 10_000 {
		panic(errors.New("perMinute must be less than 10,000"))
	}

	interval := time.Minute / time.Duration(perMinute)
	limit := time.Duration(burst) * interval

	return &Limiter{
		tats:     make(map[string]time.Time),
		interval: interval,
		limit:    limit,
	}
}

// Allow reports whether the client identified by key may make a request at now.
// A refusal changes nothing. A request whose time is earlier than one already seen
// can only be refused more readily, never let through more.
func (l *Limiter) Allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	base := l.tats[key]
	if now.After(base) {
		base = now
	}

	newTAT := base.Add(l.interval)
	if ahead := newTAT.Sub(now); ahead > l.limit {
		return false
	}

	l.tats[key] = newTAT

	return true
}

// Forget drops clients that are fully rested by cutoff and reports how many.
// Dropping them changes no later answer as long as cutoff is not after now.
// main.go calls it every five minutes with a cutoff ten minutes back.
func (l *Limiter) Forget(cutoff time.Time) (removed int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	var n int
	for key, tat := range l.tats {
		if !tat.After(cutoff) {
			delete(l.tats, key)
			n++
		}
	}

	return n
}
