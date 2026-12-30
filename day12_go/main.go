package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/dominikbraun/graph"
)

// The workshop consists of rooms, defined recursively.
// We can model rooms as a graph where each cell is a node and the edges represent possible moves between them;
// each edge is weighted by the move cost to traverse it.

// Mundane rooms are the base level rooms that contain walls and open spaces; all edge costs in mundane rooms are
// either 1 or infinity (if blocked by a wall). Each mundane room has an entrance at the center of every border.

// Recursive rooms are composed of mundane rooms arranged in a larger structure. We can calculate the move costs
// between entrances of recursive rooms based on the move costs of the underlying mundane rooms.

// The puzzle asks us to find the least cost path between the left entrance of an nth-level
// recursive room (which could be anywhere along the left border) and the right entrance of the same
// room. For recursive rooms, our graphs need zero-cost edges connecting the entrances of the underlying rooms
// -- calculating the costs between these entry nodes allows us to collapse the recursive structure into the next
// layer's graph as costs between its entrances.

// We're going to use github.com/dominikbraun/graph to represent the rooms as graphs and find the least cost paths between entrances.

// region Types
type direction byte

const (
	up direction = 'u'
	dn direction = 'd'
	lt direction = 'l'
	rt direction = 'r'
)

type entry byte

const (
	Top    entry = 1
	Bottom entry = 2
	Left   entry = 4
	Right  entry = 8
)

const (
	TopLeft     entry = Top | Left
	TopRight    entry = Top | Right
	BottomLeft  entry = Bottom | Left
	BottomRight entry = Bottom | Right
	TopBottom   entry = Top | Bottom
	LeftRight   entry = Left | Right
)

func (d direction) String() string {
	return string(d)
}

var directionDeltas = map[direction]point{
	up: {r: -1, c: 0},
	dn: {r: 1, c: 0},
	lt: {r: 0, c: -1},
	rt: {r: 0, c: 1},
}

const (
	North string = "North"
	South string = "South"
	East  string = "East"
	West  string = "West"
	NE    string = "NorthEast"
	NW    string = "NorthWest"
	SE    string = "SouthEast"
	SW    string = "SouthWest"
	NS    string = "NorthSouth"
	EW    string = "EastWest"
)

type vertex struct {
	name string
	pos  point
}

func vertexID(v vertex) string {
	return v.name
}

const (
	Wall  rune = '#'
	Space rune = '.'
)

const maxDepth = 8

// region room
type room struct {
	name           rune
	recursive      [][]rune
	mundane        [][]rune
	gmundane       graph.Graph[string, vertex]
	mundaneCosts   map[string]int
	grecursive     []graph.Graph[string, vertex]
	recursiveCosts []map[string]int
}

func newRoom(name rune) *room {
	r := &room{
		name:           name,
		mundaneCosts:   make(map[string]int),
		recursiveCosts: make([]map[string]int, maxDepth),
		grecursive:     make([]graph.Graph[string, vertex], maxDepth),
	}
	for i := range maxDepth {
		r.recursiveCosts[i] = make(map[string]int)
		r.grecursive[i] = graph.New(vertexID)
	}
	return r
}

func (rm *room) String() string {
	pretty := map[rune]string{
		Wall:  "\x1b[33m\u2588\x1b[0m",
		Space: " ",
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("\nRoom '%c'\n", rm.name))
	for _, row := range rm.recursive {
		for _, col := range row {
			sb.WriteRune(col)
		}
		sb.WriteByte('\n')
	}
	sb.WriteByte('\n')
	for _, row := range rm.mundane {
		for _, col := range row {
			sb.WriteString(pretty[col])
		}
		sb.WriteByte('\n')
	}
	sb.WriteString("Mundane Costs:\n")
	for k, v := range rm.mundaneCosts {
		sb.WriteString(fmt.Sprintf("  %s: %d\n", k, v))
	}
	sb.WriteByte('\n')
	return sb.String()
}

