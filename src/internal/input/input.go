// Package input reads puzzle files and constructs a validated board model.
package input

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"tucil3/src/internal/board"
)

// LoadFile reads an entire puzzle text file from disk and delegates to ParseLines.
func LoadFile(path string) (*board.Board, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	var lines []string
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	return ParseLines(lines)
}

// ParseLines trims blank lines, splits header N M, then parses grid and cost sections via board.Parse.
func ParseLines(lines []string) (*board.Board, error) {
	var nonempty []string
	for _, ln := range lines {
		if strings.TrimSpace(ln) != "" {
			nonempty = append(nonempty, strings.TrimRight(ln, "\r"))
		}
	}
	if len(nonempty) < 1 {
		return nil, fmt.Errorf("empty file")
	}

	parts := strings.Fields(nonempty[0])
	if len(parts) != 2 {
		return nil, fmt.Errorf("first line must contain N and M")
	}
	var n, m int
	if _, err := fmt.Sscanf(nonempty[0], "%d %d", &n, &m); err != nil {
		return nil, fmt.Errorf("parse N M: %w", err)
	}
	need := 1 + 2*n
	if len(nonempty) < need {
		return nil, fmt.Errorf("expected %d lines (1 header + %d grid + %d cost rows), got %d", need, n, n, len(nonempty))
	}

	gridLines := nonempty[1 : 1+n]
	costLines := nonempty[1+n : 1+2*n]

	return board.Parse(n, m, gridLines, costLines)
}
