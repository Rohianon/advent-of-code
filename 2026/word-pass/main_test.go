package main

import (
	"strings"
	"testing"
)

const example = `Seed: abcde
Password start: 60
Password length: 8
`

func TestPassword(t *testing.T) {
	p, err := parseParams(strings.NewReader(example))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := password(p), "dceacbed"; got != want {
		t.Errorf("password = %q, want %q", got, want)
	}
}

// The whole string after step 11 from the puzzle's diagram.
func TestFullString(t *testing.T) {
	want := "abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccdceacbedeacc"
	var b strings.Builder
	for i := range int64(len(want)) {
		b.WriteByte(letterAt("abcde", i))
	}
	if got := b.String(); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestPasswordPartTwo(t *testing.T) {
	p, err := parseParams(strings.NewReader(example))
	if err != nil {
		t.Fatal(err)
	}
	p.Start += partTwoShift
	if got, want := password(p), "edebcaac"; got != want {
		t.Errorf("password = %q, want %q", got, want)
	}
}
