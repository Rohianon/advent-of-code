package main

import (
	"strings"
	"testing"
)

const exampleInput = `
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

func TestExampleProduct(t *testing.T) {
	ids, err := parseIDs(strings.NewReader(exampleInput))
	if err != nil {
		t.Fatalf("parseIDs() err = %v", err)
	}

	got := productOfTopThree(ids)
	want := 186276

	if got != want {
		t.Fatalf("productOfTopThree() = %d, want %d", got, want)
	}
}

func TestExampleProductLeast(t *testing.T) {
	ids, err := parseIDs(strings.NewReader(exampleInput))
	if err != nil {
		t.Fatalf("parseIDs() err = %v", err)
	}

	got := productOfBottomThree(ids)
	want := 193050

	if got != want {
		t.Fatalf("productOfBottomThree() = %d, want %d", got, want)
	}
}