// This builds a graph from the mundane layout of the room, which is a maze. The cost for each step is 1, and this also builds
// a map representation of the costs between pairs of entry points. The map only holds the costs for reachable pairs.
func (rm *room) makeMundaneGraph() graph.Graph[string, vertex] {
	fmt.Printf("Building mundane graph for room: %c\n", rm.name)
	g := graph.New(vertexID)

	// // every room has the 4 entrances (Top, Bottom, Left, Right)
	g.AddVertex(vertex{name: North})
	g.AddVertex(vertex{name: South})
	g.AddVertex(vertex{name: East})
	g.AddVertex(vertex{name: West})

	// first add all the non-wall cells as vertices in the graph
	// The vertices are identified by their point coordinates as strings.
	// We use strings because the entry nodes in the graph are not points.
	for r, row := range rm.mundane {
		for c, col := range row {
			if col == Wall {
				continue
			}
			pt := point{r: int8(r), c: int8(c)}
			g.AddVertex(vertex{name: pt.String(), pos: pt})
		}
	}
	// now add edges between adjacent non-wall cells
	// this is not a directed graph, so we only need to add edges down and right
	// All between-point edges in a mundane graph have a weight of 1.
	for r := 0; r < len(rm.mundane)-1; r++ {
		row := rm.mundane[r]
		for c := range len(row) - 1 {
			col := row[c]
			if col == Wall {
				continue
			}
			if rm.mundane[r+1][c] != Wall {
				g.AddEdge(point{r: int8(r), c: int8(c)}.String(), point{r: int8(r + 1), c: int8(c)}.String(), graph.EdgeWeight(1))
			}
			if rm.mundane[r][c+1] != Wall {
				g.AddEdge(point{r: int8(r), c: int8(c)}.String(), point{r: int8(r), c: int8(c + 1)}.String(), graph.EdgeWeight(1))
			}
		}
	}

	// now we add the entry node edges, which all have a weight of 0
	// each entry node for a mundane graph connects to the middle of the corresponding edge
	midRow := len(rm.mundane) / 2
	midCol := len(rm.mundane[0]) / 2
	g.AddEdge(North, point{r: int8(0), c: int8(midCol)}.String(), graph.EdgeWeight(0))
	g.AddEdge(South, point{r: int8(len(rm.mundane) - 1), c: int8(midCol)}.String(), graph.EdgeWeight(0))
	g.AddEdge(East, point{r: int8(midRow), c: int8(len(rm.mundane[0]) - 1)}.String(), graph.EdgeWeight(0))
	g.AddEdge(West, point{r: int8(midRow), c: int8(0)}.String(), graph.EdgeWeight(0))

	// now we can calculate the cost to traverse all of the pairs of entry nodes in the mundane graph
	entries := []string{North, South, East, West}
	for i, from := range entries {
		for j := i + 1; j < len(entries); j++ {
			to := entries[j]
			if path, err := graph.ShortestPath(g, from, to); err == nil {
				cost := 0
				for i := 0; i < len(path)-1; i++ {
					if e, err := g.Edge(path[i], path[i+1]); err == nil {
						cost += int(e.Properties.Weight)
					} else {
						log.Fatalf("failed to get edge between %s and %s", path[i], path[i+1])
					}
				}
				rm.mundaneCosts[from+to] = cost
			}
		}
	}

	return g
}

// isUntraversable returns true if the room has no traversable mundane paths.
func (rm *room) isUntraversable() bool {
	return len(rm.mundaneCosts) == 0
}

// entersFrom returns true if the room has at a traversable mundane path from the specified edge
func (rm *room) entersFrom(edge string) bool {
	switch edge {
	case North:
		_, ok1 := rm.mundaneCosts[NS]
		_, ok2 := rm.mundaneCosts[NE]
		_, ok3 := rm.mundaneCosts[NW]
		return ok1 || ok2 || ok3
	case South:
		_, ok1 := rm.mundaneCosts[NS]
		_, ok2 := rm.mundaneCosts[SE]
		_, ok3 := rm.mundaneCosts[SW]
		return ok1 || ok2 || ok3
	case East:
		_, ok1 := rm.mundaneCosts[EW]
		_, ok2 := rm.mundaneCosts[NE]
		_, ok3 := rm.mundaneCosts[SE]
		return ok1 || ok2 || ok3
	case West:
		_, ok1 := rm.mundaneCosts[EW]
		_, ok2 := rm.mundaneCosts[NW]
		_, ok3 := rm.mundaneCosts[SW]
		return ok1 || ok2 || ok3
	}
	return false
}

