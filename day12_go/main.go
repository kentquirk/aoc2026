package main

import (
	"container/heap"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"slices"
	"strings"
)

// The workshop consists of rooms, defined recursively. Each room has a mundane layout (a maze of walls and
// spaces) and a recursive layout (a grid of room names). At level 0 a room is its mundane layout; at level k a
// room is its recursive layout with every cell replaced by the level k-1 expansion of the room it names.
//
// We never build the expanded grid. Instead, for every room at every level we keep:
//   - the viable entrances on each side (open border cells that can reach at least one other entrance), and
//   - the least cost between every reachable pair of those entrances.
//
// Level k is computed from level k-1: build a small graph whose nodes are the entrances of each sub-room, with
// intra-cell edges weighted by the sub-room's level k-1 costs and cross-cell edges (weight 1, one step across
// the border) joining matching entrances of adjacent sub-rooms. Shortest paths between the outer entrances of
// that graph give the level k costs. Entrances that reach nothing are pruned, so they act as walls at the next
// level up.
//
// We enter the workshop (room T at the target level) on any open cell of the leftmost column and must reach any
// cell of the rightmost column, so the answer is the least West->East entrance cost.

const (
	Wall  rune = '#'
	Space rune = '.'
)

// region entrances

type side uint8

const (
	North side = iota
	South
	East
	West
)

var sideNames = [4]string{"N", "S", "E", "W"}

// entrance identifies an entry point of a room at some level: the side it is on, and its offset along that
// side, measured in level-k cells (a column for North/South, a row for East/West).
type entrance struct {
	side side
	off  int64
}

func (e entrance) String() string {
	return fmt.Sprintf("%s%d", sideNames[e.side], e.off)
}

func lessthan(a, b entrance) bool {
	if a.side != b.side {
		return a.side < b.side
	}
	return a.off < b.off
}

// pairKey is an unordered pair of entrances. We always store it with a < b.
type pairKey struct {
	a, b entrance
}

func mkPair(a, b entrance) pairKey {
	if lessthan(b, a) {
		a, b = b, a
	}
	return pairKey{a, b}
}

func (p pairKey) String() string {
	return p.a.String() + "-" + p.b.String()
}

// levelInfo is everything we know about one room at one level of expansion.
type levelInfo struct {
	size  int64             // side length in cells
	ents  [4][]entrance     // viable entrances, per side, sorted by offset
	costs map[pairKey]int64 // least cost between each reachable pair of entrances
}

// setEntrancesFromCosts eliminates entrances leaving only those that appear in at least one reachable pair.
func (li *levelInfo) setEntrancesFromCosts() {
	seen := make(map[entrance]struct{})
	for p := range li.costs {
		seen[p.a] = struct{}{}
		seen[p.b] = struct{}{}
	}
	for s := range li.ents {
		li.ents[s] = nil
	}
	for e := range seen {
		li.ents[e.side] = append(li.ents[e.side], e)
	}
	for s := range li.ents {
		slices.SortFunc(li.ents[s], func(a, b entrance) int {
			return int(a.off - b.off)
		})
	}
}

func (li *levelInfo) numEntrances() int {
	n := 0
	for _, es := range li.ents {
		n += len(es)
	}
	return n
}

// crossCost returns the least cost from any West entrance to any East entrance.
func (li *levelInfo) crossCost() (int64, bool) {
	best := int64(math.MaxInt64)
	for p, c := range li.costs {
		if (p.a.side == East && p.b.side == West) || (p.a.side == West && p.b.side == East) {
			best = min(best, c)
		}
	}
	return best, best != math.MaxInt64
}

// region grid levels

// gridLevel computes the entrances and costs of a literal grid of walls and spaces. It is used for the mundane
// layouts (level 0), and by the tests on fully expanded rooms to check the recursive computation.
func gridLevel(grid [][]rune) levelInfo {
	n, m := len(grid), len(grid[0])
	if n != m {
		log.Fatalf("grid is not square: %dx%d", n, m)
	}
	type borderEnt struct {
		e    entrance
		r, c int
	}
	var bents []borderEnt
	for r := range n {
		for c := range m {
			if grid[r][c] == Wall {
				continue
			}
			if r == 0 {
				bents = append(bents, borderEnt{entrance{North, int64(c)}, r, c})
			}
			if r == n-1 {
				bents = append(bents, borderEnt{entrance{South, int64(c)}, r, c})
			}
			if c == 0 {
				bents = append(bents, borderEnt{entrance{West, int64(r)}, r, c})
			}
			if c == m-1 {
				bents = append(bents, borderEnt{entrance{East, int64(r)}, r, c})
			}
		}
	}

	li := levelInfo{size: int64(n), costs: make(map[pairKey]int64)}
	for i, from := range bents {
		dist := bfs(grid, from.r, from.c)
		for _, to := range bents[i+1:] {
			if d := dist[to.r*m+to.c]; d >= 0 {
				li.costs[mkPair(from.e, to.e)] = int64(d)
			}
		}
	}
	li.setEntrancesFromCosts()
	return li
}

