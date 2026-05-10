package input_test

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"tucil3/src/internal/heuristic"
	"tucil3/src/internal/input"
	"tucil3/src/internal/search"
)

func testDataDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	// package is src/internal/input -> ../../../test
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "test")
}

func TestPuzzleFixturesLoadAndUCS(t *testing.T) {
	dir := testDataDir(t)
	matches, err := filepath.Glob(filepath.Join(dir, "*.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) == 0 {
		t.Fatal("no test/*.txt fixtures")
	}
	for _, path := range matches {
		base := filepath.Base(path)
		t.Run(base, func(t *testing.T) {
			b, err := input.LoadFile(path)
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			res := search.Run(b, search.UCS, heuristic.H1)
			if strings.Contains(base, "unsolvable") {
				if res.Solvable {
					t.Fatal("expected no solution")
				}
				return
			}
			if !res.Solvable {
				t.Fatal("expected a solution under UCS")
			}
		})
	}
}
