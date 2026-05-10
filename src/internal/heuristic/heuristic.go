// Package heuristic provides admissible-style estimates for informed search (GBFS, A*).
package heuristic

import (
	"tucil3/src/internal/board"
)

// Kind selects which heuristic function to use (H1-H5).
type Kind int

// Heuristic identifiers H1 through H5.
const (
	H1 Kind = iota
	H2
	H3
	H4
	H5
)

// chebyshev returns max(|r1-r2|, |c1-c2|), ignoring obstacles.
func chebyshev(r1, c1, r2, c2 int) int {
	dr := r1 - r2
	if dr < 0 {
		dr = -dr
	}
	dc := c1 - c2
	if dc < 0 {
		dc = -dc
	}
	if dr > dc {
		return dr
	}
	return dc
}

// manhattan computes |r1-r2|+|c1-c2| ignoring obstacles.
func manhattan(r1, c1, r2, c2 int) int {
	dr := r1 - r2
	if dr < 0 {
		dr = -dr
	}
	dc := c1 - c2
	if dc < 0 {
		dc = -dc
	}
	return dr + dc
}

// H dispatches to h1 through h5 depending on the user's heuristic choice.
func H(kind Kind, b *board.Board, r, c, phase int) int {
	switch kind {
	case H1:
		return h1(b, r, c, phase)
	case H2:
		return h2(b, r, c, phase)
	case H3:
		return h3(b, r, c, phase)
	case H4:
		return h4(b, r, c, phase)
	case H5:
		return h5(b, r, c, phase)
	default:
		return h1(b, r, c, phase)
	}
}

// h1 estimates remaining effort as Manhattan distance to the next digit cell,
// or straight to O once phase has reached NumPhases (should not be queried in that case).
func h1(b *board.Board, r, c, phase int) int {
	if phase >= b.NumPhases {
		return 0
	}
	if phase < 10 && b.DigitPresent[phase] {
		return manhattan(r, c, b.DigitR[phase], b.DigitC[phase])
	}
	return manhattan(r, c, b.GoalR, b.GoalC)
}

// h2 chains Manhattan distances from the actor through each remaining digit in order and finally to O.
func h2(b *board.Board, r, c, phase int) int {
	sum := 0
	cr, cc := r, c
	for d := phase; d < b.NumPhases; d++ {
		if d < 10 && b.DigitPresent[d] {
			tr, tc := b.DigitR[d], b.DigitC[d]
			sum += manhattan(cr, cc, tr, tc)
			cr, cc = tr, tc
		}
	}
	sum += manhattan(cr, cc, b.GoalR, b.GoalC)
	return sum
}

// h3 multiplies the h2 chain sum by MinPositiveCost from the board to approximate per-tile spending.
func h3(b *board.Board, r, c, phase int) int {
	base := h2(b, r, c, phase)
	return base * b.MinPositiveCost
}

// h4 uses Chebyshev distance to the next checkpoint digit or to O when checkpoints are complete.
func h4(b *board.Board, r, c, phase int) int {
	if phase >= b.NumPhases {
		return 0
	}
	if phase < 10 && b.DigitPresent[phase] {
		return chebyshev(r, c, b.DigitR[phase], b.DigitC[phase])
	}
	return chebyshev(r, c, b.GoalR, b.GoalC)
}

// h5 scales the count of remaining digit checkpoints by MinPositiveCost.
func h5(b *board.Board, r, c, phase int) int {
	rem := b.NumPhases - phase
	if rem < 0 {
		rem = 0
	}
	return rem * b.MinPositiveCost
}
