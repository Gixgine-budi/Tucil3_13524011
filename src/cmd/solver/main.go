// Command solver is the CLI entry for the ice sliding puzzle pathfinding tool.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/term"

	"tucil3/src/internal/board"
	"tucil3/src/internal/heuristic"
	"tucil3/src/internal/input"
	"tucil3/src/internal/search"
)

// main runs prompts, loads the puzzle, executes search, prints results, optional save, and playback.
func main() {
	in := bufio.NewReader(os.Stdin)

	path := promptLine(in, ">> Input puzzle file path: ")
	b, err := input.LoadFile(strings.TrimSpace(path))
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load puzzle: %v\n", err)
		os.Exit(1)
	}

	algoStr := strings.ToUpper(strings.TrimSpace(promptLine(in, ">> Choose algorithm (UCS/GBFS/A*/IDA*): ")))
	var algo search.Algo
	switch algoStr {
	case "UCS":
		algo = search.UCS
	case "GBFS":
		algo = search.GBFS
	case "A*":
		algo = search.Astar
	case "IDA*", "IDASTAR":
		algo = search.IDAstar
	default:
		fmt.Fprintf(os.Stderr, "unknown algorithm: %s\n", algoStr)
		os.Exit(1)
	}

	var hk heuristic.Kind
	if algo != search.UCS {
		hStr := strings.ToUpper(strings.TrimSpace(promptLine(in, ">> Choose heuristic (H1/H2/H3/H4/H5): ")))
		switch hStr {
		case "H1":
			hk = heuristic.H1
		case "H2":
			hk = heuristic.H2
		case "H3":
			hk = heuristic.H3
		case "H4":
			hk = heuristic.H4
		case "H5":
			hk = heuristic.H5
		default:
			fmt.Fprintf(os.Stderr, "unknown heuristic: %s\n", hStr)
			os.Exit(1)
		}
	}

	t0 := time.Now()
	var res search.Result
	if algo == search.IDAstar {
		res = search.RunIDAStar(b, hk)
	} else {
		res = search.Run(b, algo, hk)
	}
	elapsed := time.Since(t0)

	printSolutionReport(b, res, elapsed)

	pb := strings.ToLower(strings.TrimSpace(promptLine(in, ">> Run solution playback? (yes/no): ")))
	if isYes(pb) {
		stepStr := strings.TrimSpace(promptLine(in, ">> Start playback at step number: "))
		startStep, err := strconv.Atoi(stepStr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid step number\n")
			os.Exit(1)
		}
		runPlayback(in, b, res.Moves, startStep)
	}

	saveAns := strings.ToLower(strings.TrimSpace(promptLine(in, ">> Save solution to a file? (yes/no): ")))
	if isYes(saveAns) {
		outPath := strings.TrimSpace(promptLine(in, ">> Output file path: "))
		if err := saveSolution(outPath, res); err != nil {
			fmt.Fprintf(os.Stderr, "failed to save: %v\n", err)
		} else {
			fmt.Println("Saved successfully.")
		}
	}
}

// isYes returns true for common affirmative answers (y, yes).
func isYes(s string) bool {
	switch s {
	case "y", "yes":
		return true
	default:
		return false
	}
}

// promptLine reads one line of input after displaying a prompt label.
func promptLine(in *bufio.Reader, label string) string {
	fmt.Print(label)
	line, err := in.ReadString('\n')
	if err != nil {
		return ""
	}
	return strings.TrimRight(line, "\r\n")
}

// printSolutionReport prints moves, cost, grids, timing, and iteration count.
func printSolutionReport(b *board.Board, res search.Result, elapsed time.Duration) {
	if !res.Solvable {
		fmt.Println("No solution found.")
		fmt.Printf(">> Execution time: %s\n", formatDuration(elapsed))
		fmt.Printf(">> Nodes explored (iterations): %d\n", res.Iterations)
		return
	}

	fmt.Printf("Solution moves: %s\n", string(res.Moves))
	fmt.Printf("Total cost: %d\n", res.TotalCost)

	fmt.Println("Initial")
	lines := b.Render(b.StartR, b.StartC)
	for _, ln := range lines {
		fmt.Println(ln)
	}

	r, c, ph := b.StartR, b.StartC, 0
	for i, mv := range res.Moves {
		fmt.Printf("\nStep %d : %c\n", i+1, mv)
		resSlide := slideFromChar(b, r, c, ph, mv)
		if !resSlide.Ok {
			break
		}
		r, c, ph = resSlide.StopR, resSlide.StopC, resSlide.NewPhase
		for _, ln := range b.Render(r, c) {
			fmt.Println(ln)
		}
	}

	fmt.Printf("\n>> Execution time: %s\n", formatDuration(elapsed))
	fmt.Printf(">> Nodes explored (iterations): %d\n", res.Iterations)
}

