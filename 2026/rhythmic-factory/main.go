package main

import (
	"fmt"
	"io"
	"log"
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
	fmt.Println("part 1:", reachableSum(buttons, 3))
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
func reachableSum(buttons []Button, presses int) int {
	// TODO: your turn!
	return 0
}
