// Package search runs UCS, GBFS, A*, and IDA* on the implicit sliding graph.
package search

import (
	"container/heap"
	"math"

	"tucil3/src/internal/board"
	"tucil3/src/internal/heuristic"
)

// Algo selects the pathfinding strategy.
type Algo int

// Supported algorithms: UCS, GBFS, A*, and IDA*.
const (
	UCS Algo = iota
	GBFS
	Astar
	IDAstar
)

// slideNeighbor is one legal slide transition from a state.
type slideNeighbor struct {
	R, C, Phase int
	MoveCost    int
	Dir         board.Dir
}

// expandSlides lists up to four neighbors reachable by one slide from (r,c,phase).
func expandSlides(b *board.Board, r, c, phase int) []slideNeighbor {
	var out []slideNeighbor
	for _, d := range board.AllDirections() {
		res := b.Slide(r, c, phase, d)
		if !res.Ok {
			continue
		}
		out = append(out, slideNeighbor{
			R: res.StopR, C: res.StopC, Phase: res.NewPhase,
			MoveCost: res.MoveCost,
			Dir:      d,
		})
	}
	return out
}

// Result holds the solution path, total cost, and explored-node count.
type Result struct {
	Moves      []byte
	TotalCost  int
	Iterations int
	Solvable   bool
}

// pqItem is one frontier entry with accumulated cost g, ordering key Priority,
// and Tie used only for deterministic ordering when Priority ties.
type pqItem struct {
	R, C, Phase int
	G           int
	Priority    int
	Tie         uint64
	index       int
}

// priorityQueue implements container/heap.Interface for UCS/GBFS/A* ordering.
type priorityQueue []*pqItem

// Len returns the current frontier size (implements heap.Interface).
func (p priorityQueue) Len() int { return len(p) }

// Less compares two heap entries by Priority, then by Tie (implements heap.Interface).
func (p priorityQueue) Less(i, j int) bool {
	if p[i].Priority != p[j].Priority {
		return p[i].Priority < p[j].Priority
	}
	return p[i].Tie < p[j].Tie
}

// Swap exchanges two heap positions and fixes indices (implements heap.Interface).
func (p priorityQueue) Swap(i, j int) {
	p[i], p[j] = p[j], p[i]
	p[i].index, p[j].index = i, j
}

// Push appends an item to the frontier heap (implements heap.Interface).
func (p *priorityQueue) Push(x any) {
	n := len(*p)
	item := x.(*pqItem)
	item.index = n
	*p = append(*p, item)
}

// Pop removes and returns the lowest-priority item (implements heap.Interface).
func (p *priorityQueue) Pop() any {
	old := *p
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*p = old[0 : n-1]
	return item
}

// stateKey encodes (r,c,phase) into a 64-bit key for maps; dimensions must fit the packed layout.
func stateKey(r, c, phase int) uint64 {
	return uint64(r)<<42 | uint64(c)<<21 | uint64(phase)
}

// tieBreaker builds a stable secondary key so heap ordering is deterministic when Priority matches.
func tieBreaker(r, c, phase int) uint64 {
	return uint64(r)<<40 | uint64(c)<<20 | uint64(phase)
}

// edge stores the predecessor packed state key and the move letter from parent to child.
type edge struct {
	parent uint64
	move   byte
}

// Run explores the implicit sliding graph until a goal state is popped or the frontier empties.
// Each popped frontier node counts as one iteration.
// UCS orders by g only; GBFS by h only; A* by g+h. hk is ignored when algo is UCS.
func Run(b *board.Board, algo Algo, hk heuristic.Kind) Result {
	startR, startC := b.StartR, b.StartC
	startPhase := 0

	startKey := stateKey(startR, startC, startPhase)
	bestG := map[uint64]int{startKey: 0}
	parent := map[uint64]edge{}

	pq := make(priorityQueue, 0)
	heap.Init(&pq)

	pr := initialPriority(b, algo, hk, startR, startC, startPhase, 0)
	heap.Push(&pq, &pqItem{
		R: startR, C: startC, Phase: startPhase, G: 0,
		Priority: pr,
		Tie:      tieBreaker(startR, startC, startPhase),
	})

	iter := 0

	for pq.Len() > 0 {
		cur := heap.Pop(&pq).(*pqItem)
		iter++

		ck := stateKey(cur.R, cur.C, cur.Phase)
		if gBest, ok := bestG[ck]; ok && cur.G > gBest {
			continue
		}

		if b.IsGoal(cur.R, cur.C, cur.Phase) {
			return Result{
				Moves:      reconstruct(parent, ck, startKey),
				TotalCost:  cur.G,
				Iterations: iter,
				Solvable:   true,
			}
		}

		for _, nb := range expandSlides(b, cur.R, cur.C, cur.Phase) {
			nr, nc, nphase := nb.R, nb.C, nb.Phase
			ng := cur.G + nb.MoveCost
			nk := stateKey(nr, nc, nphase)
			if old, ok := bestG[nk]; ok && old <= ng {
				continue
			}
			bestG[nk] = ng
			parent[nk] = edge{parent: ck, move: byte(nb.Dir)}

			pri := initialPriority(b, algo, hk, nr, nc, nphase, ng)
			heap.Push(&pq, &pqItem{
				R: nr, C: nc, Phase: nphase, G: ng,
				Priority: pri,
				Tie:      tieBreaker(nr, nc, nphase),
			})
		}
	}

	return Result{Iterations: iter, Solvable: false}
}

