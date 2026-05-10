// Package board models the ice sliding puzzle grid, tile costs, checkpoint phases,
// and simulates one directional slide until the actor stops before a wall or falls off the edge.
package board

import (
	"fmt"
)

// Dir represents a cardinal sliding direction as a byte used in solution strings.
type Dir byte

// Cardinal directions for sliding moves.
const (
	Up    Dir = 'U'
	Down  Dir = 'D'
	Left  Dir = 'L'
	Right Dir = 'R'
)

// Board holds the puzzle grid, per-tile traversal costs, start and goal coordinates,
// checkpoint digit positions, and the number of phases until all digits are collected.
type Board struct {
	N, M             int
	Grid             [][]byte
	Cost             [][]int
	StartR, StartC   int
	GoalR, GoalC     int
	NumPhases        int // target phase after collecting every digit (equals maxDigit+1)
	DigitPresent     [10]bool
	DigitR, DigitC   [10]int // valid when DigitPresent[d] is true
	MinPositiveCost  int      // minimum strictly positive tile cost among walkable tiles (for heuristics)
}

// AllDirections returns the four cardinal directions in fixed order U,R,D,L for stable expansion.
func AllDirections() [4]Dir {
	return [4]Dir{Up, Right, Down, Left}
}

// Delta returns the row and column delta for one step in direction d.
func Delta(d Dir) (dr, dc int) {
	switch d {
	case Up:
		return -1, 0
	case Down:
		return 1, 0
	case Left:
		return 0, -1
	case Right:
		return 0, 1
	default:
		return 0, 0
	}
}

// SlideResult describes the outcome of sliding from a state in one direction.
type SlideResult struct {
	StopR, StopC int
	NewPhase     int
	MoveCost     int
	Ok           bool
}

// Slide simulates one directional slide from (r,c) with checkpoint phase.
// The actor moves through *, Z, O, and digit tiles without stopping at O; stopping occurs only
// when the next cell would be X (actor rests on the last entered tile). Leaving the board is invalid.
// Traversing lava (L), violating digit order, or making a zero-length slide returns Ok=false.
// phase is the next digit still required; when it equals NumPhases, all checkpoints are collected.
// Movement cost is the sum of tile costs for entered cells (excluding the slide's starting cell).
func (b *Board) Slide(r, c, phase int, d Dir) SlideResult {
	dr, dc := Delta(d)
	curR, curC := r, c
	p := phase
	sum := 0

	for {
		nr, nc := curR+dr, curC+dc
		if nr < 0 || nr >= b.N || nc < 0 || nc >= b.M {
			return SlideResult{Ok: false}
		}
		if b.Grid[nr][nc] == 'X' {
			break
		}
		tileCost := b.Cost[nr][nc]
		sum += tileCost
		ch := b.Grid[nr][nc]
		switch {
		case ch == 'L':
			return SlideResult{Ok: false}
		case ch >= '0' && ch <= '9':
			dig := int(ch - '0')
			switch {
			case dig < p:
				// Already satisfied checkpoint; tile behaves as open ground.
			case dig == p:
				p++
			default:
				return SlideResult{Ok: false}
			}
		case ch == 'O' || ch == '*' || ch == 'Z':
			// Goal does not stop movement; Z and * are traversable.
		default:
			return SlideResult{Ok: false}
		}
		curR, curC = nr, nc
	}

	if curR == r && curC == c {
		return SlideResult{Ok: false}
	}
	return SlideResult{
		StopR:    curR,
		StopC:    curC,
		NewPhase: p,
		MoveCost: sum,
		Ok:       true,
	}
}

// SlideFromLetter applies Slide when mv is U, D, L, or R; otherwise Ok is false.
func (b *Board) SlideFromLetter(r, c, phase int, mv byte) SlideResult {
	var d Dir
	switch mv {
	case 'U':
		d = Up
	case 'D':
		d = Down
	case 'L':
		d = Left
	case 'R':
		d = Right
	default:
		return SlideResult{Ok: false}
	}
	return b.Slide(r, c, phase, d)
}

// IsGoal reports whether the actor has collected all digits and stopped on the goal tile O.
func (b *Board) IsGoal(r, c, phase int) bool {
	if phase != b.NumPhases {
		return false
	}
	return r == b.GoalR && c == b.GoalC && b.Grid[r][c] == 'O'
}

// CellKind returns the logical kind at (r,c) for display and checks, mapping Z to open ground.
func (b *Board) CellKind(r, c int) byte {
	ch := b.Grid[r][c]
	if ch == 'Z' {
		return '*'
	}
	return ch
}

