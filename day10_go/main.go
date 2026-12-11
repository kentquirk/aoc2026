package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

type cell byte

const (
	Wall   cell = '#'
	Space  cell = '.'
	Start  cell = '@'
	Target cell = 'S'
)

type direction byte

const (
	up direction = 'u'
	dn direction = 'd'
	lt direction = 'l'
	rt direction = 'r'
)

func (d direction) String() string {
	return string(d)
}

func (d direction) turnLeft() direction {
	switch d {
	case up:
		return rt
	case dn:
		return lt
	case lt:
		return up
	case rt:
		return dn
	}
	return d
}

func (d direction) turnRight() direction {
	switch d {
	case up:
		return lt
	case dn:
		return rt
	case lt:
		return dn
	case rt:
		return up
	}
	return d
}

func (d direction) reverse() direction {
	switch d {
	case up:
		return dn
	case dn:
		return up
	case lt:
		return rt
	case rt:
		return lt
	}
	return d
}

var directionDeltas = map[direction]point{
	up: {r: -1, c: 0},
	dn: {r: 1, c: 0},
	lt: {r: 0, c: -1},
	rt: {r: 0, c: 1},
}

type point struct {
	r, c int
}

func (p point) add(q point) point {
	return point{p.r + q.r, p.c + q.c}
}

func (p point) next(d direction) point {
	return p.add(directionDeltas[d])
}

func (p point) String() string {
	return fmt.Sprintf("(%d, %d)", p.r, p.c)
}

// maze is one contiguous section of the grid; a region may consist of multiple mazes.
type maze struct {
	grid   [][]cell
	start  point
	target point
}

func (m *maze) String() string {
	pretty := map[cell]string{
		Wall:   "\x1b[33m\u2588\x1b[0m",
		Space:  " ",
		Start:  "\x1b[32m@\x1b[0m",
		Target: "\x1b[31mS\x1b[0m",
	}
	var sb strings.Builder
	for _, row := range m.grid {
		for _, c := range row {
			sb.WriteString(pretty[c])
		}
		sb.WriteByte('\n')
	}
	return fmt.Sprintf("%sstart: %s, target: %s", sb.String(), m.start, m.target)
}

func (m *maze) canTurnRight(p point, d direction) bool {
	next := p.next(d.turnRight())
	return m.grid[next.r][next.c] != Wall
}

func (m *maze) canMoveForward(p point, d direction) bool {
	next := p.next(d)
	return m.grid[next.r][next.c] != Wall
}

func (m *maze) canTurnLeft(p point, d direction) bool {
	next := p.next(d.turnLeft())
	return m.grid[next.r][next.c] != Wall
}

// all the mazes are perfect mazes (i.e., there is a unique path between any two points -- no
// loops). This means the right-hand rule will always find the unique path from start to target, but
// it may travel down dead ends before reaching the target. We prune those dead ends as we
// backtrack. walk from start to target in the maze following the right-hand rule; if that rule
// leads to a dead end, backtrack along the path, removing segments until we can make a valid move.
func (m *maze) traverse() int {
	path := []point{m.start}
	current := m.start
	dir := dn // initial direction, can be any of up, dn, lt, rt
	for current != m.target {
		switch {
		case m.canTurnRight(current, dir):
			dir = dir.turnRight()
		case m.canMoveForward(current, dir):
			// Keep the current direction.
		case m.canTurnLeft(current, dir):
			dir = dir.turnLeft()
		default:
			dir = dir.reverse()
		}

		next := current.next(dir)
		if len(path) >= 2 && next == path[len(path)-2] {
			path = path[:len(path)-1]
		} else {
			path = append(path, next)
		}
		current = next
	}
	return len(path) - 1 // we're counting moves, not points
}

type region []*maze

func part1(data []region) int {
	product := 1
	for ir, r := range data {
		sum := 0
		for im, m := range r {
			length := m.traverse()
			fmt.Println(ir, im, length)
			sum += length
		}
		product *= sum
	}

	return product
}

func part2(data []region) int {
	return 0
}

func parse(filename string) []region {
	var regions []region
	f, err := os.Open(fmt.Sprintf("./data/%s.txt", filename))
	if err != nil {
		log.Fatal(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}
	// clearer := strings.ReplaceAll(string(b), "#", "\u2588")
	// clearer = strings.ReplaceAll(clearer, ".", " ")
	// fmt.Println(clearer)

	// one region in the input consists of a contiguous set of non-blank lines (separated by blank lines), so
	// let's split the input on "\n\n" to break it into regions
	regionStrs := strings.Split(string(b), "\n\n")

	// each region consists of a set of equal-sized mazes split row-wise, and there are as many mazes as there are contiguous non-blank sections in the region
	// are @ signs indicating start positions within the mazes. So we can count @s.
	for _, regionStr := range regionStrs {
		nMazes := strings.Count(regionStr, "@")
		lines := strings.Split(regionStr, "\n")
		// the region, simplified, looks like this:
		// #############
		// #@..#@..#@..#
		// #...#...#...#
		// #..S#..S#..S#
		// #############
		// The region width is n*mazeWidth + 1, and each maze within the region has a width of mazeWidth+1.
		// we use the interior vertical walls on both the left and right sides of each maze.

		w := len(lines[0]) // width of the region
		mazeWidth := ((w - 1) / nMazes)
		mazes := make([]*maze, nMazes)
		for i := range nMazes {
			mazes[i] = &maze{
				grid:   make([][]cell, 0),
				start:  point{-1, -1},
				target: point{-1, -1},
			}
		}

		for r, l := range lines {
			for m := range mazes {
				mazes[m].grid = append(mazes[m].grid, make([]cell, mazeWidth+1))
				for c := range mazeWidth + 1 {
					ix := m*mazeWidth + c // not mazeWidth+1 because we reuse the interior walls of each maze
					switch l[ix] {
					case '@':
						mazes[m].start = point{r, c}
					case 'S':
						mazes[m].target = point{r, c}
					}
					mazes[m].grid[r][c] = cell(l[ix])
				}
			}
		}
		regions = append(regions, mazes)
	}

	return regions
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
