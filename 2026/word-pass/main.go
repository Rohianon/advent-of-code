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

// Params is the puzzle input: the seed and where the password sits.
type Params struct {
	Seed   string
	Start  int64 // 1-based position of the first password letter
	Length int64
}

func main() {
	p, err := parseParams(os.Stdin)
	if err != nil {
		log.Fatalf("parse input: %v", err)
	}
	fmt.Println("part 1:", password(p))

	p.Start += partTwoShift
	fmt.Println("part 2:", password(p))
}

func parseParams(r io.Reader) (Params, error) {
	var p Params
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		key, val, ok := strings.Cut(sc.Text(), ":")
		if !ok {
			continue
		}
		val = strings.TrimSpace(val)
		var err error
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "seed":
			p.Seed = val
		case "password start":
			p.Start, err = strconv.ParseInt(val, 10, 64)
		case "password length":
			p.Length, err = strconv.ParseInt(val, 10, 64)
		}
		if err != nil {
			return p, fmt.Errorf("%q: %w", sc.Text(), err)
		}
	}
	if p.Seed == "" {
		return p, fmt.Errorf("no seed found")
	}
	return p, sc.Err()
}

// partTwoShift is what part 2 adds to the password start.
const partTwoShift = 100000000000000

// lenAfter is the string length after n steps: seed + 1 + 2 + ... + n.
func lenAfter(seedLen, n int64) int64 {
	return seedLen + n*(n+1)/2
}

// letterAt returns the letter at 0-based position pos of the endless string,
// without building it. Every letter past the seed was copied from an earlier
// spot, so we follow it back until we land inside the seed.
func letterAt(seed string, pos int64) byte {
	s := int64(len(seed))
	for pos >= s {
		// Find step n that wrote pos: lenAfter(n-1) <= pos < lenAfter(n).
		lo, hi := int64(1), int64(1)
		for lenAfter(s, hi) <= pos {
			hi *= 2
		}
		for lo < hi {
			mid := (lo + hi) / 2
			if lenAfter(s, mid) > pos {
				hi = mid
			} else {
				lo = mid + 1
			}
		}
		n := lo
		off := pos - lenAfter(s, n-1) // 0..n-1 inside the reversed copy
		// Step n copied positions n-1 .. 2n-2 in reverse, so the first
		// written letter came from 2n-2 and the last from n-1.
		pos = 2*n - 2 - off
	}
	return seed[pos]
}

func password(p Params) string {
	var b strings.Builder
	for i := int64(0); i < p.Length; i++ {
		b.WriteByte(letterAt(p.Seed, p.Start-1+i))
	}
	return b.String()
}
