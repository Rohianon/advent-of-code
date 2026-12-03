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
	// TODO: your turn!
	return 0
}
