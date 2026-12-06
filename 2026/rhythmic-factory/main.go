package main

import (
	"fmt"
	"io"
	"log"
	"math/big"
	"os"
	"regexp"
	"strings"
)

// Button is one microwave button.
//
//	Kind "append":  [A]     A is the digits to append
//	Kind "mul":     [*A]
//	Kind "div":     [/A]
//	Kind "replace": [A->B]
//	Kind "oct":     [oct]
//	Kind "bksp":    [bksp]
type Button struct {
	Kind string
	A, B string
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatalf("read input: %v", err)
	}
	buttons := parseButtons(string(data))
	fmt.Println("part 1:", reachableSum(buttons, 3, 0))
	fmt.Println("part 2:", reachableSum(buttons, -1, 4))
}

var buttonRe = regexp.MustCompile(`\[([^\]]*)\]`)

// parseButtons turns "[9] [*9] [/2] [1->9] [oct] [bksp]" into Buttons.
func parseButtons(s string) []Button {
	var buttons []Button
	for _, m := range buttonRe.FindAllStringSubmatch(s, -1) {
		text := m[1]
		switch {
		case text == "oct":
			buttons = append(buttons, Button{Kind: "oct"})
		case text == "bksp":
			buttons = append(buttons, Button{Kind: "bksp"})
		case strings.HasPrefix(text, "*"):
			buttons = append(buttons, Button{Kind: "mul", A: text[1:]})
		case strings.HasPrefix(text, "/"):
			buttons = append(buttons, Button{Kind: "div", A: text[1:]})
		case strings.Contains(text, "->"):
			a, b, _ := strings.Cut(text, "->")
			buttons = append(buttons, Button{Kind: "replace", A: a, B: b})
		default:
			buttons = append(buttons, Button{Kind: "append", A: text})
		}
	}
	return buttons
}

// reachableSum returns the sum of every distinct number the screen can
// show after at most `presses` button presses, starting from 0.
// presses < 0 means any number of presses (keep going until nothing new).
// maxDigits > 0 caps the screen: a press that would show more digits
// does nothing. maxDigits == 0 means no cap.
//
// Numbers can get huge (appending digits three times), so the screen is
// kept as a decimal string and big.Int is used for math.
func reachableSum(buttons []Button, presses, maxDigits int) *big.Int {
	seen := map[string]bool{"0": true}
	frontier := []string{"0"}
	for round := 0; len(frontier) > 0 && (presses < 0 || round < presses); round++ {
		var next []string
		for _, screen := range frontier {
			for _, b := range buttons {
				v := press(screen, b)
				if maxDigits > 0 && len(v) > maxDigits {
					continue // too long: the button does nothing
				}
				if !seen[v] {
					seen[v] = true
					next = append(next, v)
				}
			}
		}
		frontier = next
	}

	sum := new(big.Int)
	for v := range seen {
		sum.Add(sum, toBig(v))
	}
	return sum
}

// press returns what the screen shows after pressing b.
func press(screen string, b Button) string {
	switch b.Kind {
	case "append":
		if screen == "0" {
			return normalize(b.A)
		}
		return normalize(screen + b.A)
	case "mul":
		return new(big.Int).Mul(toBig(screen), toBig(b.A)).String()
	case "div":
		return new(big.Int).Quo(toBig(screen), toBig(b.A)).String()
	case "replace":
		return normalize(strings.ReplaceAll(screen, b.A, b.B))
	case "oct":
		return toBig(screen).Text(8)
	case "bksp":
		if len(screen) <= 1 {
			return "0"
		}
		return screen[:len(screen)-1]
	}
	panic("unknown button kind " + b.Kind)
}

// normalize drops leading zeros so the same number is always the same string.
func normalize(s string) string {
	s = strings.TrimLeft(s, "0")
	if s == "" {
		return "0"
	}
	return s
}

func toBig(s string) *big.Int {
	n, ok := new(big.Int).SetString(s, 10)
	if !ok {
		panic("not a number: " + s)
	}
	return n
}
