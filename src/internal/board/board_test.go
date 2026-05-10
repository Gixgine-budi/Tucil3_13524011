// Package board_test holds integration-style tests for parsing, sliding physics, and UCS cost checks.
package board_test

import (
	"strings"
	"testing"

	"tucil3/src/internal/board"
	"tucil3/src/internal/heuristic"
	"tucil3/src/internal/input"
	"tucil3/src/internal/search"
)

// TestSpecExampleLoad verifies the reference puzzle parses and UCS reaches the known optimal cost.
func TestSpecExampleLoad(t *testing.T) {
	raw := `7 7
XXXXXXX
X0****X
X**X**X
X****OX
X1***LX
XZ**X*X
XXXXXXX
999 999 999 999 999 999 999
999 3   5   2   8   1   999
999 7   4   999 6   9   999
999 2   8   3   5   4   999
999 6   1   7   2   999 999
999 9   3   4   999 8   999
999 999 999 999 999 999 999
`
	b, err := input.ParseLines(strings.Split(raw, "\n"))
	if err != nil {
		t.Fatal(err)
	}
	if b.NumPhases != 2 {
		t.Fatalf("NumPhases %d, want 2", b.NumPhases)
	}
	res := search.Run(b, search.UCS, 0)
	if !res.Solvable {
		t.Fatal("expected solvable")
	}
	if res.TotalCost != 87 {
		t.Fatalf("cost %d, want 87", res.TotalCost)
	}
}

// TestIDAStarSpecExampleCost checks IDA* reaches the same optimal cost as UCS on the reference puzzle.
func TestIDAStarSpecExampleCost(t *testing.T) {
	raw := `7 7
XXXXXXX
X0****X
X**X**X
X****OX
X1***LX
XZ**X*X
XXXXXXX
999 999 999 999 999 999 999
999 3   5   2   8   1   999
999 7   4   999 6   9   999
999 2   8   3   5   4   999
999 6   1   7   2   999 999
999 9   3   4   999 8   999
999 999 999 999 999 999 999
`
	b, err := input.ParseLines(strings.Split(raw, "\n"))
	if err != nil {
		t.Fatal(err)
	}
	res := search.RunIDAStar(b, heuristic.H2)
	if !res.Solvable {
		t.Fatal("IDA* expected solvable")
	}
	if res.TotalCost != 87 {
		t.Fatalf("IDA* cost %d, want 87", res.TotalCost)
	}
}

// TestFallOffInvalid ensures sliding through an open edge without an opposing wall kills the move.
func TestFallOffInvalid(t *testing.T) {
	raw := `3 5
XXXXX
XO*LZ
XXXXX
1 1 1 1 1
1 1 1 1 1
1 1 1 1 1
`
	b, err := input.ParseLines(strings.Split(strings.TrimSpace(raw), "\n"))
	if err != nil {
		t.Fatal(err)
	}
	r := b.Slide(b.StartR, b.StartC, 0, board.Right)
	if r.Ok {
		t.Fatal("expected fall-off invalid")
	}
}

// TestLavaInvalid rejects traversing lava cells during a slide.
func TestLavaInvalid(t *testing.T) {
	raw := `3 5
XXXXX
XZLOX
XXXXX
1 1 1 1 1
1 1 1 1 1
1 1 1 1 1
`
	b, err := input.ParseLines(strings.Split(strings.TrimSpace(raw), "\n"))
	if err != nil {
		t.Fatal(err)
	}
	r := b.Slide(b.StartR, b.StartC, 0, board.Right)
	if r.Ok {
		t.Fatal("expected lava invalid")
	}
}