// initialPriority returns the scalar used to order a frontier node for the active algorithm.
func initialPriority(b *board.Board, algo Algo, hk heuristic.Kind, r, c, phase, g int) int {
	switch algo {
	case UCS:
		return g
	case GBFS:
		return heuristic.H(hk, b, r, c, phase)
	case Astar:
		return g + heuristic.H(hk, b, r, c, phase)
	default:
		return g
	}
}

// reconstruct walks parent edges from goalKey back to startKey and reverses collected moves.
func reconstruct(parent map[uint64]edge, goalKey, startKey uint64) []byte {
	var moves []byte
	for k := goalKey; k != startKey; {
		e, ok := parent[k]
		if !ok {
			break
		}
		moves = append(moves, e.move)
		k = e.parent
	}
	// reverse
	for i, j := 0, len(moves)-1; i < j; i, j = i+1, j-1 {
		moves[i], moves[j] = moves[j], moves[i]
	}
	return moves
}

// RunIDAStar performs iterative deepening A*: depth-first search with an f=g+h cutoff,
// raising the threshold each round to the smallest f that exceeded the previous bound.
// Each entry to the recursive search counts as one iteration (including the start call).
func RunIDAStar(b *board.Board, hk heuristic.Kind) Result {
	sr, sc, sp := b.StartR, b.StartC, 0
	if b.IsGoal(sr, sc, sp) {
		return Result{Solvable: true, TotalCost: 0, Iterations: 1}
	}

	threshold := heuristic.H(hk, b, sr, sc, sp)
	var (
		solution   []byte
		totalCost  int
		globalIter int
	)

	for {
		pathSet := make(map[uint64]bool)
		found, nextT := idaDFS(b, hk, sr, sc, sp, 0, threshold, nil, pathSet, &globalIter, &solution, &totalCost)
		if found {
			return Result{
				Moves:      solution,
				TotalCost:  totalCost,
				Iterations: globalIter,
				Solvable:   true,
			}
		}
		if nextT >= math.MaxInt64 {
			break
		}
		if nextT <= threshold {
			threshold++
		} else {
			threshold = nextT
		}
	}

	return Result{Iterations: globalIter, Solvable: false}
}

// idaDFS explores one IDA* round; returns (found, min f-value among pruned branches or infinity).
func idaDFS(b *board.Board, hk heuristic.Kind, r, c, phase, g, threshold int, path []byte, pathSet map[uint64]bool, globalIter *int, sol *[]byte, cost *int) (bool, int) {
	*globalIter++
	k := stateKey(r, c, phase)
	h := heuristic.H(hk, b, r, c, phase)
	if g+h > threshold {
		return false, g + h
	}
	if b.IsGoal(r, c, phase) {
		*sol = append([]byte(nil), path...)
		*cost = g
		return true, 0
	}
	if pathSet[k] {
		return false, math.MaxInt64
	}
	pathSet[k] = true
	defer delete(pathSet, k)

	minOver := math.MaxInt64
	for _, nb := range expandSlides(b, r, c, phase) {
		path = append(path, byte(nb.Dir))
		ok, cand := idaDFS(b, hk, nb.R, nb.C, nb.Phase, g+nb.MoveCost, threshold, path, pathSet, globalIter, sol, cost)
		path = path[:len(path)-1]
		if ok {
			return true, 0
		}
		if cand < minOver {
			minOver = cand
		}
	}
	return false, minOver
}
