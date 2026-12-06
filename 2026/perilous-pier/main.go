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
	barcodes, err := parseBarcodes(os.Stdin)
	if err != nil {
		log.Fatalf("parse input: %v", err)
	}

	total := 0
	for _, code := range barcodes {
		total += minInstructions(code)
	}
	fmt.Println("part 1:", total)
	fmt.Println("part 2:", minInstructions(strings.Join(barcodes, "")))
}

// parseBarcodes reads one barcode per line, like "o??v???y".
func parseBarcodes(r io.Reader) ([]string, error) {
	var barcodes []string
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line != "" {
			barcodes = append(barcodes, line)
		}
	}
	return barcodes, sc.Err()
}

// minInstructions returns the fewest instructions the printer needs
// so that repeating them reproduces every known color in code.
// A '?' can be any color.
func minInstructions(code string) int {
	for k := 1; k < len(code); k++ {
		if fits(code, k) {
			return k
		}
	}
	return max(len(code), 1)
}

// fits reports whether a pattern of length k can reproduce code:
// every position i is printed by pattern letter i%k, so all known
// colors that share the same i%k must agree.
func fits(code string, k int) bool {
	want := make([]byte, k) // 0 = no known color yet
	for i := 0; i < len(code); i++ {
		c := code[i]
		if c == '?' {
			continue
		}
		j := i % k
		if want[j] == 0 {
			want[j] = c
		} else if want[j] != c {
			return false
		}
	}
	return true
}
