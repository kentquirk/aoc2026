package main

import (
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type coord struct {
	x int
	y int
}
type node struct {
	value            int
	connections      []*node
	distanceFromEdge int
	coord            *coord
}

func (n *node) String() string {
	return fmt.Sprintf("Node{value: %d, @%v, distanceFromEdge: %d}", n.value, n.coord, n.distanceFromEdge)
}

type grid struct {
	nodes   map[int]*node
	corners []*node
	edges   []*node
	center  int
}

func (g *grid) String() string {
	return fmt.Sprintf("Grid{nodes: %#v, corners: %#v, edges: %#v}", g.nodes, g.corners, g.edges)
}

func (g *grid) Print() {
	keys := slices.Sorted(maps.Keys(g.nodes))
	for _, k := range keys {
		fmt.Println(g.nodes[k])
	}
	fmt.Println()
}

func (g *grid) Print3() {
	fmt.Println("Node 1:", g.nodes[1])
	fmt.Println("Node 2:", g.nodes[2])
	fmt.Println("Node 3:", g.nodes[3])
	fmt.Println()
}

func (g *grid) isCorner(n *node) bool {
	return slices.Contains(g.corners, n)
}

func (g *grid) isEdge(n *node) bool {
	return slices.Contains(g.edges, n)
}

func (g *grid) moveCenterToOrigin() {
	// fmt.Println(g.center, g.nodes[g.center].coord)
	dx := g.nodes[g.center].coord.x
	dy := g.nodes[g.center].coord.y
	for _, n := range g.nodes {
		n.coord.x -= dx
		n.coord.y -= dy
	}
}

func (g *grid) rotate90() {
	g.moveCenterToOrigin()
	for _, n := range g.nodes {
		n.coord.x, n.coord.y = -n.coord.y, n.coord.x
	}
}

func (g *grid) flip() {
	g.moveCenterToOrigin()
	for _, n := range g.nodes {
		n.coord.x = -n.coord.x
	}
}

func (g *grid) moveTo(node int, coord coord) {
	n := g.nodes[node]
	dx := coord.x - n.coord.x
	dy := coord.y - n.coord.y

	for _, node := range g.nodes {
		node.coord.x += dx
		node.coord.y += dy
	}
}

// now we want to figure out if the nodes with the values 1, 2 and 3 match their target coordinates
func (g *grid) check(targets map[int]coord) bool {
	// g.Print()
	g.Print3()
	for i, t := range targets {
		if t.x != g.nodes[i].coord.x || t.y != g.nodes[i].coord.y {
			return false
		}
	}
	return true
}

func part1(data *grid) int {
	// data.Print()
	// find the square with the maximum distance from the edge
	maxDist := 0
	highestNode := &node{}
	for _, n := range data.nodes {
		if n.distanceFromEdge > maxDist {
			maxDist = n.distanceFromEdge
			highestNode = n
		}
	}
	fmt.Println("Highest node:", highestNode)
	data.center = highestNode.value
	return highestNode.value
}

func findEdgeNode(start *node, ignore *node) *node {
	// fmt.Println("Starting findEdgeNode with start:", start, "ignore:", ignore)
	for _, c := range start.connections {
		if c != ignore && len(c.connections) < 4 {
			return c
		}
	}
	return nil
}

func part2(data *grid, targets map[int]coord, resultIx int) int {
	// starting from the first corner, assign coordinates to each node
	// by walking along one edge and assigning coordinates incrementally
	// along that edge (edges have less than 4 connections so we can skip the
	// nodes that have 4). Stop when we get to another corner.
	// Then do the same for the other edge connected to the starting corner.

	first := data.corners[0]
	first.coord = &coord{0, 0}
	prev := first
	next1 := findEdgeNode(first, nil)
	// fmt.Printf("Starting corner: %v with edge: %v\n", prev, next1)
	for next := next1; ; {
		// fmt.Println("Edge node:", next, "prev:", prev)
		next.coord = &coord{prev.coord.x + 1, prev.coord.y}
		// if we've reached a corner, stop walking along this edge
		if data.isCorner(next) {
			break
		}
		newnext := findEdgeNode(next, prev)
		prev = next
		next = newnext
	}
	// now do the same for the other edge connected to the starting corner
	prev = first
	next2 := findEdgeNode(first, next1)
	// fmt.Printf("Starting second corner: %v with edge: %v\n", prev, next2)
	for next := next2; ; {
		// fmt.Println("Edge node:", next, "prev:", prev)
		next.coord = &coord{prev.coord.x, prev.coord.y + 1}
		// if we've reached a corner, stop walking along this edge
		if data.isCorner(next) {
			break
		}
		newnext := findEdgeNode(next, prev)
		prev = next
		next = newnext
	}

	// make a list of all nodes that do not have coordinates assigned yet
	unassignedNodes := []*node{}
	for _, n := range data.nodes {
		if n.coord == nil {
			unassignedNodes = append(unassignedNodes, n)
		}
	}
	// iterate that list until all nodes have coordinates assigned
	// we can assign any node that has exactly two neighbors;
	// it gets coordinates based on the max x and y of its two neighbors with coordinates
	for len(unassignedNodes) > 0 {
		assigned := false
		newUnassigned := []*node{}
		for _, n := range unassignedNodes {
			neighborsWithCoords := []*node{}
			for _, c := range n.connections {
				if c.coord != nil {
					neighborsWithCoords = append(neighborsWithCoords, c)
				}
			}
			if len(neighborsWithCoords) == 2 {
				maxX, maxY := 0, 0
				for _, c := range neighborsWithCoords {
					if c.coord.x > maxX {
						maxX = c.coord.x
					}
					if c.coord.y > maxY {
						maxY = c.coord.y
					}
				}
				n.coord = &coord{maxX, maxY}
				assigned = true
			} else {
				newUnassigned = append(newUnassigned, n)
			}
		}
		if !assigned {
			break
		}
		unassignedNodes = newUnassigned
	}

	// data.Print()
	fmt.Println("Targets:", targets)

	for range 2 {
		// now we're going to try all the rotations
		for range 4 {
			data.moveTo(1, targets[1])
			if data.check(targets) {
				fmt.Println("coords of resultIx:", data.nodes[resultIx].coord)
				return 0
			}
			// rotate the grid 90 degrees for the next iteration
			data.rotate90()
		}
		// if those didn't work, try flipping the grid and trying all rotations again
		data.flip()
	}
	return -1
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func parse(filename string) grid {
	f, err := os.Open(fmt.Sprintf("./data/%s.txt", filename))
	if err != nil {
		log.Fatal(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(string(b), "\n")
	g := grid{
		nodes: make(map[int]*node),
	}
	numpat := regexp.MustCompile(`\d+`)
	for _, line := range lines {
		nums := numpat.FindAllString(line, -1)
		// populate nodes first if needed
		for _, n := range nums {
			val := atoi(n)
			if _, ok := g.nodes[val]; !ok {
				g.nodes[val] = &node{value: val}
			}
		}
		// now connect things in both directions
		n := atoi(nums[0])
		for _, c := range nums[1:] {
			val := atoi(c)
			g.nodes[n].connections = append(g.nodes[n].connections, g.nodes[val])
			g.nodes[val].connections = append(g.nodes[val].connections, g.nodes[n])
		}
	}
	// now set up the corners and edges based on the number of connections
	for _, n := range g.nodes {
		conns := n.connections
		if len(conns) == 2 {
			g.corners = append(g.corners, n)
			// corners are also considered edges in this context
			g.edges = append(g.edges, n)
		} else if len(conns) == 3 {
			g.edges = append(g.edges, n)
		} else if len(conns) != 4 {
			log.Printf("Node %d has unexpected number of connections: %d", n.value, len(conns))
		}
	}
	// now recursively set distanceFromEdge for each node
	var setDistance func(n *node, dist int)
	setDistance = func(n *node, dist int) {
		if n.distanceFromEdge != 0 && n.distanceFromEdge <= dist {
			return
		}
		n.distanceFromEdge = dist
		for _, c := range n.connections {
			setDistance(c, dist+1)
		}
	}
	for _, e := range g.edges {
		setDistance(e, 1)
	}
	return g
}

func main() {
	args := os.Args[1:]
	filename := "sample"
	targetCoords := make(map[int]coord)
	resultIx := 7
	if len(args) > 0 {
		switch args[0] {
		case "-s":
			filename = "sample"
			targetCoords = map[int]coord{
				1: {11, 20},
				2: {10, 22},
				3: {12, 20},
			}
			resultIx = 7
		case "-i":
			filename = "input"
			targetCoords = map[int]coord{
				1: {47, 30},
				2: {29, 59},
				3: {56, 35},
			}
			resultIx = 2026
		default:
			filename = args[0]
		}
	}
	data := parse(filename)
	fmt.Println(part1(&data))
	fmt.Println(part2(&data, targetCoords, resultIx))
}
