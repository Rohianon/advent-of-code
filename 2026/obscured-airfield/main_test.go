package main

import (
	"strconv"
	"strings"
	"testing"
)

const example = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
`

func TestMiddleLightExample(t *testing.T) {
	g, err := parseGraph(strings.NewReader(example))
	if err != nil {
		t.Fatal(err)
	}
	got, err := middleLight(g)
	if err != nil {
		t.Fatal(err)
	}
	if got != "6" {
		t.Errorf("middleLight = %s, want 6", got)
	}
}

func TestParseGraphIsUndirected(t *testing.T) {
	g, _ := parseGraph(strings.NewReader(example))
	// "7-8" should also make 8 point back to 7.
	if !g["8"]["7"] {
		t.Error("8 should be connected to 7")
	}
	if len(g["6"]) != 4 {
		t.Errorf("light 6 has %d wires, want 4", len(g["6"]))
	}
}

// A bigger 5x5 grid, IDs r*5+c, so the middle is 12.
func TestMiddleLight5x5(t *testing.T) {
	var sb strings.Builder
	for r := 0; r < 5; r++ {
		for c := 0; c < 5; c++ {
			var nbrs []string
			if c+1 < 5 {
				nbrs = append(nbrs, itoa(r*5+c+1))
			}
			if r+1 < 5 {
				nbrs = append(nbrs, itoa((r+1)*5+c))
			}
			if len(nbrs) > 0 {
				sb.WriteString(itoa(r*5+c) + "-" + strings.Join(nbrs, ",") + "\n")
			}
		}
	}
	g, _ := parseGraph(strings.NewReader(sb.String()))
	if got, err := middleLight(g); err != nil || got != "12" {
		t.Errorf("middleLight = %q, %v; want 12", got, err)
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestPlaceLightExample(t *testing.T) {
	g, _ := parseGraph(strings.NewReader(example))
	anchors := map[string]Point{"1": {11, 20}, "2": {10, 22}, "3": {12, 20}}
	got, err := placeLight(g, anchors, "7")
	if err != nil {
		t.Fatal(err)
	}
	if want := (Point{12, 22}); got != want {
		t.Errorf("light 7 at %v, want %v", got, want)
	}
}
