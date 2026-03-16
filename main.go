package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"os"
)

// Cage represents a KenKen cage with a target number, operation, and cell positions.
type Cage struct {
	Target    int      `json:"target"`
	Operation *string  `json:"operation"`
	Cells     [][2]int `json:"cells"`
}

// Puzzle represents the full KenKen puzzle output.
type Puzzle struct {
	GridSize int    `json:"grid_size"`
	Cages    []Cage `json:"cages"`
}

func main() {
	size := flag.Int("size", 4, "size of the KenKen grid (NxN)")
	flag.Parse()

	n := *size
	if n < 2 || n > 9 {
		fmt.Fprintln(os.Stderr, "grid size must be between 2 and 9")
		os.Exit(1)
	}

	var puzzle Puzzle
	for {
		grid := generateLatinSquare(n)
		cages := partitionIntoCages(n)
		assignOperations(grid, cages)

		puzzle = Puzzle{
			GridSize: n,
			Cages:    cages,
		}

		if countSolutions(puzzle, 2) == 1 {
			break
		}
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(puzzle); err != nil {
		fmt.Fprintf(os.Stderr, "error encoding JSON: %v\n", err)
		os.Exit(1)
	}
}

// generateLatinSquare builds an NxN Latin square by starting with a shifted
// row pattern and then shuffling rows and columns to randomise it.
func generateLatinSquare(n int) [][]int {
	grid := make([][]int, n)
	for i := range grid {
		grid[i] = make([]int, n)
		for j := range grid[i] {
			grid[i][j] = (i+j)%n + 1
		}
	}

	// Shuffle rows
	rand.Shuffle(n, func(i, j int) {
		grid[i], grid[j] = grid[j], grid[i]
	})

	// Shuffle columns
	rand.Shuffle(n, func(i, j int) {
		for r := 0; r < n; r++ {
			grid[r][i], grid[r][j] = grid[r][j], grid[r][i]
		}
	})

	// Permute the digit labels so the pattern is less predictable
	perm := rand.Perm(n)
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			grid[r][c] = perm[grid[r][c]-1] + 1
		}
	}

	return grid
}

// partitionIntoCages randomly partitions the NxN grid into connected cages
// of size 1–4 using a randomised flood-fill approach.
func partitionIntoCages(n int) []Cage {
	used := make([][]bool, n)
	for i := range used {
		used[i] = make([]bool, n)
	}

	var cages []Cage
	directions := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if used[r][c] {
				continue
			}

			// Start a new cage from this cell
			maxCageSize := 1 + rand.Intn(4) // 1–4
			cells := [][2]int{{r, c}}
			used[r][c] = true

			// Grow the cage by randomly picking neighbours
			for len(cells) < maxCageSize {
				// Collect all unused neighbours of current cage cells
				var neighbours [][2]int
				for _, cell := range cells {
					for _, d := range directions {
						nr, nc := cell[0]+d[0], cell[1]+d[1]
						if nr >= 0 && nr < n && nc >= 0 && nc < n && !used[nr][nc] {
							neighbours = append(neighbours, [2]int{nr, nc})
						}
					}
				}
				if len(neighbours) == 0 {
					break
				}

				// Deduplicate neighbours
				neighbours = uniqueCells(neighbours)

				// Pick a random neighbour
				pick := neighbours[rand.Intn(len(neighbours))]
				cells = append(cells, pick)
				used[pick[0]][pick[1]] = true
			}

			cages = append(cages, Cage{Cells: cells})
		}
	}

	return cages
}

