# KenKen Puzzle Generator

A command-line tool written in Go that generates random [KenKen](https://en.wikipedia.org/wiki/KenKen) puzzles and outputs them as JSON.

## Building

```sh
go build -o kenken ./main.go
```

## Usage

```sh
./kenken -size <N>
```

`-size` sets the grid dimension (NxN). Accepts values from 2 to 9. Defaults to 4.

### Examples

```sh
./kenken -size 4    # generate a 4x4 puzzle
./kenken -size 6    # generate a 6x6 puzzle
./kenken            # defaults to 4x4
```

## Output Format

The program writes a JSON object to stdout:

```json
{
  "grid_size": 4,
  "cages": [
    {
      "target": 12,
      "operation": "×",
      "cells": [[0, 0], [0, 1], [0, 2]]
    },
    {
      "target": 2,
      "operation": null,
      "cells": [[0, 3]]
    },
    {
      "target": 3,
      "operation": "-",
      "cells": [[1, 0], [1, 1]]
    }
  ]
}
```

| Field | Description |
|-------|-------------|
| `grid_size` | The NxN dimension of the puzzle |
| `cages[].target` | The target number for the cage |
| `cages[].operation` | One of `"+"`, `"-"`, `"×"`, `"÷"`, or `null` for single-cell cages |
| `cages[].cells` | Array of `[row, col]` positions (0-indexed, top-left origin) |

## How It Works

1. **Latin square** — Generates a valid NxN grid where each row and column contains the numbers 1–N exactly once, then randomises it by shuffling rows, columns, and relabeling digits.
2. **Cage partitioning** — Walks the grid and grows connected cages of 1–4 cells using randomised neighbor selection.
3. **Operation assignment** — For each cage:
   - **1 cell**: no operation (`null`), target equals the cell value.
   - **2 cells**: randomly picks from `+`, `×`, `-`, `÷` (÷ only when one value evenly divides the other).
   - **3–4 cells**: randomly picks `+` or `×`.
4. **Unique-solution validation** — A backtracking solver verifies the puzzle has exactly one solution. If not, the puzzle is regenerated until a uniquely solvable one is found.
