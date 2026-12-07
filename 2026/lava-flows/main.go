package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"math/big"
	"os"
	"slices"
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

	x, err := solve(rules, "X")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("part 2: %d,%d\n", x.X, x.Y)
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

// solve treats every rule as an equation and solves them all together,
// one axis at a time (x and y never mix):
//
//	at:      N       = v
//	from:    N - A   = d
//	between: 2N-A-B  = 0
//
// This finds places that locate can't, such as when a name has two rules
// that only fix it when combined.
func solve(rules []Rule, target string) (Point, error) {
	x, err := solveAxis(rules, target, func(p Point) int { return p.X })
	if err != nil {
		return Point{}, err
	}
	y, err := solveAxis(rules, target, func(p Point) int { return p.Y })
	if err != nil {
		return Point{}, err
	}
	return Point{x, y}, nil
}

// eq is one linear equation: sum of coef[name]*name = rhs.
type eq struct {
	coef map[string]*big.Rat
	rhs  *big.Rat
}

func (e eq) add(name string, c int64) {
	v, ok := e.coef[name]
	if !ok {
		v = new(big.Rat)
		e.coef[name] = v
	}
	v.Add(v, big.NewRat(c, 1))
	if v.Sign() == 0 {
		delete(e.coef, name)
	}
}

func solveAxis(rules []Rule, target string, axis func(Point) int) (int, error) {
	// Gaussian elimination. pivots[name] is an equation whose leading
	// (alphabetically smallest) name is that name, with coefficient 1.
	pivots := map[string]eq{}
	for _, r := range rules {
		e := eq{coef: map[string]*big.Rat{}, rhs: new(big.Rat)}
		switch r.Kind {
		case "at":
			e.add(r.Name, 1)
			e.rhs.SetInt64(int64(axis(r.P)))
		case "from":
			e.add(r.Name, 1)
			e.add(r.A, -1)
			e.rhs.SetInt64(int64(axis(r.P)))
		case "between":
			e.add(r.Name, 2)
			e.add(r.A, -1)
			e.add(r.B, -1)
		}
		for len(e.coef) > 0 {
			lead := leading(e)
			p, ok := pivots[lead]
			if !ok {
				scale := new(big.Rat).Inv(e.coef[lead])
				for _, v := range e.coef {
					v.Mul(v, scale)
				}
				e.rhs.Mul(e.rhs, scale)
				pivots[lead] = e
				break
			}
			// e -= f * p, which removes lead from e.
			f := new(big.Rat).Set(e.coef[lead])
			for n, v := range p.coef {
				cur, ok := e.coef[n]
				if !ok {
					cur = new(big.Rat)
					e.coef[n] = cur
				}
				cur.Sub(cur, new(big.Rat).Mul(f, v))
				if cur.Sign() == 0 {
					delete(e.coef, n)
				}
			}
			e.rhs.Sub(e.rhs, new(big.Rat).Mul(f, p.rhs))
		}
		if len(e.coef) == 0 && e.rhs.Sign() != 0 {
			return 0, fmt.Errorf("rules contradict each other")
		}
	}

	// Back-substitute from the last pivot to the first; a name is fixed
	// when every other name in its equation is already fixed.
	order := make([]string, 0, len(pivots))
	for n := range pivots {
		order = append(order, n)
	}
	slices.Sort(order)
	val := map[string]*big.Rat{}
	for i := len(order) - 1; i >= 0; i-- {
		n := order[i]
		p := pivots[n]
		v := new(big.Rat).Set(p.rhs)
		fixed := true
		for m, c := range p.coef {
			if m == n {
				continue
			}
			mv, ok := val[m]
			if !ok {
				fixed = false
				break
			}
			v.Sub(v, new(big.Rat).Mul(c, mv))
		}
		if fixed {
			val[n] = v
		}
	}
	v, ok := val[target]
	if !ok {
		return 0, fmt.Errorf("cannot locate %s", target)
	}
	if !v.IsInt() {
		return 0, fmt.Errorf("%s is not on a whole coordinate: %s", target, v)
	}
	return int(v.Num().Int64()), nil
}

func leading(e eq) string {
	lead := ""
	for n := range e.coef {
		if lead == "" || n < lead {
			lead = n
		}
	}
	return lead
}
