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
        height := len(grid)
        width := len(grid[0])

        isTree := func(r, c int) bool {
                if r < 0 || r >= height || c < 0 || c >= width {
                        return false // off the map
                }
                return grid[r][c] == '#'
        }

        count := 0
        for r := 0; r < height; r++ {
                for c := 0; c < width; c++ {
                        if !isTree(r, c) {
                                continue
                        }
                        for dr := -(height - 1); dr <= height-1; dr++ {
                                for dc := -(width - 1); dc <= width-1; dc++ {
                                        if dr == 0 && dc == 0 {
                                                continue // a step of nothing isn't a square
                                        }
                                        // next corner: one step; other side: the step turned (dc, -dr)
                                        if isTree(r+dr, c+dc) && isTree(r+dc, c-dr) && isTree(r+dr+dc, c+dc-dr) {
                                                count++
                                        }
                                }
                        }
                }
        }
        return count / 4 // every square was found once from each corner
}