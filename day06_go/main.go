package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type node struct {
	value            int
	connections      []*node
	distanceFromEdge int
}

func (n *node) String() string {
	return fmt.Sprintf("Node{value: %d, distanceFromEdge: %d}", n.value, n.distanceFromEdge)
}

type grid struct {
	nodes   map[int]*node
	corners []*node
	edges   []*node
}

func (g *grid) String() string {
	return fmt.Sprintf("Grid{nodes: %#v, corners: %#v, edges: %#v}", g.nodes, g.corners, g.edges)
}

func (g *grid) Print() {
	for _, n := range g.nodes {
		fmt.Println(n)
	}
}

func part1(data grid) int {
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
	return maxDist
}

func part2(data grid) int {
	return 0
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
	data := parse(filename)
	fmt.Println(part1(data))
}
