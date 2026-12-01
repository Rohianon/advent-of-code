package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	ids, err := parseIDs(os.Stdin)
	if err != nil {
		log.Fatalf("parse input: %v", err)
	}

	fmt.Println("part 1:", productOfTopThree(ids))
	fmt.Println("part 2:", productOfBottomThree(ids))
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
	ranked := rankByCount(ids)
	if len(ranked) < 3 {
		return 0
	}
	return ranked[0] * ranked[1] * ranked[2]
}

// productOfBottomThree multiplies together the three IDs that appear least often.
func productOfBottomThree(ids []int) int {
	ranked := rankByCount(ids)
	n := len(ranked)
	if n < 3 {
		return 0
	}
	return ranked[n-1] * ranked[n-2] * ranked[n-3]
}

// rankByCount returns the distinct IDs ordered from most to least frequent.
// Ties are broken by ID so the result is deterministic.
func rankByCount(ids []int) []int {
	counts := make(map[int]int)
	for _, id := range ids {
		counts[id]++
	}

	unique := make([]int, 0, len(counts))
	for id := range counts {
		unique = append(unique, id)
	}
	sort.Slice(unique, func(i, j int) bool {
		if counts[unique[i]] != counts[unique[j]] {
			return counts[unique[i]] > counts[unique[j]]
		}
		return unique[i] < unique[j]
	})

	return unique
}
