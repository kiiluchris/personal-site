package main

import "testing"

func TestRealIDsAreLongAndDistinct(t *testing.T) {
	seen := map[string]bool{}
	for range 1000 {
		id := realIDs{}.NewID()
		if len(id) < 16 {
			t.Fatalf("id %q is short enough to guess", id)
		}
		if seen[id] {
			t.Fatalf("id %q came up twice", id)
		}
		seen[id] = true
	}
}
