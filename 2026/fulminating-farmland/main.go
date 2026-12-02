package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func main() {
	program, err := parseProgram(os.Stdin)
	if err != nil {
		log.Fatalf("parse input: %v", err)
	}

	fmt.Println("part 1:", totalDistance(program))
}

// parseProgram reads the robot's program: one string of color letters.
func parseProgram(r io.Reader) (string, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

// totalDistance returns how many steps the robot walks, starting on red,
// when it follows every letter of the program.
func totalDistance(program string) int {
	// TODO: your turn!
	return 0
}
