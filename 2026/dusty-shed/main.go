package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	ids, err := parseIDs(os.Stdin)
	if err != nil {
		log.Fatalf("parse input: %v", err)
	}

	fmt.Println(productOfTopThree(ids))
}

// parseIDs reads one container ID per line.
func parseIDs(r io.Reader) ([]int, error) {
	scanner := bufio.NewScanner(r)
	ids := make([]int, 0, 1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		id, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("parsing id %q: %w", line, err)
		}
		ids = append(ids, id)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return ids, nil
}

// productOfTopThree multiplies together the three IDs that appear most often.
func productOfTopThree(ids []int) int {
	// TODO: solve part 1
	return 0
}
