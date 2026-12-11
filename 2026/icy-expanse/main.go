package main

import (
	"container/heap"
	"fmt"
	"io"
	"log"
	"math/big"
	"os"
	"sort"
	"strings"
)

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("part 1:", product(string(data)))
	fmt.Println("part 2:", broadcastProduct(string(data)))
}

// product multiplies the fewest instructions of every region together.
func product(input string) *big.Int {
	total := big.NewInt(1)
	for _, region := range strings.Split(strings.TrimSpace(input), "\n\n") {
		total.Mul(total, big.NewInt(int64(fewestMoves(region))))
	}
	return total
}

// fewestMoves solves one region (-1 if it can't be done). Robots in different rooms (connected
// pieces of path) can't meet, so each room is solved on its own.
func fewestMoves(region string) int {
	grid := strings.Split(region, "\n")
	id := map[[2]int]int{} // open tile -> number
	var robots, shelters []int
	var cells [][2]int
	for r, line := range grid {
		for c, ch := range line {
			if ch == '#' {
				continue
			}
			id[[2]int{r, c}] = len(cells)
			cells = append(cells, [2]int{r, c})
			switch ch {
			case '@':
				robots = append(robots, len(cells)-1)
			case 'S':
				shelters = append(shelters, len(cells)-1)
			}
		}
	}
	nbrs := make([][]int, len(cells))
	for i, p := range cells {
		for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			if j, ok := id[[2]int{p[0] + d[0], p[1] + d[1]}]; ok {
				nbrs[i] = append(nbrs[i], j)
			}
		}
	}

	// Split into rooms.
	room := make([]int, len(cells))
	for i := range room {
		room[i] = -1
	}
	rooms := 0
	for i := range cells {
		if room[i] >= 0 {
			continue
		}
		room[i] = rooms
		queue := []int{i}
		for len(queue) > 0 {
			x := queue[0]
			queue = queue[1:]
			for _, y := range nbrs[x] {
				if room[y] < 0 {
					room[y] = rooms
					queue = append(queue, y)
				}
			}
		}
		rooms++
	}

	sum := 0
	for k := range rooms {
		var rs, ss []int
		for _, x := range robots {
			if room[x] == k {
				rs = append(rs, x)
			}
		}
		for _, x := range shelters {
			if room[x] == k {
				ss = append(ss, x)
			}
		}
		if len(rs) > 0 {
			moves := solveRoom(nbrs, rs, ss)
			if moves < 0 {
				return -1
			}
			sum += moves
		}
	}
	return sum
}

// bfs gives the walking distance from start to every tile (-1 = unreachable).
func bfs(nbrs [][]int, start int) []int {
	dist := make([]int, len(nbrs))
	for i := range dist {
		dist[i] = -1
	}
	dist[start] = 0
	queue := []int{start}
	for len(queue) > 0 {
		x := queue[0]
		queue = queue[1:]
		for _, y := range nbrs[x] {
			if dist[y] < 0 {
				dist[y] = dist[x] + 1
				queue = append(queue, y)
			}
		}
	}
	return dist
}

const inf = 1 << 60

// solveRoom finds the fewest moves for the robots in one room, with robots
// blocking each other. It is an A* search over where all robots stand; the
// guess for the moves still needed is the best robot→shelter matching when
// robots could walk through each other, which never overestimates.
func solveRoom(nbrs [][]int, robots, shelters []int) int {
	distTo := make([][]int, len(shelters)) // distTo[s][tile]
	for s, x := range shelters {
		distTo[s] = bfs(nbrs, x)
	}
	n, m := len(robots), len(shelters)
	if n > m {
		return -1 // can't be done
	}

	// estimate: best matching of robots (at pos) to distinct shelters.
	memo := map[string]int{}
	estimate := func(pos []int) int {
		// dp[mask] = cheapest way to put the first popcount(mask) robots
		// on the shelters in mask.
		dp := make([]int, 1<<m)
		for i := range dp {
			dp[i] = inf
		}
		dp[0] = 0
		best := inf
		for mask := range 1 << m {
			if dp[mask] == inf {
				continue
			}
			i := popcount(mask)
			if i == n {
				best = min(best, dp[mask])
				continue
			}
			for s := range m {
				if mask&(1<<s) == 0 && distTo[s][pos[i]] >= 0 {
					nm := mask | 1<<s
					dp[nm] = min(dp[nm], dp[mask]+distTo[s][pos[i]])
				}
			}
		}
		return best
	}

	if n == 1 {
		if h := estimate(robots); h < inf {
			return h
		}
		return -1
	}

	start := append([]int(nil), robots...)
	sort.Ints(start)
	g := map[string]int{key(start): 0}
	pq := &queue{}
	heap.Push(pq, item{pos: start, g: 0, f: estimate(start)})
	for pq.Len() > 0 {
		it := heap.Pop(pq).(item)
		k := key(it.pos)
		if it.g > g[k] {
			continue
		}
		h, ok := memo[k]
		if !ok {
			h = estimate(it.pos)
			memo[k] = h
		}
		if h == 0 {
			return it.g
		}
		taken := map[int]bool{}
		for _, x := range it.pos {
			taken[x] = true
		}
		for i, x := range it.pos {
			for _, y := range nbrs[x] {
				if taken[y] {
					continue
				}
				next := append([]int(nil), it.pos...)
				next[i] = y
				sort.Ints(next)
				nk := key(next)
				ng := it.g + 1
				if old, seen := g[nk]; seen && old <= ng {
					continue
				}
				g[nk] = ng
				nh, ok := memo[nk]
				if !ok {
					nh = estimate(next)
					memo[nk] = nh
				}
				if nh < inf {
					heap.Push(pq, item{pos: next, g: ng, f: ng + nh})
				}
			}
		}
	}
	return -1 // no way to shelter every robot
}

func popcount(x int) int {
	c := 0
	for ; x > 0; x &= x - 1 {
		c++
	}
	return c
}

func key(pos []int) string {
	return fmt.Sprint(pos)
}

type item struct {
	pos  []int
	g, f int
}

type queue []item

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].f < q[j].f }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(x any)        { *q = append(*q, x.(item)) }
func (q *queue) Pop() any {
	old := *q
	it := old[len(old)-1]
	*q = old[:len(old)-1]
	return it
}
