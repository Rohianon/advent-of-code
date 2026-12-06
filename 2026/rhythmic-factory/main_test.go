package main

import "testing"

const example = "[9] [*9] [/2] [1->9] [oct] [bksp]"

func TestParseButtons(t *testing.T) {
	got := parseButtons(example)
	want := []Button{
		{Kind: "append", A: "9"},
		{Kind: "mul", A: "9"},
		{Kind: "div", A: "2"},
		{Kind: "replace", A: "1", B: "9"},
		{Kind: "oct"},
		{Kind: "bksp"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d buttons, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("button %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestReachableSumExample(t *testing.T) {
	if got := reachableSum(parseButtons(example), 3); got != 4268 {
		t.Errorf("reachableSum = %d, want 4268", got)
	}
}
