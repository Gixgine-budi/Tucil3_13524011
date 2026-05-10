// Package solver builds solution previews and shares helpers for CLI and web front ends.
package solver

import (
	"tucil3/src/internal/board"
)

// BuildFrames returns ASCII grid lines for the initial state and after each move in moves.
// Each frame is produced with board.Render at the actor position after applying the prefix of moves.
func BuildFrames(b *board.Board, moves []byte) [][]string {
	r, c, ph := b.StartR, b.StartC, 0
	out := [][]string{b.Render(r, c)}
	for _, mv := range moves {
		res := b.SlideFromLetter(r, c, ph, mv)
		if !res.Ok {
			break
		}
		r, c, ph = res.StopR, res.StopC, res.NewPhase
		out = append(out, b.Render(r, c))
	}
	return out
}
