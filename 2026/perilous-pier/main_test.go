package main

import "testing"

func TestMinInstructions(t *testing.T) {
	tests := []struct {
		code string
		want int
	}{
		{"rgbrgbrgbr", 3},
		{"?rv", 2},
		{"o??v???y", 5},
		{"??bg?v??", 4},
		{"??b?????", 1},
		{"???", 1},
	}
	for _, tt := range tests {
		if got := minInstructions(tt.code); got != tt.want {
			t.Errorf("minInstructions(%q) = %d, want %d", tt.code, got, tt.want)
		}
	}
}

func TestExampleTotal(t *testing.T) {
	codes := []string{"rgbrgbrgbr", "?rv", "o??v???y", "??bg?v??", "??b?????", "???"}
	total := 0
	for _, c := range codes {
		total += minInstructions(c)
	}
	if total != 16 {
		t.Errorf("total = %d, want 16", total)
	}
}
