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
	if got := reachableSum(parseButtons(example), 3, 0).String(); got != "4268" {
		t.Errorf("reachableSum = %s, want 4268", got)
	}
}

func TestReachableSumPart2Example(t *testing.T) {
	if got := reachableSum(parseButtons(example), -1, 4).String(); got != "35332647" {
		t.Errorf("reachableSum = %s, want 35332647", got)
	}
}

func TestPress(t *testing.T) {
	tests := []struct {
		screen string
		b      Button
		want   string
	}{
		{"0", Button{Kind: "append", A: "3"}, "3"},
		{"3", Button{Kind: "append", A: "3"}, "33"},
		{"0", Button{Kind: "mul", A: "11"}, "0"},
		{"123", Button{Kind: "mul", A: "11"}, "1353"},
		{"118", Button{Kind: "div", A: "7"}, "16"},
		{"16", Button{Kind: "div", A: "7"}, "2"},
		{"101", Button{Kind: "replace", A: "1", B: "8"}, "808"},
		{"0", Button{Kind: "replace", A: "0", B: "8"}, "8"},
		{"123", Button{Kind: "oct"}, "173"},
		{"173", Button{Kind: "oct"}, "255"},
		{"26", Button{Kind: "bksp"}, "2"},
		{"2", Button{Kind: "bksp"}, "0"},
		{"0", Button{Kind: "bksp"}, "0"},
	}
	for _, tt := range tests {
		if got := press(tt.screen, tt.b); got != tt.want {
			t.Errorf("press(%q, %+v) = %q, want %q", tt.screen, tt.b, got, tt.want)
		}
	}
}
