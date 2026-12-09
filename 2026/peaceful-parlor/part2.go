package main

import "fmt"

// loopState is a partly solved board for part 2. Instead of tile shapes it
// tracks the links between neighbouring tiles: each link is unknown, on or
// off. Every open tile needs exactly two links on, and the links that are on
// must make one single loop.
type loopState struct {
	link  []int8  // per link: unknown, on or off
	end   []int32 // for a tile at the end of a chain: the other end of that chain
	onCnt int     // links switched on so far
}

const (
	unknown int8 = iota
	on
	off
)

type board struct {
	h, w    int
	open    []bool   // per tile: not '#'
	tileLnk [][4]int // per tile, per direction: link id or -1
	lnkTile [][2]int // per link: its two tiles
	nOpen   int
}

// fullLoop solves part 2 and returns the fully repaired grid.
func fullLoop(grid []string) ([]string, error) {
	b := &board{h: len(grid), w: len(grid[0])}
	n := b.h * b.w
	b.open = make([]bool, n)
	b.tileLnk = make([][4]int, n)
	for i := range n {
		b.open[i] = grid[i/b.w][i%b.w] != '#'
		b.tileLnk[i] = [4]int{-1, -1, -1, -1}
		if b.open[i] {
			b.nOpen++
		}
	}
	for r := range b.h {
		for c := range b.w {
			i := r*b.w + c
			for _, d := range []int{right, down} {
				r2, c2 := r+dr[d], c+dc[d]
				if r2 >= b.h || c2 >= b.w {
					continue
				}
				j := r2*b.w + c2
				if !b.open[i] || !b.open[j] {
					continue
				}
				id := len(b.lnkTile)
				b.lnkTile = append(b.lnkTile, [2]int{i, j})
				b.tileLnk[i][d] = id
				b.tileLnk[j][(d+2)%4] = id
			}
		}
	}

	s := &loopState{link: make([]int8, len(b.lnkTile)), end: make([]int32, n)}
	for i := range s.end {
		s.end[i] = int32(i)
	}
	var queue []int
	ok := true
	// Tiles that are already traces fix their four links.
	for i := range n {
		ch := grid[i/b.w][i%b.w]
		for _, sh := range shapes {
			if sh.ch != ch {
				continue
			}
			for d := range 4 {
				id := b.tileLnk[i][d]
				wantOn := sh.dirs&(1<<d) != 0
				if id < 0 {
					if wantOn {
						ok = false
					}
					continue
				}
				if wantOn {
					ok = ok && b.setOn(s, id, &queue)
				} else {
					ok = ok && b.set(s, id, off, &queue)
				}
			}
		}
	}
	for i := range n {
		if b.open[i] {
			queue = append(queue, i)
		}
	}
	if !ok || !b.propagate(s, queue) {
		return nil, fmt.Errorf("the given traces already contradict each other")
	}
	sol := b.search(s)
	if sol == nil {
		return nil, fmt.Errorf("no single loop fits")
	}

	out := make([]string, b.h)
	for r := range b.h {
		row := []byte(grid[r])
		for c := range b.w {
			i := r*b.w + c
			if !b.open[i] {
				continue
			}
			var dirs uint8
			for d := range 4 {
				if id := b.tileLnk[i][d]; id >= 0 && sol.link[id] == on {
					dirs |= 1 << d
				}
			}
			for _, sh := range shapes {
				if sh.dirs == dirs {
					row[c] = sh.ch
				}
			}
		}
		out[r] = string(row)
	}
	return out, nil
}

// set marks a link on or off, or reports a clash with what it already is.
func (b *board) set(s *loopState, id int, v int8, queue *[]int) bool {
	if s.link[id] == v {
		return true
	}
	if s.link[id] != unknown {
		return false
	}
	if v == on {
		return b.setOn(s, id, queue)
	}
	s.link[id] = off
	*queue = append(*queue, b.lnkTile[id][0], b.lnkTile[id][1])
	return true
}

// setOn switches a link on, joining two chains into one. Closing a chain into
// a loop is only allowed if that loop is the last link of the whole board.
func (b *board) setOn(s *loopState, id int, queue *[]int) bool {
	if s.link[id] == on {
		return true
	}
	if s.link[id] == off {
		return false
	}
	t1, t2 := b.lnkTile[id][0], b.lnkTile[id][1]
	e1, e2 := s.end[t1], s.end[t2]
	if int(e1) == t2 && s.onCnt+1 != b.nOpen {
		return false // would close a loop too small to hold every tile
	}
	s.link[id] = on
	s.onCnt++
	s.end[e1], s.end[e2] = e2, e1
	*queue = append(*queue, t1, t2)
	// If the two new chain ends sit next to each other, linking them would
	// close a small loop, so that link must be off (unless it is the last one).
	if s.onCnt+1 != b.nOpen {
		for d := range 4 {
			if lid := b.tileLnk[e1][d]; lid >= 0 && s.link[lid] == unknown {
				o := b.lnkTile[lid][0] + b.lnkTile[lid][1] - int(e1)
				if o == int(e2) && !b.set(s, lid, off, queue) {
					return false
				}
			}
		}
	}
	return true
}

// propagate applies "every tile has exactly two links on" until nothing
// more follows. It returns false on a contradiction.
func (b *board) propagate(s *loopState, queue []int) bool {
	for len(queue) > 0 {
		t := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		nOn, nUnk := 0, 0
		for d := range 4 {
			if id := b.tileLnk[t][d]; id >= 0 {
				switch s.link[id] {
				case on:
					nOn++
				case unknown:
					nUnk++
				}
			}
		}
		if nOn > 2 || nOn+nUnk < 2 {
			return false
		}
		if nUnk == 0 {
			continue
		}
		v := unknown
		if nOn == 2 {
			v = off
		} else if nOn+nUnk == 2 {
			v = on
		}
		if v == unknown {
			continue
		}
		for d := range 4 {
			if id := b.tileLnk[t][d]; id >= 0 && s.link[id] == unknown {
				if !b.set(s, id, v, &queue) {
					return false
				}
			}
		}
	}
	return true
}

func (s *loopState) clone() *loopState {
	return &loopState{
		link:  append([]int8(nil), s.link...),
		end:   append([]int32(nil), s.end...),
		onCnt: s.onCnt,
	}
}

// search guesses when the rules get stuck: it picks a chain end with the
// fewest choices and tries each link out of it.
func (b *board) search(s *loopState) *loopState {
	if s.onCnt == b.nOpen {
		return s
	}
	best, bestUnk := -1, 5
	for t := range b.open {
		if !b.open[t] {
			continue
		}
		nOn, nUnk := 0, 0
		for d := range 4 {
			if id := b.tileLnk[t][d]; id >= 0 {
				switch s.link[id] {
				case on:
					nOn++
				case unknown:
					nUnk++
				}
			}
		}
		if nOn < 2 && nUnk > 0 && nUnk < bestUnk {
			best, bestUnk = t, nUnk
			if nUnk == 2 && nOn == 1 {
				break
			}
		}
	}
	if best < 0 {
		return nil
	}
	for d := range 4 {
		id := b.tileLnk[best][d]
		if id < 0 || s.link[id] != unknown {
			continue
		}
		next := s.clone()
		var queue []int
		if b.setOn(next, id, &queue) && b.propagate(next, queue) {
			if sol := b.search(next); sol != nil {
				return sol
			}
		}
	}
	return nil
}