// RenderLine returns one row string for output/playback with the actor drawn as Z at (ar,ac).
func (b *Board) RenderLine(row, ar, ac int) string {
	if row < 0 || row >= b.N {
		return ""
	}
	buf := make([]byte, b.M)
	for c := 0; c < b.M; c++ {
		if row == ar && c == ac {
			buf[c] = 'Z'
			continue
		}
		ch := b.Grid[row][c]
		if ch == 'Z' {
			buf[c] = '*'
			continue
		}
		buf[c] = ch
	}
	return string(buf)
}

// Render returns the full grid as lines with the actor at (ar,ac).
func (b *Board) Render(ar, ac int) []string {
	out := make([]string, b.N)
	for r := 0; r < b.N; r++ {
		out[r] = b.RenderLine(r, ar, ac)
	}
	return out
}

// Parse builds a Board from validated dimensions, grid text lines, and cost rows.
// digits must be contiguous 0..max; NumPhases is max+1.
func Parse(n, m int, gridLines, costLines []string) (*Board, error) {
	if n <= 0 || m <= 0 {
		return nil, fmt.Errorf("invalid dimensions: %d x %d", n, m)
	}
	if len(gridLines) != n || len(costLines) != n {
		return nil, fmt.Errorf("grid/cost row count must equal N=%d", n)
	}

	b := &Board{
		N: n,
		M: m,
		Grid: make([][]byte, n),
		Cost: make([][]int, n),
	}
	zCount, oCount := 0, 0

	for i := 0; i < n; i++ {
		line := gridLines[i]
		if len(line) != m {
			return nil, fmt.Errorf("grid row %d length %d, expected M=%d", i+1, len(line), m)
		}
		b.Grid[i] = []byte(line)
		for j, ch := range line {
			switch {
			case ch == 'X' || ch == '*' || ch == 'L':
			case ch == 'Z':
				zCount++
				b.StartR, b.StartC = i, j
			case ch == 'O':
				oCount++
				b.GoalR, b.GoalC = i, j
			case ch >= '0' && ch <= '9':
				d := int(ch - '0')
				if b.DigitPresent[d] {
					return nil, fmt.Errorf("digit %d appears more than once", d)
				}
				b.DigitPresent[d] = true
				b.DigitR[d], b.DigitC[d] = i, j
			default:
				return nil, fmt.Errorf("invalid character '%c' at grid row %d column %d", ch, i+1, j+1)
			}
		}
	}
	if zCount != 1 {
		return nil, fmt.Errorf("exactly one Z required, found %d", zCount)
	}
	if oCount != 1 {
		return nil, fmt.Errorf("exactly one O required, found %d", oCount)
	}

	maxD := -1
	for d := 0; d <= 9; d++ {
		if b.DigitPresent[d] {
			if d > maxD {
				maxD = d
			}
		}
	}
	if maxD >= 0 {
		for d := 0; d <= maxD; d++ {
			if !b.DigitPresent[d] {
				return nil, fmt.Errorf("digits must be contiguous 0..%d; missing digit %d", maxD, d)
			}
		}
		b.NumPhases = maxD + 1
	} else {
		b.NumPhases = 0
	}

	for i := 0; i < n; i++ {
		fields := splitFields(costLines[i])
		if len(fields) != m {
			return nil, fmt.Errorf("cost row %d has %d values, expected M=%d", i+1, len(fields), m)
		}
		b.Cost[i] = make([]int, m)
		for j := 0; j < m; j++ {
			v := fields[j]
			if v < 0 {
				return nil, fmt.Errorf("negative cost at (%d,%d)", i+1, j+1)
			}
			b.Cost[i][j] = v
		}
	}

	b.MinPositiveCost = 0
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			ch := b.Grid[i][j]
			if ch == 'X' || ch == 'L' {
				continue
			}
			cost := b.Cost[i][j]
			if cost > 0 && (b.MinPositiveCost == 0 || cost < b.MinPositiveCost) {
				b.MinPositiveCost = cost
			}
		}
	}
	if b.MinPositiveCost == 0 {
		b.MinPositiveCost = 1
	}

	return b, nil
}

// splitFields parses non-negative (or signed) integers separated by spaces/tabs from one input line.
func splitFields(line string) []int {
	var fields []int
	i := 0
	for i < len(line) {
		for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
			i++
		}
		if i >= len(line) {
			break
		}
		sign := 1
		if line[i] == '-' {
			sign = -1
			i++
		}
		start := i
		for i < len(line) && line[i] >= '0' && line[i] <= '9' {
			i++
		}
		if start == i {
			break
		}
		val := 0
		for k := start; k < i; k++ {
			val = val*10 + int(line[k]-'0')
		}
		fields = append(fields, val*sign)
	}
	return fields
}
