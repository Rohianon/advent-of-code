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
	fmt.Println("part 2:", rearrangedDistance(program))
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
	const order = "roygbv"

	here := 0 
	total := 0

	for _, c := range program {
		there := strings.IndexRune(order, c) // 'g' -> 3

		if there < 0 {
			continue // ignore anything that isn't a color
		}

		steps := (there - here + 6) % 6
		if steps == 0 {
			steps = 6 // never stand still: go a full lap
		}

		total += steps 
		here = there // the robot moves
	}

	return total
}

// rearrangedDistance returns how far the robot walks when, before every move,
// it is handed whichever remaining instruction sends it the furthest.
func rearrangedDistance(program string) int {
	const order = "roygbv"

	count := [6]int{}
	moves := 0

	for _, c := range program {
		i := strings.IndexRune(order, c)
		if i < 0 {
			continue
		}
		count[i]++
		moves++
	}

	here := 0
	total := 0

	for m := 0; m < moves; m++ {
		there := here
		for k := 0; k < 6; k++ {
			there = (here - k + 6) % 6
			if count[there] > 0 {
				break
			}
		}

		steps := (there - here + 6) % 6
		if steps == 0 {
			steps = 6
		}

		total += steps
		count[there]--
		here = there
	}
	return total
}
