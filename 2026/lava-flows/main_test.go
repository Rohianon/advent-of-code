package main

import (
	"strings"
	"testing"
)

const example = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B
`

func TestLocate(t *testing.T) {
	rules, err := parseRules(strings.NewReader(example))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]Point{
		"B":      {10623, 13546},
		"D":      {10501, 13717},
		"C":      {10410, 13777},
		"SHOVEL": {10185, 13797},
	}
	for name, w := range want {
		got, err := locate(rules, name)
		if err != nil {
			t.Fatal(err)
		}
		if got != w {
			t.Errorf("%s = %v, want %v", name, got, w)
		}
	}
	if _, err := locate(rules, "G"); err == nil {
		t.Error("G should be unlocatable (H is never defined)")
	}
}

func TestSolveMatchesExample(t *testing.T) {
	rules, err := parseRules(strings.NewReader(example))
	if err != nil {
		t.Fatal(err)
	}
	got, err := solve(rules, "SHOVEL")
	if err != nil {
		t.Fatal(err)
	}
	if want := (Point{10185, 13797}); got != want {
		t.Errorf("SHOVEL = %v, want %v", got, want)
	}
	if _, err := solve(rules, "G"); err == nil {
		t.Error("G should be unlocatable (H is never defined)")
	}
}

// X is only fixed by combining both rules for M: walking forward never
// reaches it, but M = (A+X)/2 and M = B+(1,1) together give X.
func TestSolveNeedsBothRules(t *testing.T) {
	const in = `A is at 0,0
B is at 4,6
M is between A and X
M is +1,+1 from B
`
	rules, err := parseRules(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := locate(rules, "X"); err == nil {
		t.Fatal("locate should not find X")
	}
	got, err := solve(rules, "X")
	if err != nil {
		t.Fatal(err)
	}
	if want := (Point{10, 14}); got != want {
		t.Errorf("X = %v, want %v", got, want)
	}
}