func uniqueCells(cells [][2]int) [][2]int {
	seen := make(map[[2]int]bool)
	var out [][2]int
	for _, c := range cells {
		if !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}

// assignOperations picks a valid operation for each cage and computes its target
// from the actual Latin square values.
func assignOperations(grid [][]int, cages []Cage) {
	for i := range cages {
		cells := cages[i].Cells
		values := make([]int, len(cells))
		for j, c := range cells {
			values[j] = grid[c[0]][c[1]]
		}

		if len(values) == 1 {
			// Single-cell cage: no operation, target is the cell value
			cages[i].Target = values[0]
			cages[i].Operation = nil
			continue
		}

		// Choose a random valid operation
		op, target := chooseOperation(values)
		cages[i].Operation = &op
		cages[i].Target = target
	}
}

// chooseOperation picks one of +, -, ×, ÷ that works for the given values.
// - and ÷ are only valid for exactly 2 cells.
func chooseOperation(values []int) (string, int) {
	type option struct {
		op     string
		target int
	}

	var options []option

	// Addition always works
	sum := 0
	for _, v := range values {
		sum += v
	}
	options = append(options, option{"+", sum})

	// Multiplication always works
	prod := 1
	for _, v := range values {
		prod *= v
	}
	options = append(options, option{"×", prod})

	// Subtraction: only for 2-cell cages
	if len(values) == 2 {
		a, b := values[0], values[1]
		if a > b {
			options = append(options, option{"-", a - b})
		} else {
			options = append(options, option{"-", b - a})
		}
	}

	// Division: only for 2-cell cages where one divides the other evenly
	if len(values) == 2 {
		a, b := values[0], values[1]
		if a >= b && b != 0 && a%b == 0 {
			options = append(options, option{"÷", a / b})
		} else if b > a && a != 0 && b%a == 0 {
			options = append(options, option{"÷", b / a})
		}
	}

	pick := options[rand.Intn(len(options))]
	return pick.op, pick.target
}

// countSolutions uses backtracking to count the number of valid solutions
// for the puzzle, stopping early once the count reaches the limit.
func countSolutions(puzzle Puzzle, limit int) int {
	n := puzzle.GridSize
	board := make([][]int, n)
	for i := range board {
		board[i] = make([]int, n)
	}

	// Build a cell-to-cage-index map
	cellCage := make([][]int, n)
	for i := range cellCage {
		cellCage[i] = make([]int, n)
	}
	for ci, cage := range puzzle.Cages {
		for _, cell := range cage.Cells {
			cellCage[cell[0]][cell[1]] = ci
		}
	}

	count := 0
	var solve func(pos int)
	solve = func(pos int) {
		if count >= limit {
			return
		}
		if pos == n*n {
			count++
			return
		}
		r, c := pos/n, pos%n
		for v := 1; v <= n; v++ {
			if !validPlacement(board, n, r, c, v) {
				continue
			}
			board[r][c] = v
			if cageConsistent(board, puzzle.Cages[cellCage[r][c]]) {
				solve(pos + 1)
			}
			board[r][c] = 0
		}
	}
	solve(0)
	return count
}

// validPlacement checks that placing value v at (r,c) doesn't duplicate
// a number in the same row or column.
func validPlacement(board [][]int, n, r, c, v int) bool {
	for i := 0; i < n; i++ {
		if board[r][i] == v || board[i][c] == v {
			return false
		}
	}
	return true
}

// cageConsistent checks whether the current board values for a cage are
// still compatible with its target and operation. Unfilled cells (0) are
// treated as "not yet placed" — partial cages are checked for feasibility,
// fully filled cages are checked for correctness.
func cageConsistent(board [][]int, cage Cage) bool {
	values := make([]int, 0, len(cage.Cells))
	for _, cell := range cage.Cells {
		v := board[cell[0]][cell[1]]
		if v == 0 {
			return true // cage incomplete, can't reject yet
		}
		values = append(values, v)
	}

	// All cells filled — check exact match
	if cage.Operation == nil {
		return values[0] == cage.Target
	}

	switch *cage.Operation {
	case "+":
		sum := 0
		for _, v := range values {
			sum += v
		}
		return sum == cage.Target
	case "×":
		prod := 1
		for _, v := range values {
			prod *= v
		}
		return prod == cage.Target
	case "-":
		a, b := values[0], values[1]
		return a-b == cage.Target || b-a == cage.Target
	case "÷":
		a, b := values[0], values[1]
		return (b != 0 && a%b == 0 && a/b == cage.Target) ||
			(a != 0 && b%a == 0 && b/a == cage.Target)
	}
	return false
}
