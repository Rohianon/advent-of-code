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
	// TODO: your code here
	return 0
}
