package heuristic_test

import (
	"strings"
	"testing"

	"tucil3/src/internal/heuristic"
	"tucil3/src/internal/input"
)

// TestH5RemainingCheckpoints verifies h5 equals (NumPhases-phase)*MinPositiveCost on a tiny map.
func TestH5RemainingCheckpoints(t *testing.T) {
	raw := `3 7
XXXXXXX
X0Z**OX
XXXXXXX
1 1 1 1 1 1 1
1 1 1 1 1 1 1
1 1 1 1 1 1 1
`
	b, err := input.ParseLines(strings.Split(strings.TrimSpace(raw), "\n"))
	if err != nil {
		t.Fatal(err)
	}
	// One digit 0 -> NumPhases 1; from phase 0, remaining = 1; MinPositiveCost = 1 -> H5 = 1.
	v := heuristic.H(heuristic.H5, b, b.StartR, b.StartC, 0)
	if v != 1 {
		t.Fatalf("H5 start got %d want 1", v)
	}
}

// TestH4Chebyshev checks Chebyshev distance to next checkpoint vs Manhattan-style expectation on axis-aligned maps.
func TestH4Chebyshev(t *testing.T) {
	raw := `3 7
XXXXXXX
X0Z**OX
XXXXXXX
1 1 1 1 1 1 1
1 1 1 1 1 1 1
1 1 1 1 1 1 1
`
	b, err := input.ParseLines(strings.Split(strings.TrimSpace(raw), "\n"))
	if err != nil {
		t.Fatal(err)
	}
	v := heuristic.H(heuristic.H4, b, b.StartR, b.StartC, 0)
	// Z must reach digit 0 before O; Chebyshev from Z to 0 should match coordinate math (same row: |dc|).
	if v != 1 {
		t.Fatalf("H4 start got %d want 1", v)
	}
}
