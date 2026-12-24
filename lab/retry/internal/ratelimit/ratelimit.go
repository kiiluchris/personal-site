// Package ratelimit decides whether a client may make another request right now.
//
// YOUR CODE. The signatures are the contract main.go and the tests rely on; the
// algorithm and the state are yours. ratelimit_test.go is the spec.
package ratelimit

import "time"

// Limiter limits each client separately.
type Limiter struct {
	// TODO(chris): your state goes here. Think about:
	//   - the least you can store per client and still allow bursts
	//   - who calls Allow, and from how many goroutines
}

// New allows perMinute requests per client over time, with bursts of up to burst.
func New(perMinute, burst int) *Limiter {
	// TODO(chris)
	return &Limiter{}
}

// Allow reports whether the client identified by key may make a request at now.
// Until it's written it refuses everyone, so an unfinished limiter fails closed.
func (l *Limiter) Allow(key string, now time.Time) bool {
	// TODO(chris)
	return false
}

// Forget drops clients not seen since cutoff and reports how many. main.go calls it every
// five minutes with a cutoff ten minutes back.
// Question: when is forgetting a client safe, and when does it hand them a free burst?
func (l *Limiter) Forget(cutoff time.Time) (removed int) {
	// TODO(chris)
	return 0
}
