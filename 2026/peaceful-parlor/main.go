package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

// Directions, used as bit positions.
const (
	up = iota
	right
	down
	left
)

var (
	dr = [4]int{-1, 0, 1, 0}
	dc = [4]int{0, 1, 0, -1}
)

// shapes lists every trace and the directions it connects to.
var shapes = []struct {
	ch   byte
	dirs uint8 // bit d set = connects in direction d
	cost int
}{
	{'|', 1<<up | 1<<down, 2},
	{'-', 1<<left | 1<<right, 3},
	{'F', 1<<down | 1<<right, 5},
	{'7', 1<<down | 1<<left, 7},
	{'L', 1<<up | 1<<right, 11},
	{'J', 1<<up | 1<<left, 13},
}

func main() {
	grid, err := parseGrid(os.Stdin)
	if err != nil {
		log.Fatalf("parse input: %v", err)
	}
	fmt.Println("part 1:", printTime(deduce(grid)))

	full, err := fullLoop(grid)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("part 2:", printTime(full))
}

func parseGrid(r io.Reader) ([]string, error) {
	var grid []string
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		if line := strings.TrimSpace(sc.Text()); line != "" {
			grid = append(grid, line)
		}
	}
	if len(grid) == 0 {
		return nil, fmt.Errorf("empty grid")
	}
	for i, row := range grid {
		if len(row) != len(grid[0]) {
			return nil, fmt.Errorf("row %d has length %d, want %d", i, len(row), len(grid[0]))
		}
	}
	return grid, sc.Err()
}

// deduce fills in every damaged trace whose shape is forced and returns the
// new grid. Each cell keeps a set of shapes it could still be (a bitmask over
// shapes). A shape is crossed out when it points at a neighbour that cannot
// point back, or does not point at a neighbour that must point back. This
// repeats until nothing changes.
func deduce(grid []string) []string {
	h, w := len(grid), len(grid[0])
	all := uint8(1<<len(shapes) - 1)
	poss := make([][]uint8, h) // possible shapes; 0 for '#'
	for r := range h {
		poss[r] = make([]uint8, w)
		for c := range w {
			switch ch := grid[r][c]; ch {
			case '#':
			case '.':
				poss[r][c] = all
			default:
				for i, s := range shapes {
					if s.ch == ch {
						poss[r][c] = 1 << i
					}
				}
			}
		}
	}

	// canLink reports which answers to "does cell (r,c) connect in
	// direction d?" are still possible: bit 0 = no, bit 1 = yes.
	canLink := func(r, c, d int) uint8 {
		if r < 0 || r >= h || c < 0 || c >= w {
			return 1 // off the board: never connects
		}
		var out uint8
		for i, s := range shapes {
			if poss[r][c]&(1<<i) != 0 {
				if s.dirs&(1<<d) != 0 {
					out |= 2
				} else {
					out |= 1
				}
			}
		}
		if poss[r][c] == 0 {
			out = 1 // obstruction
		}
		return out
	}

	for changed := true; changed; {
		changed = false
		for r := range h {
			for c := range w {
				if poss[r][c] == 0 {
					continue
				}
				for i, s := range shapes {
					if poss[r][c]&(1<<i) == 0 {
						continue
					}
					for d := range 4 {
						want := uint8(1) // neighbour must not link back
						if s.dirs&(1<<d) != 0 {
							want = 2 // neighbour must link back
						}
						if canLink(r+dr[d], c+dc[d], (d+2)%4)&want == 0 {
							poss[r][c] &^= 1 << i
							changed = true
							break
						}
					}
				}
			}
		}
	}

	out := make([]string, h)
	for r := range h {
		row := []byte(grid[r])
		for c := range w {
			if row[c] == '.' {
				for i, s := range shapes {
					if poss[r][c] == 1<<i {
						row[c] = s.ch
					}
				}
			}
		}
		out[r] = string(row)
	}
	return out
}

// printTime adds up base cost * position factor for every known trace.
func printTime(grid []string) int {
	total := 0
	for r, row := range grid {
		for c := range len(row) {
			for _, s := range shapes {
				if s.ch == row[c] {
					total += s.cost * (1 + r + 1000*c)
				}
			}
		}
	}
	return total
}
