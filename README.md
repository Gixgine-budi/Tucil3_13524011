# Ice Sliding Puzzle Solver

A Go CLI that solves **Ice Sliding Puzzle** instances using UCS, GBFS, A* (A-star), and optionally IDA* (Iterative Deepening A-star), with multiple heuristics.

## Features

- Loads grid layout and per-tile traversal costs from a `.txt` file.
- Validates rectangular boards and checkpoint digits `0..n` in order.
- Simulates ice sliding until blocked by a wall (`X`) or falling off the edge.
- Pathfinding with move cost equal to the sum of tile costs entered during each slide (excluding the starting cell of that slide).
- Prints the move sequence, total cost, ASCII visualization per step, search time (excluding file I/O), iteration count, optional solution export, and post-search playback of the solution path.

## Requirements

- [Go](https://go.dev/dl/) **1.21** or newer.
- Windows or Linux (no CGO).

## Algorithms


| Name     | Description                                                                                                                                                                                                          |
| -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **UCS**  | Uniform Cost Search (no heuristic).                                                                                                                                                                                  |
| **GBFS** | Greedy Best-First Search using `h(n)`.                                                                                                                                                                               |
| **A***   | `f(n) = g(n) + h(n)`.                                                                                                                                                                                                |
| **IDA*** | Iterative Deepening A*: depth-first search with an `f = g + h` cutoff; the cutoff increases each outer round. For IDA*, **iterations** count each entry into the recursive search (cumulative across cutoff rounds). |


## Heuristics (H1-H5)

**H1-H3:**

- **H1**: Manhattan distance to the next checkpoint digit (or to `O` when all digits are satisfied).
- **H2**: Sum of Manhattan distances along the chain of remaining digits, ending at `O`.
- **H3**: **H2** multiplied by the smallest **positive** tile cost on walkable cells (weighted-cost intuition).

**H4-H5:**

- **H4**: Chebyshev (L-infinity) distance to the next subgoal (next digit or `O`).
- **H5**: `(NumPhases - phase) * MinPositiveCost` - scales the number of remaining checkpoints by the minimum positive walkable tile cost.

Whether each heuristic is admissible depends on tile weights (including zero-cost tiles); evaluate admissibility in theoretical terms when needed.

## Build

```bash
go build -o bin/solver ./src/cmd/solver
```

On Windows you may use `solver.exe` as the output name.

## Run (CLI)

```bash
./bin/solver
```

Follow the prompts for the puzzle file path, algorithm (`UCS` / `GBFS` / `A*` / `IDA*` or `IDASTAR`), and heuristic (`H1`-`H5`) when required.

Sample puzzle: `[test/spec_example.txt](test/spec_example.txt)`.

## Web GUI (bonus)

A minimal browser UI is available as a separate entrypoint. It embeds static assets (HTML, CSS, vanilla JS) and exposes `POST /api/solve` for the same parsing and search pipeline as the CLI, returning ASCII grid frames for step-by-step playback.

```bash
go run ./src/cmd/web
```

Then open [http://localhost:8080](http://localhost:8080). Override the listen address with `-addr`, for example `-addr :3000`.

To build a standalone binary:

```bash
go build -o bin/web ./src/cmd/web
```

## Tests

```bash
go test ./...
```

## Repository layout

- `src/cmd/solver` - main program.
- `src/cmd/web` - optional HTTP server for the bonus web UI (`src/cmd/web/static` is embedded at build time).
- `src/internal/board`, `input`, `heuristic`, `search`, `solver` - core logic.
- `test/` - text fixtures.
- `bin/` - build output (often gitignored).
- `doc/` - optional PDF or notes.

## Authors

Muhammad Iqbal Raihan
13524011