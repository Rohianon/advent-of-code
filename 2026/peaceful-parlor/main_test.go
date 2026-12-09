package main

import (
	"strings"
	"testing"
)

var examples = []struct {
	name, in, want string
	time           int
}{
	{"small", `
...#..
......
F...F.
L..7..
......
...#..
`, `
F-7#F7
L.....
F..JF.
L..7..
F.....
L-J#LJ
`, 290521},
	{"tiny", `
F-7
|#|
L-J
`, `
F-7
|#|
L-J
`, 50104},
	{"large", `
..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........
`, `
F7F-.....7
|||F..|L..
..||FJL-..
...LJF-..J
L..7#L..-7
F..JF-.F7|
|F7#L..|||
|||F...JLJ
||||..---7
LJLJL----J
`, 1853455},
}

func TestDeduce(t *testing.T) {
	for _, ex := range examples {
		t.Run(ex.name, func(t *testing.T) {
			grid, err := parseGrid(strings.NewReader(ex.in))
			if err != nil {
				t.Fatal(err)
			}
			got := deduce(grid)
			want, _ := parseGrid(strings.NewReader(ex.want))
			if strings.Join(got, "\n") != strings.Join(want, "\n") {
				t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
			if tm := printTime(got); tm != ex.time {
				t.Errorf("printTime = %d, want %d", tm, ex.time)
			}
		})
	}
}

func TestFullLoop(t *testing.T) {
	cases := []struct {
		name, in, want string
		time           int
	}{
		{"small", examples[0].in, `
F-7#F7
L7|FJ|
FJLJFJ
L7F7L7
FJ|L7|
L-J#LJ
`, 662985},
		{"large", examples[2].in, `
F7F-7F7F-7
|||FJ||L7|
||||FJL-J|
|LJLJF---J
L--7#L---7
F--JF-7F7|
|F7#L7||||
|||F7|LJLJ
|||||L---7
LJLJL----J
`, 2663193},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			grid, _ := parseGrid(strings.NewReader(tc.in))
			got, err := fullLoop(grid)
			if err != nil {
				t.Fatal(err)
			}
			want, _ := parseGrid(strings.NewReader(tc.want))
			if strings.Join(got, "\n") != strings.Join(want, "\n") {
				t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
			if tm := printTime(got); tm != tc.time {
				t.Errorf("printTime = %d, want %d", tm, tc.time)
			}
		})
	}
}
