package main

import (
	"strings"
	"testing"
)

func TestCountSquares(t *testing.T) {
	tests := []struct {
		name string
		grid string
		want int
	}{
		{"one big", `
#...#
.....
.....
.....
#...#`, 1},
		{"one offset", `
.#..#
.....
.....
.#..#
.....`, 1},
		{"one tiny", `
.....
.....
.##..
.##..
.....`, 1},
		{"one hidden", `
#.###
.##.#
##.##
.#.#.
.##.#`, 1},
		{"two nested", `
#..#
.##.
.##.
#..#`, 2},
		{"two sharing a corner", `
#...#
.....
..#.#
.....
#.#.#`, 2},
		{"two overlapping", `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#`, 2},
		{"two apart", `
.##..
.##.#
.....
#.##.
..##.`, 2},
		{"five", `
#.#.#
.....
#.#.#
.....
#.#.#`, 5},
		{"thirty", `
#####
#####
#####
#####
#####`, 30},
	}

	for _, tt := range tests {
		grid, err := parseGrid(strings.NewReader(tt.grid))
		if err != nil {
			t.Fatalf("%s: parse: %v", tt.name, err)
		}
		if got := countSquares(grid); got != tt.want {
			t.Errorf("%s: countSquares = %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestCountAnySquares(t *testing.T) {
	tests := []struct {
		name string
		grid string
		want int
	}{
		{"one straight", `
#...#
.....
.....
.....
#...#`, 1},
		{"one tilted", `
.#...
....#
.....
#....
...#.`, 1},
		{"one diamond", `
..#..
.....
#...#
.....
..#..`, 1},
		{"one wide tilt", `
....#..
.......
#......
.......
......#
.......
..#....`, 1},
		{"six straight", `
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`, 6},
		{"six tilted", `
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`, 6},
		{"five hidden", `
#.###
.##.#
##.##
.#.#.
.##.#`, 5},
		{"full 7x7", `
#######
#######
#######
#######
#######
#######
#######`, 196},
	}

	for _, tt := range tests {
		grid, err := parseGrid(strings.NewReader(tt.grid))
		if err != nil {
			t.Fatalf("%s: parse: %v", tt.name, err)
		}
		if got := countAnySquares(grid); got != tt.want {
			t.Errorf("%s: countAnySquares = %d, want %d", tt.name, got, tt.want)
		}
	}
}
