package main

import (
	"container/heap"
	"log"
	"math/big"
	"strings"
)

// broadcastProduct multiplies the broadcast-mode answers of every region.
func broadcastProduct(input string) *big.Int {
	total := big.NewInt(1)
	for _, region := range strings.Split(strings.TrimSpace(input), "\n\n") {
		total.Mul(total, big.NewInt(int64(fewestBroadcasts(region))))
	}
	return total
}

// room is one walled-off piece of a region holding exactly one robot.
type room struct {
	step    [][4]int // step[tile][dir] = tile after that instruction
	toHome  []int    // walking distance from each tile to the shelters
	robot   int
	shelter []bool
}

// fewestBroadcasts finds the fewest instructions, all sent to every robot
// at once, that leave every robot on a shelter. Each robot has its own
// room, so the state is just where each robot stands. A* search; the guess
// is the farthest any robot still has to walk, which never overestimates.
func fewestBroadcasts(region string) int {
	grid := strings.Split(region, "\n")
	open := func(r, c int) bool {
		return r >= 0 && r < len(grid) && c >= 0 && c < len(grid[r]) && grid[r][c] != '#'
	}
	seen := map[[2]int]bool{}
	var rooms []room
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for r, line := range grid {
		for c := range line {
			if !open(r, c) || seen[[2]int{r, c}] {
				continue
			}
			// Collect the room's tiles.
			id := map[[2]int]int{}
			var tiles [][2]int
			queue := [][2]int{{r, c}}
			seen[[2]int{r, c}] = true
			for len(queue) > 0 {
				p := queue[0]
				queue = queue[1:]
				id[p] = len(tiles)
				tiles = append(tiles, p)
				for _, d := range dirs {
					q := [2]int{p[0] + d[0], p[1] + d[1]}
					if open(q[0], q[1]) && !seen[q] {
						seen[q] = true
						queue = append(queue, q)
					}
				}
			}
			rm := room{step: make([][4]int, len(tiles)), shelter: make([]bool, len(tiles)), robot: -1}
			robots := 0
			for i, p := range tiles {
				for k, d := range dirs {
					rm.step[i][k] = i
					if j, ok := id[[2]int{p[0] + d[0], p[1] + d[1]}]; ok {
						rm.step[i][k] = j
					}
				}
				switch grid[p[0]][p[1]] {
				case '@':
					rm.robot = i
					robots++
				case 'S':
					rm.shelter[i] = true
				}
			}
			if robots > 1 {
				log.Fatal("broadcast mode: room with more than one robot not supported")
			}
			if robots == 0 {
				continue
			}
			// Distance to the nearest shelter, from every tile.
			rm.toHome = make([]int, len(tiles))
			for i := range rm.toHome {
				rm.toHome[i] = -1
			}
			var bfs []int
			for i := range tiles {
				if rm.shelter[i] {
					rm.toHome[i] = 0
					bfs = append(bfs, i)
				}
			}
			for len(bfs) > 0 {
				x := bfs[0]
				bfs = bfs[1:]
				for k := range 4 {
					if y := rm.step[x][k]; rm.toHome[y] < 0 {
						rm.toHome[y] = rm.toHome[x] + 1
						bfs = append(bfs, y)
					}
				}
			}
			if rm.toHome[rm.robot] < 0 {
				return -1
			}
			rooms = append(rooms, rm)
		}
	}

	// A state packs every robot's tile into one number (mixed radix).
	radix := make([]uint64, len(rooms))
	size := uint64(1)
	for i, rm := range rooms {
		radix[i] = size
		if size > (1<<63)/uint64(len(rm.step)) {
			log.Fatal("too many states to pack into 64 bits")
		}
		size *= uint64(len(rm.step))
	}
	pack := func(pos []int) uint64 {
		var k uint64
		for i, p := range pos {
			k += uint64(p) * radix[i]
		}
		return k
	}
	unpack := func(k uint64, pos []int) {
		for i := range rooms {
			n := uint64(len(rooms[i].step))
			pos[i] = int(k % n)
			k /= n
		}
	}
	guess := func(pos []int) int {
		h := 0
		for i, p := range pos {
			h = max(h, rooms[i].toHome[p])
		}
		return h
	}

	pos := make([]int, len(rooms))
	for i, rm := range rooms {
		pos[i] = rm.robot
	}
	start := pack(pos)
	best := map[uint64]int{start: 0}
	pq := &stateQueue{{start, 0, guess(pos)}}
	next := make([]int, len(rooms))
	for pq.Len() > 0 {
		s := heap.Pop(pq).(state)
		if s.g > best[s.key] {
			continue
		}
		unpack(s.key, pos)
		if guess(pos) == 0 {
			return s.g
		}
		for k := range 4 {
			for i, p := range pos {
				next[i] = rooms[i].step[p][k]
			}
			nk := pack(next)
			if old, ok := best[nk]; ok && old <= s.g+1 {
				continue
			}
			best[nk] = s.g + 1
			heap.Push(pq, state{nk, s.g + 1, s.g + 1 + guess(next)})
		}
	}
	return -1
}

type state struct {
	key  uint64
	g, f int
}

type stateQueue []state

func (q stateQueue) Len() int { return len(q) }
func (q stateQueue) Less(i, j int) bool {
	if q[i].f != q[j].f {
		return q[i].f < q[j].f
	}
	return q[i].g > q[j].g // deeper first on ties
}
func (q stateQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *stateQueue) Push(x any)   { *q = append(*q, x.(state)) }
func (q *stateQueue) Pop() any {
	old := *q
	s := old[len(old)-1]
	*q = old[:len(old)-1]
	return s
}