// region workshop
type workshop map[rune]*room

// Because recursive rooms name all other rooms, we can't make the recursive graphs until all rooms have been parsed, so
// it's a method on the workshop type. This function itself is called recursively to build the graphs for all rooms at the specified depth.
// Depth 0 examines the base mundane layout, while higher depths build the recursive graphs based on the previous depth.
func (wk workshop) makeRecursiveGraphs(depth int) {
	// first let's mark all the room IDs that are untraversable as walls in the recursive graph, then we don't have to consider them further
	// untraversable means the room has no paths at all, or that it is a border room with no entry from the corresponding edge
	for _, rm := range wk {
		for r, row := range rm.recursive {
			for c, rid := range row {
				current := wk[rid]
				if current.isUntraversable() {
					rm.recursive[r][c] = Wall
				}
				if r == 0 && !current.entersFrom(North) {
					rm.recursive[r][c] = Wall
				}
				if r == len(rm.recursive)-1 && !current.entersFrom(South) {
					rm.recursive[r][c] = Wall
				}
				if c == 0 && !current.entersFrom(West) {
					rm.recursive[r][c] = Wall
				}
				if c == len(row)-1 && !current.entersFrom(East) {
					rm.recursive[r][c] = Wall
				}
			}
		}
	}

	for _, rm := range wk {
		// add all the traversable cells as vertices in the graph
		for r, row := range rm.recursive {
			for c, rid := range row {
				if rid == Wall {
					continue
				}
				pt := point{r: int8(r), c: int8(c)}
				rm.grecursive[depth].AddVertex(vertex{name: pt.String(), pos: pt})
			}
		}

		// now add the connections between vertices in the recursive graph
		// unlike the mundane graph, we have to consider all possible directions
		for r, row := range rm.recursive {
			for c, rid := range row {
				if rid == Wall {
					continue
				}
				pt := point{r: int8(r), c: int8(c)}
				// check all four directions
				for _, d := range []point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
					other := pt.add(d)
					nr, nc := int(other.r), int(other.c)
					if nr >= 0 && nr < len(rm.recursive) && nc >= 0 && nc < len(row) {
						nrid := rm.recursive[nr][nc]
						if nrid != Wall {
							neighbor := point{r: int8(nr), c: int8(nc)}
							rm.grecursive[depth].AddEdge(pt.String(), neighbor.String())
						}
					}
				}
			}
		}
	}
}

// region Parts
func part1(wk workshop) int {
	for _, r := range wk {
		fmt.Println(r)
	}
	for _, r := range wk {
		if r.isUntraversable() {
			fmt.Printf("Room %c is untraversable\n", r.name)
		}
	}
	return 0
}

func part2(wk workshop) int {
	return 0
}

func parseMap(section string) [][]rune {
	var layout [][]rune
	for _, line := range strings.Split(section, "\n") {
		var row []rune
		for _, ch := range line {
			row = append(row, ch)
		}
		layout = append(layout, row)
	}
	return layout
}

// region parse
func parse(filename string) workshop {
	f, err := os.Open(fmt.Sprintf("./data/%s.txt", filename))
	if err != nil {
		log.Fatal(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}

	// we can split the input on "Room" and discard the first one
	sections := strings.Split(string(b), "Room")[1:]
	wk := make(workshop, len(sections))

	// now each section can be split by an empty line to get the room's name, recursive layout, and mundane layout
	for _, section := range sections {
		parts := strings.Split(section, "\n\n")
		if len(parts) < 3 {
			continue
		}
		r := newRoom(rune(strings.TrimSpace(parts[0])[1])) // skip the opening quote
		// parse the room name which is in quotes
		r.recursive = parseMap(parts[1])
		r.mundane = parseMap(parts[2])
		r.gmundane = r.makeMundaneGraph()
		wk[r.name] = r
	}
	// after parsing all rooms, we can build the recursive graphs for depth 0
	wk.makeRecursiveGraphs(0)
	return wk
}

func main() {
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
	fmt.Println(part1(wk))
}
