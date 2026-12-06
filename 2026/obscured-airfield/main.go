package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"strings"
)

func main() {
	graph, err := parseGraph(os.Stdin)
	if err != nil {
		log.Fatalf("parse input: %v", err)
	}
	mid, err := middleLight(graph)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("part 1:", mid)

	anchors := map[string]Point{"1": {47, 30}, "2": {29, 59}, "3": {56, 35}}
	p, err := placeLight(graph, anchors, "2026")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("part 2: %d,%d\n", p.X, p.Y)
}

// Graph maps each light ID to the set of lights it is wired to.
type Graph map[string]map[string]bool

// parseGraph reads lines like "5-7,6,2". Wires go both ways.
func parseGraph(r io.Reader) (Graph, error) {
	g := Graph{}
	link := func(a, b string) {
		if g[a] == nil {
			g[a] = map[string]bool{}
		}
		g[a][b] = true
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		id, rest, ok := strings.Cut(line, "-")
		if !ok {
			return nil, fmt.Errorf("bad line %q", line)
		}
		if g[id] == nil {
			g[id] = map[string]bool{}
		}
		for _, other := range strings.Split(rest, ",") {
			other = strings.TrimSpace(other)
			if other == "" {
				continue
			}
			link(id, other)
			link(other, id)
		}
	}
	return g, sc.Err()
}

// middleLight finds the light in the exact middle of the square grid.
//
// Idea: peel the grid like an onion. Lights on the outer ring have fewer
// than 4 wires (corners 2, edges 3); inner lights have 4. Remove every
// light with fewer than 4 wires to lights still left, and repeat. The
// last light standing is the middle.
func middleLight(g Graph) (string, error) {
	left := map[string]bool{}
	for id := range g {
		left[id] = true
	}
	for len(left) > 1 {
		var ring []string
		for id := range left {
			n := 0
			for other := range g[id] {
				if left[other] {
					n++
				}
			}
			if n < 4 {
				ring = append(ring, id)
			}
		}
		if len(ring) == len(left) {
			return "", fmt.Errorf("no single middle: %d lights left in the last ring", len(left))
		}
		for _, id := range ring {
			delete(left, id)
		}
	}
	for id := range left {
		return id, nil
	}
	return "", fmt.Errorf("empty grid")
}

// Point is an x,y coordinate.
type Point struct{ X, Y int }

func (p Point) Sub(q Point) Point { return Point{p.X - q.X, p.Y - q.Y} }
func (p Point) Add(q Point) Point { return Point{p.X + q.X, p.Y + q.Y} }

// layout untangles the graph into a square grid and returns each light's
// own (column,row) spot. Which way is "up" is arbitrary here; part 2 fixes
// the orientation afterwards.
//
// Steps:
//  1. Pick any corner (a light with 2 wires) as (0,0).
//  2. Walk along the two outside edges from it to get row 0 and column 0.
//  3. Fill in the rest: the light at (c,r) is the one wired to both the
//     light above it and the light to its left (other than the diagonal
//     one at (c-1,r-1), which is wired to both of those too).
func layout(g Graph) (map[string]Point, error) {
	n := int(math.Round(math.Sqrt(float64(len(g)))))
	if n*n != len(g) {
		return nil, fmt.Errorf("%d lights is not a square grid", len(g))
	}
	pos := map[string]Point{}
	if n == 1 {
		for id := range g {
			pos[id] = Point{0, 0}
		}
		return pos, nil
	}

	var corner string
	for id, nb := range g {
		if len(nb) == 2 {
			corner = id
			break
		}
	}
	if corner == "" {
		return nil, fmt.Errorf("no corner light found")
	}
	var firstSteps []string
	for id := range g[corner] {
		firstSteps = append(firstSteps, id)
	}

	// walkEdge follows the outside edge for n lights, starting at the
	// corner and stepping to `first`. Edge lights have fewer than 4 wires.
	walkEdge := func(first string) ([]string, error) {
		line := []string{corner, first}
		for len(line) < n {
			prev, cur := line[len(line)-2], line[len(line)-1]
			next := ""
			for id := range g[cur] {
				if id != prev && len(g[id]) < 4 {
					next = id
				}
			}
			if next == "" {
				return nil, fmt.Errorf("edge walk got stuck at %s", cur)
			}
			line = append(line, next)
		}
		return line, nil
	}

	grid := make([][]string, n) // grid[row][col]
	for r := range grid {
		grid[r] = make([]string, n)
	}
	top, err := walkEdge(firstSteps[0])
	if err != nil {
		return nil, err
	}
	left, err := walkEdge(firstSteps[1])
	if err != nil {
		return nil, err
	}
	for i := 0; i < n; i++ {
		grid[0][i] = top[i]
		grid[i][0] = left[i]
	}
	for r := 1; r < n; r++ {
		for c := 1; c < n; c++ {
			up, lf, diag := grid[r-1][c], grid[r][c-1], grid[r-1][c-1]
			found := ""
			for id := range g[up] {
				if id != diag && g[lf][id] {
					found = id
				}
			}
			if found == "" {
				return nil, fmt.Errorf("no light fits at column %d row %d", c, r)
			}
			grid[r][c] = found
		}
	}
	for r := range grid {
		for c, id := range grid[r] {
			pos[id] = Point{c, r}
		}
	}
	return pos, nil
}

// The 8 ways to turn and flip a square: each is a 2x2 matrix
// {a, b, c, d} meaning (x,y) -> (a*x + b*y, c*x + d*y).
var orientations = [8][4]int{
	{1, 0, 0, 1}, {0, -1, 1, 0}, {-1, 0, 0, -1}, {0, 1, -1, 0}, // rotations
	{-1, 0, 0, 1}, {0, 1, 1, 0}, {1, 0, 0, -1}, {0, -1, -1, 0}, // flips
}

func turn(m [4]int, p Point) Point {
	return Point{m[0]*p.X + m[1]*p.Y, m[2]*p.X + m[3]*p.Y}
}

// placeLight lays the grid out, finds the turn/flip + shift that puts
// every anchor light on its required spot, and returns where `target` lands.
func placeLight(g Graph, anchors map[string]Point, target string) (Point, error) {
	pos, err := layout(g)
	if err != nil {
		return Point{}, err
	}
	if _, ok := pos[target]; !ok {
		return Point{}, fmt.Errorf("light %s not in grid", target)
	}
	var ref string // any anchor, used as the pin point
	for id := range anchors {
		if _, ok := pos[id]; !ok {
			return Point{}, fmt.Errorf("anchor light %s not in grid", id)
		}
		if ref == "" || id < ref {
			ref = id
		}
	}

	var answer Point
	matches := 0
	for _, m := range orientations {
		ok := true
		for id, want := range anchors {
			got := turn(m, pos[id].Sub(pos[ref])).Add(anchors[ref])
			if got != want {
				ok = false
				break
			}
		}
		if ok {
			matches++
			answer = turn(m, pos[target].Sub(pos[ref])).Add(anchors[ref])
		}
	}
	if matches != 1 {
		return Point{}, fmt.Errorf("%d orientations fit the anchors, want exactly 1", matches)
	}
	return answer, nil
}
