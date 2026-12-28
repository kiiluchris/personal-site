package core

import "testing"

// One seed decides everything here: the chaos, the clock, the IDs and the order of events.
//
// Questions to answer before writing it:
//   - What can happen in this lab, and how does the seed choose what happens next?
//   - What must be true of charges, attempts and keys after every step, whatever came before?
//   - How will the simulation know the right answer without copying core's own logic?
//   - What do you need to see to replay a failure?
//   - How would you prove that the same seed gives the same trace twice?
//   - Which bug would you plant in core to check that the simulation notices?
//
// It runs one call at a time, so it can't find overlapping calls. That's the job of
// TestConcurrentSameKeyChargesOnce.
func TestSimulation(t *testing.T) {
	t.Skip("TODO(chris): simulate many seeds, checking what must be true after every step.")
}
