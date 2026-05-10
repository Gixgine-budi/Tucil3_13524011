// Command web serves a minimal browser UI and JSON API for the ice sliding solver.
package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"

	"tucil3/src/internal/heuristic"
	"tucil3/src/internal/input"
	"tucil3/src/internal/search"
	"tucil3/src/internal/solver"
)

//go:embed static
var staticRoot embed.FS

const maxBodyBytes = 512 * 1024

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	flag.Parse()

	sub, err := fs.Sub(staticRoot, "static")
	if err != nil {
		log.Fatal(err)
	}

	http.Handle("/api/solve", http.HandlerFunc(handleSolve))
	http.Handle("/", http.FileServer(http.FS(sub)))

	log.Printf("listening on http://localhost%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}

type solveRequest struct {
	PuzzleText string `json:"puzzleText"`
	Algorithm  string `json:"algorithm"`
	Heuristic  string `json:"heuristic"`
}

type frameDTO struct {
	Lines []string `json:"lines"`
}

type solveResponse struct {
	Solvable   bool       `json:"solvable"`
	Error      string     `json:"error,omitempty"`
	Moves      string     `json:"moves,omitempty"`
	TotalCost  int        `json:"totalCost,omitempty"`
	Iterations int        `json:"iterations,omitempty"`
	ElapsedMs  float64    `json:"elapsedMs,omitempty"`
	Frames     []frameDTO `json:"frames,omitempty"`
}

func handleSolve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(solveResponse{Solvable: false, Error: "method not allowed"})
		return
	}

	body := io.LimitReader(r.Body, maxBodyBytes+1)
	var req solveRequest
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		writeSolveError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	lines := strings.Split(req.PuzzleText, "\n")
	b, err := input.ParseLines(lines)
	if err != nil {
		writeSolveError(w, http.StatusBadRequest, err.Error())
		return
	}

	algo, err := parseAlgorithm(strings.TrimSpace(req.Algorithm))
	if err != nil {
		writeSolveError(w, http.StatusBadRequest, err.Error())
		return
	}

	hk, err := parseHeuristic(strings.TrimSpace(req.Heuristic), algo == search.UCS)
	if err != nil {
		writeSolveError(w, http.StatusBadRequest, err.Error())
		return
	}

	t0 := time.Now()
	var res search.Result
	if algo == search.IDAstar {
		res = search.RunIDAStar(b, hk)
	} else {
		res = search.Run(b, algo, hk)
	}
	elapsed := time.Since(t0)

	if !res.Solvable {
		writeSolveError(w, http.StatusBadRequest, "no solution")
		return
	}

	rawFrames := solver.BuildFrames(b, res.Moves)
	frames := make([]frameDTO, 0, len(rawFrames))
	for _, grid := range rawFrames {
		linesCopy := append([]string(nil), grid...)
		frames = append(frames, frameDTO{Lines: linesCopy})
	}

	resp := solveResponse{
		Solvable:   true,
		Moves:      string(res.Moves),
		TotalCost:  res.TotalCost,
		Iterations: res.Iterations,
		ElapsedMs:  float64(elapsed.Microseconds()) / 1000.0,
		Frames:     frames,
	}
	_ = json.NewEncoder(w).Encode(resp)
}

func writeSolveError(w http.ResponseWriter, status int, msg string) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(solveResponse{Solvable: false, Error: msg})
}

func parseAlgorithm(s string) (search.Algo, error) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "UCS":
		return search.UCS, nil
	case "GBFS":
		return search.GBFS, nil
	case "A*":
		return search.Astar, nil
	case "IDA*", "IDASTAR":
		return search.IDAstar, nil
	default:
		return 0, fmt.Errorf("unknown algorithm")
	}
}

func parseHeuristic(s string, ucs bool) (heuristic.Kind, error) {
	if ucs {
		return heuristic.H1, nil
	}
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "H1":
		return heuristic.H1, nil
	case "H2":
		return heuristic.H2, nil
	case "H3":
		return heuristic.H3, nil
	case "H4":
		return heuristic.H4, nil
	case "H5":
		return heuristic.H5, nil
	default:
		return 0, fmt.Errorf("unknown heuristic")
	}
}
