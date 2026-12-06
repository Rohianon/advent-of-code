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
	graph, err := parseGraph(os.Stdin)
	if err != nil {
		log.Fatalf("parse input: %v", err)
	}
	mid, err := middleLight(graph)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("part 1:", mid)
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
