package ratelimit

import "testing"

// The smaller of the two simulations, so a good first one. One seed decides which client calls,
// when, and when idle clients are forgotten.
//
// Questions to answer before writing it:
//   - What must be true for any client, over any stretch of time?
//   - Can refusing everyone pass your check? What second check rules that out?
//   - Can Forget change any answer Allow gives later?
//   - What should happen if two calls arrive with their times out of order?
//   - Which bug would you plant in the limiter to check that the simulation notices?
func TestSimulation(t *testing.T) {
	t.Skip("TODO(chris): simulate many clients from many seeds, checking after every request.")
}
