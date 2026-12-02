package main

import "testing"

func TestTotalDistance(t *testing.T) {
	tests := []struct {
		program string
		want    int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, tt := range tests {
		if got := totalDistance(tt.program); got != tt.want {
			t.Errorf("totalDistance(%q) = %d, want %d", tt.program, got, tt.want)
		}
	}
}
