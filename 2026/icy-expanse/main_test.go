package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"sort"
	"strings"
	"testing"
)

var regions = []string{`###################
#@#...#@....#@....#
#.#.#.#.###.#.#####
#...#.#.#.#.#.#...#
#.#####.#.#.#.#.#.#
#....S#...#S#...#S#
###################`, `#########################
#@..#.#@....#@..#.#@....#
#.###.#.#####.#.#.#####.#
#.....#.#...#.#.#.#.#...#
#####.#.#.###.###.#.#.###
#....S#....S#....S#....S#
#########################`, `#########################
#@..#...#@....#.#@......#
#.#.#.#.#.#####.#.#.#####
#.#...#.#.#.....#.#.....#
#.#######.#.###.#.#####.#
#...#...#.#...#.#.#...#.#
#.#.#.###.###.#.#.###.#.#
#.#....S#.....#S#...#..S#
#########################`}

func TestFewestMoves(t *testing.T) {
	for i, want := range []int{28, 36, 48} {
		if got := fewestMoves(regions[i]); got != want {
			t.Errorf("region %d = %d, want %d", i+1, got, want)
		}
	}
}

// Small random rooms where robots get in each other's way: the A* answer
// must match a plain breadth-first search over every robot layout.
func TestMatchesBruteForce(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for trial := range 300 {
		h, w := 3+rng.IntN(3), 3+rng.IntN(4)
		g := make([][]byte, h+2)
		for r := range g {
			g[r] = []byte(strings.Repeat("#", w+2))
		}
		var open [][2]int
		for r := 1; r <= h; r++ {
			for c := 1; c <= w; c++ {
				if rng.IntN(10) < 7 {
					g[r][c] = '.'
					open = append(open, [2]int{r, c})
				}
			}
		}
		if len(open) < 4 {
			continue
		}
		rng.Shuffle(len(open), func(i, j int) { open[i], open[j] = open[j], open[i] })
		n := 2 + rng.IntN(2)
		for i := range n {
			g[open[i][0]][open[i][1]] = '@'
		}
		for i := n; i < len(open) && i < 2*n; i++ {
			g[open[i][0]][open[i][1]] = 'S'
		}
		lines := make([]string, len(g))
		for i := range g {
			lines[i] = string(g[i])
		}
		region := strings.Join(lines, "\n")
		want, ok := bruteForce(g)
		if !ok {
			continue // some robot can't reach enough shelters
		}
		if got := fewestMoves(region); got != want {
			t.Fatalf("trial %d: got %d, want %d\n%s", trial, got, want, region)
		}
	}
}

func bruteForce(g [][]byte) (int, bool) {
	type pos = [2]int
	var start []pos
	for r := range g {
		for c := range g[r] {
			if g[r][c] == '@' {
				start = append(start, pos{r, c})
			}
		}
	}
	keyOf := func(p []pos) string {
		q := append([]pos(nil), p...)
		sort.Slice(q, func(i, j int) bool { return q[i][0]*100+q[i][1] < q[j][0]*100+q[j][1] })
		return fmt.Sprint(q)
	}
	seen := map[string]bool{keyOf(start): true}
	level := [][]pos{start}
	for steps := 0; len(level) > 0; steps++ {
		var next [][]pos
		for _, p := range level {
			done := true
			for _, x := range p {
				if g[x[0]][x[1]] != 'S' {
					done = false
				}
			}
			if done {
				return steps, true
			}
			for i, x := range p {
				for _, d := range []pos{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
					y := pos{x[0] + d[0], x[1] + d[1]}
					if g[y[0]][y[1]] == '#' || slices.Contains(p, y) {
						continue
					}
					q := append([]pos(nil), p...)
					q[i] = y
					if k := keyOf(q); !seen[k] {
						seen[k] = true
						next = append(next, q)
					}
				}
			}
		}
		level = next
	}
	return 0, false
}

func TestProduct(t *testing.T) {
	if got := product(strings.Join(regions, "\n\n")).String(); got != "48384" {
		t.Errorf("product = %s, want 48384", got)
	}
}

func TestFewestBroadcasts(t *testing.T) {
	for i, want := range []int{21, 16, 34} {
		if got := fewestBroadcasts(regions[i]); got != want {
			t.Errorf("region %d = %d, want %d", i+1, got, want)
		}
	}
	if got := broadcastProduct(strings.Join(regions, "\n\n")).String(); got != "11424" {
		t.Errorf("product = %s, want 11424", got)
	}
}
