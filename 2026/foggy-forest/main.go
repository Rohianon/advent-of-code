package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func main() {
	grid, err := parseGrid(os.Stdin)
	if err != nil {
		log.Fatalf("parse input: %v", err)
	}

	fmt.Println("part 1:", countSquares(grid))
	fmt.Println("part 2:", countAnySquares(grid))
}

// parseGrid reads the forest map: one string per row, '#' is a tree, '.' is empty.
func parseGrid(r io.Reader) ([]string, error) {
	var grid []string
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line != "" {
			grid = append(grid, line)
		}
	}
	return grid, sc.Err()
}

// countSquares returns how many squares (lined up with the grid)
// have a tree on all four corners.
func countSquares(grid []string) int {
	count := 0
	height := len(grid)
	for r := 0; r < height; r++ {
		width := len(grid[r])
		for c := 0; c < width; c++ {
			if grid[r][c] != '#' {
				continue // no tree here, so no square can start here
			}

			for s := 1; r + s < height && c + s < width; s++ {
				if grid[r][c+s] == '#' && grid[r+s][c] == '#' && grid[r+s][c+s] == '#' {
					count++
				}
			}
		}
	}
	return count
}

// countAnySquares returns how many squares, at any rotation,
// have a tree on all four corners.
func countAnySquares(grid []string) int {
	// TODO: your turn!
	return 0
}
