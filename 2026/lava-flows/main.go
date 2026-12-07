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

type Point struct{ X, Y int }

// Rule is one instruction line: "Name is at x,y", "Name is dx,dy from A"
// or "Name is between A and B".
type Rule struct {
	Name string
	Kind string // "at", "from", "between"
	P    Point  // the position for "at", the offset for "from"
	A, B string
}

func main() {
	rules, err := parseRules(os.Stdin)
	if err != nil {
		log.Fatalf("parse input: %v", err)
	}
	p, err := locate(rules, "SHOVEL")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("part 1: %d,%d\n", p.X, p.Y)
}

func parsePair(s string) (Point, error) {
	xs, ys, ok := strings.Cut(s, ",")
	if !ok {
		return Point{}, fmt.Errorf("bad pair %q", s)
	}
	x, err := strconv.Atoi(xs)
	if err != nil {
		return Point{}, err
	}
	y, err := strconv.Atoi(ys)
	if err != nil {
		return Point{}, err
	}
	return Point{x, y}, nil
}

func parseRules(r io.Reader) ([]Rule, error) {
	var rules []Rule
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 0 {
			continue
		}
		switch {
		case len(f) == 4 && f[1] == "is" && f[2] == "at":
			p, err := parsePair(f[3])
			if err != nil {
				return nil, err
			}
			rules = append(rules, Rule{Name: f[0], Kind: "at", P: p})
		case len(f) == 5 && f[1] == "is" && f[3] == "from":
			p, err := parsePair(f[2])
			if err != nil {
				return nil, err
			}
			rules = append(rules, Rule{Name: f[0], Kind: "from", P: p, A: f[4]})
		case len(f) == 6 && f[1] == "is" && f[2] == "between" && f[4] == "and":
			rules = append(rules, Rule{Name: f[0], Kind: "between", A: f[3], B: f[5]})
		default:
			return nil, fmt.Errorf("bad line %q", sc.Text())
		}
	}
	return rules, sc.Err()
}

// locate keeps sweeping over the rules, filling in every location whose
// rule only needs locations we already know, until target is known or
// a sweep learns nothing new. A name can have several rules; the first
// one that becomes solvable wins.
func locate(rules []Rule, target string) (Point, error) {
	known := map[string]Point{}
	for {
		progress := false
		for _, r := range rules {
			if _, ok := known[r.Name]; ok {
				continue
			}
			switch r.Kind {
			case "at":
				known[r.Name] = r.P
				progress = true
			case "from":
				if a, ok := known[r.A]; ok {
					known[r.Name] = Point{a.X + r.P.X, a.Y + r.P.Y}
					progress = true
				}
			case "between":
				a, okA := known[r.A]
				b, okB := known[r.B]
				if okA && okB {
					known[r.Name] = Point{(a.X + b.X) / 2, (a.Y + b.Y) / 2}
					progress = true
				}
			}
		}
		if p, ok := known[target]; ok {
			return p, nil
		}
		if !progress {
			return Point{}, fmt.Errorf("cannot locate %s", target)
		}
	}
}