// bfs gives us the data for use in Djikstra's algorithm for breadth-first search.
// It returns the step distance from (r, c) to every cell of the grid (indexed r*width+c), or -1 if unreachable.
func bfs(grid [][]rune, r, c int) []int {
	n, m := len(grid), len(grid[0])
	dist := make([]int, n*m)
	for i := range dist {
		dist[i] = -1
	}
	dist[r*m+c] = 0
	queue := []int{r*m + c}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		cr, cc := cur/m, cur%m
		for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			nr, nc := cr+d[0], cc+d[1]
			if nr < 0 || nr >= n || nc < 0 || nc >= m || grid[nr][nc] == Wall {
				continue
			}
			if next := nr*m + nc; dist[next] < 0 {
				dist[next] = dist[cur] + 1
				queue = append(queue, next)
			}
		}
	}
	return dist
}

// region weighted graph

type edge struct {
	to     int
	weight int64
}

type graphAdj [][]edge

func (g *graphAdj) addNode() int {
	*g = append(*g, nil)
	return len(*g) - 1
}

func (g graphAdj) link(a, b int, w int64) {
	g[a] = append(g[a], edge{b, w})
	g[b] = append(g[b], edge{a, w})
}

// A basic priority queue for Dijkstra's algorithm.
type pqItem struct {
	node     int
	distance int64
}

type pq []pqItem

func (q pq) Len() int           { return len(q) }
func (q pq) Less(i, j int) bool { return q[i].distance < q[j].distance }
func (q pq) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *pq) Push(x any)        { *q = append(*q, x.(pqItem)) }
func (q *pq) Pop() any {
	old := *q
	it := old[len(old)-1]
	*q = old[:len(old)-1]
	return it
}

// dijkstra returns the least cost from src to every node; unreachable nodes get math.MaxInt64.
func dijkstra(g graphAdj, src int) []int64 {
	dist := make([]int64, len(g))
	for i := range dist {
		dist[i] = math.MaxInt64
	}
	dist[src] = 0
	q := &pq{{src, 0}}
	for q.Len() > 0 {
		cur := heap.Pop(q).(pqItem)
		if cur.distance > dist[cur.node] {
			continue
		}
		for _, e := range g[cur.node] {
			if nd := cur.distance + e.weight; nd < dist[e.to] {
				dist[e.to] = nd
				heap.Push(q, pqItem{e.to, nd})
			}
		}
	}
	return dist
}

// region room

type room struct {
	name      rune
	recursive [][]rune
	mundane   [][]rune
	levels    []levelInfo // levels[k] is this room expanded k times
}

func (rm *room) String() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "Room '%c'\n", rm.name)
	for k, li := range rm.levels {
		fmt.Fprintf(&sb, "  level %d: %d entrances, %d pairs\n", k, li.numEntrances(), len(li.costs))
		keys := make([]pairKey, 0, len(li.costs))
		for p := range li.costs {
			keys = append(keys, p)
		}
		slices.SortFunc(keys, func(a, b pairKey) int { return strings.Compare(a.String(), b.String()) })
		for _, p := range keys {
			fmt.Fprintf(&sb, "    %s: %d\n", p, li.costs[p])
		}
	}
	return sb.String()
}

// region workshop

type workshop struct {
	order []rune // room names in input order
	rooms map[rune]*room
}

