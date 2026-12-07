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