// formatDuration prints milliseconds or microseconds for very short runs.
func formatDuration(d time.Duration) string {
	if d < time.Millisecond {
		return fmt.Sprintf("%d us", d.Microseconds())
	}
	return fmt.Sprintf("%d ms", d.Milliseconds())
}

// slideFromChar maps a rune to a board direction and performs one slide.
func slideFromChar(b *board.Board, r, c, ph int, mv byte) board.SlideResult {
	return b.SlideFromLetter(r, c, ph, mv)
}

// actorState captures row, column, and checkpoint phase while replaying a saved solution.
type actorState struct {
	r, c, ph int
}

// applyMovesUpTo simulates the first k moves from the puzzle start and returns the resulting state.
func applyMovesUpTo(b *board.Board, moves []byte, k int) actorState {
	r, c, ph := b.StartR, b.StartC, 0
	for i := 0; i < k && i < len(moves); i++ {
		res := slideFromChar(b, r, c, ph, moves[i])
		if !res.Ok {
			return actorState{r, c, ph}
		}
		r, c, ph = res.StopR, res.StopC, res.NewPhase
	}
	return actorState{r, c, ph}
}

// saveSolution writes the move sequence and metadata to a text file.
func saveSolution(path string, res search.Result) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if res.Solvable {
		fmt.Fprintf(f, "%s\n", string(res.Moves))
		fmt.Fprintf(f, "cost %d\n", res.TotalCost)
		fmt.Fprintf(f, "iterations %d\n", res.Iterations)
	} else {
		fmt.Fprintf(f, "NO_SOLUTION\n")
	}
	return nil
}

// runPlayback clears the screen between frames (ANSI), reads arrow keys or ESC+jump, and falls back if raw mode fails.
func runPlayback(in *bufio.Reader, b *board.Board, moves []byte, startStep int) {
	maxStep := len(moves)
	if startStep < 0 {
		startStep = 0
	}
	if startStep > maxStep {
		startStep = maxStep
	}
	step := startStep

	fd := int(os.Stdin.Fd())
	old, err := term.MakeRaw(fd)
	if err != nil {
		fmt.Println("Raw terminal mode unavailable; use commands: p=previous, n=next, j <step>=jump.")
		fallbackPlayback(in, b, moves, step)
		return
	}
	defer func() { _ = term.Restore(fd, old) }()

	fmt.Println("\nPlayback: Left/Right arrows to step; ESC then enter step number to jump; q to quit. Fallback: p/n/j.")

	for {
		st := applyMovesUpTo(b, moves, step)
		fmt.Print("\033[H\033[2J")
		fmt.Printf("Playback step %d / %d\n", step, maxStep)
		for _, ln := range b.Render(st.r, st.c) {
			fmt.Println(ln)
		}

		buf := make([]byte, 8)
		n, err := os.Stdin.Read(buf)
		if err != nil || n == 0 {
			break
		}
		switch buf[0] {
		case 3, 'q':
			return
		case 27:
			if n >= 3 && buf[1] == '[' {
				switch buf[2] {
				case 'D':
					if step > 0 {
						step--
					}
				case 'C':
					if step < maxStep {
						step++
					}
				}
			} else {
				_ = term.Restore(fd, old)
				jump := strings.TrimSpace(promptLine(in, "\n>> Jump to step: "))
				if _, err := term.MakeRaw(fd); err != nil {
					return
				}
				if j, err := strconv.Atoi(jump); err == nil {
					if j < 0 {
						step = 0
					} else if j > maxStep {
						step = maxStep
					} else {
						step = j
					}
				}
			}
		}
	}
}

// fallbackPlayback offers text commands (n/p/j/q) when term.MakeRaw is unavailable (e.g. some IDE shells).
func fallbackPlayback(in *bufio.Reader, b *board.Board, moves []byte, step int) {
	maxStep := len(moves)
	for {
		st := applyMovesUpTo(b, moves, step)
		fmt.Printf("\nPlayback step %d / %d\n", step, maxStep)
		for _, ln := range b.Render(st.r, st.c) {
			fmt.Println(ln)
		}
		cmd := strings.ToLower(strings.TrimSpace(promptLine(in, ">> Command (n/p/j <step>/q): ")))
		if cmd == "q" || cmd == "" {
			return
		}
		switch {
		case strings.HasPrefix(cmd, "j"):
			fields := strings.Fields(cmd)
			if len(fields) >= 2 {
				if j, err := strconv.Atoi(fields[1]); err == nil {
					if j < 0 {
						step = 0
					} else if j > maxStep {
						step = maxStep
					} else {
						step = j
					}
				}
			}
		case cmd == "n":
			if step < maxStep {
				step++
			}
		case cmd == "p":
			if step > 0 {
				step--
			}
		}
	}
}