// buildLevel computes room rm at level k (k >= 1) from level k-1 results.
func (wk *workshop) buildLevel(rm *room, k int) levelInfo {
	rows, cols := len(rm.recursive), len(rm.recursive[0])
	if rows != cols {
		log.Fatalf("room %c recursive layout is not square: %dx%d", rm.name, rows, cols)
	}

	type cellNodes struct {
		li  *levelInfo
		ids map[entrance]int // the graph node for each of this cell's entrances
	}
	cells := make([][]cellNodes, rows)
	var g graphAdj
	var sub int64 // side length of the sub-rooms at level k-1

	// one node per viable entrance of each sub-room, with edges weighted by the sub-room's own costs
	for r := range rows {
		cells[r] = make([]cellNodes, cols)
		for c := range cols {
			x, ok := wk.rooms[rm.recursive[r][c]]
			if !ok {
				continue // not a room: a wall
			}
			li := &x.levels[k-1]
			if sub != 0 && li.size != sub {
				log.Fatalf("room %c: sub-rooms at level %d have different sizes", rm.name, k-1)
			}
			sub = li.size
			ids := make(map[entrance]int, li.numEntrances())
			for _, es := range li.ents {
				for _, e := range es {
					ids[e] = g.addNode()
				}
			}
			for p, w := range li.costs {
				g.link(ids[p.a], ids[p.b], w)
			}
			cells[r][c] = cellNodes{li, ids}
		}
	}

	// matching entrances of adjacent sub-rooms are one step apart
	linkSides := func(a cellNodes, as side, b cellNodes, bs side) {
		ea, eb := a.li.ents[as], b.li.ents[bs]
		for i, j := 0, 0; i < len(ea) && j < len(eb); {
			switch {
			case ea[i].off < eb[j].off:
				i++
			case ea[i].off > eb[j].off:
				j++
			default:
				g.link(a.ids[ea[i]], b.ids[eb[j]], 1)
				i++
				j++
			}
		}
	}
	for r := range rows {
		for c := range cols {
			a := cells[r][c]
			if a.li == nil {
				continue
			}
			if c+1 < cols && cells[r][c+1].li != nil {
				linkSides(a, East, cells[r][c+1], West)
			}
			if r+1 < rows && cells[r+1][c].li != nil {
				linkSides(a, South, cells[r+1][c], North)
			}
		}
	}

	// the outward-facing entrances of the border sub-rooms are this room's entrances
	type outer struct {
		e  entrance
		id int
	}
	var outers []outer
	addOuter := func(a cellNodes, s side, base int64) {
		for _, e := range a.li.ents[s] {
			outers = append(outers, outer{entrance{s, base + e.off}, a.ids[e]})
		}
	}
	for r := range rows {
		for c := range cols {
			a := cells[r][c]
			if a.li == nil {
				continue
			}
			if r == 0 {
				addOuter(a, North, int64(c)*sub)
			}
			if r == rows-1 {
				addOuter(a, South, int64(c)*sub)
			}
			if c == 0 {
				addOuter(a, West, int64(r)*sub)
			}
			if c == cols-1 {
				addOuter(a, East, int64(r)*sub)
			}
		}
	}

	li := levelInfo{size: sub * int64(rows), costs: make(map[pairKey]int64)}
	for i, from := range outers {
		dist := dijkstra(g, from.id)
		for _, to := range outers[i+1:] {
			if d := dist[to.id]; d != math.MaxInt64 {
				li.costs[mkPair(from.e, to.e)] = d
			}
		}
	}
	li.setEntrancesFromCosts()
	return li
}

// build computes levels 0 through depth for every room.
func (wk *workshop) build(depth int) {
	for _, name := range wk.order {
		rm := wk.rooms[name]
		rm.levels = []levelInfo{gridLevel(rm.mundane)}
	}
	for k := 1; k <= depth; k++ {
		// compute everything for level k before storing any of it
		next := make(map[rune]levelInfo, len(wk.rooms))
		for _, name := range wk.order {
			next[name] = wk.buildLevel(wk.rooms[name], k)
		}
		for _, name := range wk.order {
			rm := wk.rooms[name]
			rm.levels = append(rm.levels, next[name])
		}
	}
}

// region parse

func parseMap(section string) [][]rune {
	var layout [][]rune
	for _, line := range strings.Split(section, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			layout = append(layout, []rune(line))
		}
	}
	return layout
}

func parse(filename string) *workshop {
	f, err := os.Open(fmt.Sprintf("./data/%s.txt", filename))
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}

	// split the input on "Room" and discard the first (empty) piece; each section then splits on blank lines
	// into the room's quoted name, its recursive layout, and its mundane layout
	wk := &workshop{rooms: make(map[rune]*room)}
	for _, section := range strings.Split(string(b), "Room")[1:] {
		parts := strings.Split(section, "\n\n")
		if len(parts) < 3 {
			continue
		}
		name := rune(strings.TrimSpace(parts[0])[1]) // skip the opening quote
		rm := &room{name: name, recursive: parseMap(parts[1]), mundane: parseMap(parts[2])}
		wk.order = append(wk.order, name)
		wk.rooms[name] = rm
	}
	return wk
}

func part1(wk *workshop, depth int) int64 {
	const startingRoom rune = 'T'
	wk.build(depth)

	top, ok := wk.rooms[startingRoom]
	if !ok {
		log.Fatalf("no room %c", startingRoom)
	}
	var answer int64 = -1
	for k, li := range top.levels {
		total, most := 0, 0
		for _, name := range wk.order {
			n := wk.rooms[name].levels[k].numEntrances()
			total += n
			most = max(most, n)
		}
		if cost, ok := li.crossCost(); ok {
			answer = cost
		}
		fmt.Printf("level %d: size %d, entrances: %d total, %d max per room; %c west->east: %d\n",
			k, li.size, total, most, startingRoom, answer)
	}
	return answer
}

// region main

func main() {
	depth := 9
	args := os.Args[1:]
	filename := "sample"
	if len(args) > 0 {
		switch args[0] {
		case "-s":
			filename = "sample"
		case "-i":
			filename = "input"
		default:
			filename = args[0]
		}
	}

	wk := parse(filename)
	fmt.Println(part1(wk, depth))

}
