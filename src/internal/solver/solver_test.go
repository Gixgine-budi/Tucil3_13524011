package solver_test

import (
	"strings"
	"testing"

	"tucil3/src/internal/input"
	"tucil3/src/internal/solver"
)

func TestBuildFramesInitialOnly(t *testing.T) {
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
	frames := solver.BuildFrames(b, nil)
	if len(frames) != 1 {
		t.Fatalf("got %d frames, want 1 for empty move list", len(frames))
	}
}
