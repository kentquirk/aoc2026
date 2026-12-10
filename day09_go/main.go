package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

type direction byte

const (
	north direction = iota
	east
	south
	west
)

type traceShape byte

const (
	obstruction traceShape = '#'
	damaged     traceShape = '.'
	vertical    traceShape = '|'
	horizontal  traceShape = '-'
	cornerUL    traceShape = 'F'
	cornerUR    traceShape = '7'
	cornerLL    traceShape = 'L'
	cornerLR    traceShape = 'J'
)

type board struct {
	width, height int
	cells         [][]traceShape
}

// silly printing cost calculation
func (b *board) printingCost() int {
	cellCost := map[traceShape]int{
		vertical:   2,
		horizontal: 3,
		cornerUL:   5,
		cornerUR:   7,
		cornerLL:   11,
		cornerLR:   13,
	}
	cost := 0
	for r := 0; r < b.height; r++ {
		for c := 0; c < b.width; c++ {
			pf := (1 + r + (c * 1000))
			cost += cellCost[b.cells[r][c]] * pf
		}
	}
	return cost
}

func (b *board) at(p point) traceShape {
	return b.cells[p.r][p.c]
}

func (b *board) String() string {
	var sb strings.Builder
	for r := 0; r < b.height; r++ {
		for c := 0; c < b.width; c++ {
			sb.WriteByte(byte(b.cells[r][c]))
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func in(s traceShape, shapes ...traceShape) bool {
	for _, sh := range shapes {
		if s == sh {
			return true
		}
	}
	return false
}

// Returns a string consisting of the letter UDLR corresponding to which directions we know this
// cell could possibly connect to based on its surrounding cells or edges. If the neighboring cell
// is obstruction or the edge of the board, we cannot connect in that direction. If the neighboring
// cell contains a trace shape (vertical, horizontal, or corner), we must connect in that direction.
// After looking at those, if we have exactly two possible connections we can just return it.
// (We should never have 3 or more if we're only considering active trace cells.)
// Then we can look at the surrounding damaged cells -- if there is only one damaged cell near a possible connection,
// we can only connect in that direction. If there were no active trace cells but there are exactly
// 2 damaged cells, we can connect between them.
func (b *board) connectString(p point) string {
	cs := ""
	if p.r > 0 && in(b.cells[p.r-1][p.c], vertical, cornerUL, cornerUR) {
		cs += "U"
	}
	if p.r < b.height-1 && in(b.cells[p.r+1][p.c], vertical, cornerLL, cornerLR) {
		cs += "D"
	}
	if p.c > 0 && in(b.cells[p.r][p.c-1], horizontal, cornerUL, cornerLL) {
		cs += "L"
	}
	if p.c < b.width-1 && in(b.cells[p.r][p.c+1], horizontal, cornerUR, cornerLR) {
		cs += "R"
	}
	if len(cs) == 2 {
		return cs
	}

	if p.r > 0 && in(b.cells[p.r-1][p.c], damaged) {
		cs += "U"
	}
	if p.r < b.height-1 && in(b.cells[p.r+1][p.c], damaged) {
		cs += "D"
	}
	if p.c > 0 && in(b.cells[p.r][p.c-1], damaged) {
		cs += "L"
	}
	if p.c < b.width-1 && in(b.cells[p.r][p.c+1], damaged) {
		cs += "R"
	}

	// now just to make life easier, we could sort the string in the order UDLR
	csSorted := ""
	for _, dir := range []string{"U", "D", "L", "R"} {
		if strings.Contains(cs, dir) {
			csSorted += dir
		}
	}
	cs = csSorted

	return cs
}

func (d direction) String() string {
	return string(d)
}

func (d direction) left() direction {
	return (d + 3) % 4
}

func (d direction) right() direction {
	return (d + 1) % 4
}

func (d direction) opposite() direction {
	return (d + 2) % 4
}

var directionDeltas = map[direction]point{
	north: {r: -1, c: 0},
	east:  {r: 0, c: 1},
	south: {r: 1, c: 0},
	west:  {r: 0, c: -1},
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

func (p point) tunnel(d direction) point {
	return p.add(directionDeltas[d]).add(directionDeltas[d])
}

func (p point) String() string {
	return fmt.Sprintf("(%d, %d)", p.r, p.c)
}

func part1(b *board) int {
	changed := true
	for changed {
		changed = false
		for r := 0; r < b.height; r++ {
			for c := 0; c < b.width; c++ {
				pt := point{r: r, c: c}
				if b.cells[pt.r][pt.c] == damaged {
					cs := b.connectString(pt)
					// the only cases we care about is if there are exactly 2 possible connections
					switch cs {
					case "UD":
						b.cells[pt.r][pt.c] = vertical
						changed = true
					case "LR":
						b.cells[pt.r][pt.c] = horizontal
						changed = true
					case "DR":
						b.cells[pt.r][pt.c] = cornerUL
						changed = true
					case "DL":
						b.cells[pt.r][pt.c] = cornerUR
						changed = true
					case "UR":
						b.cells[pt.r][pt.c] = cornerLL
						changed = true
					case "UL":
						b.cells[pt.r][pt.c] = cornerLR
						changed = true
					}
				}
			}
		}
		// fmt.Println("Board after iteration:")
		// fmt.Println(b)
	}
	return b.printingCost()
}

func part2(b *board) int {
	return 0
}

func load(filename string) []string {
	f, err := os.Open(fmt.Sprintf("./data/%s.txt", filename))
	if err != nil {
		log.Fatal(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(string(b), "\n")
	return lines
}

func parseBoard(data []string) *board {
	height := len(data)
	width := 0
	if height > 0 {
		width = len(data[0])
	}
	cells := make([][]traceShape, height)
	for r := 0; r < height; r++ {
		cells[r] = make([]traceShape, width)
		for c := 0; c < width; c++ {
			cells[r][c] = traceShape(data[r][c])
		}
	}
	return &board{
		width:  width,
		height: height,
		cells:  cells,
	}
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
	data := load(filename)
	b := parseBoard(data)
	fmt.Println(part1(b))
}
