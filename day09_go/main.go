package main

import (
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"slices"
	"strings"
)

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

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

// A segment is a contiguous sequence of points on the board that form part of a trace. It has two endpoints and a list of all points it covers.
// The list includes the endpoints.
type segment struct {
	endpoints [2]point
	points    []point
}

// Two segments can be joined if their endpoints are adjacent and have the correct connecting trace shapes.
func (s *segment) canJoin(other *segment) bool {
	// Two segments can be joined if their endpoints are adjacent and have the correct connecting trace shapes.
	for _, ep1 := range s.endpoints {
		for _, ep2 := range other.endpoints {
			if abs(ep1.r-ep2.r)+abs(ep1.c-ep2.c) == 1 {
				// endpoints are adjacent
				// now check if the connecting trace shapes are compatible
				return true
			}
		}
	}
	return false
}

// a region starts as a collection of points.
type region struct {
	id     int
	points []point
	fills  map[string]map[point]traceShape
}

// A regionEndpoint identifies a segment endpoint and its direction into a region.
type regionEndpoint struct {
	region    *region
	segment   *segment
	pt        point
	direction string
}

type board struct {
	width, height int
	cells         [][]traceShape
	segments      []*segment
	regions       []*region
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

func (b *board) Print() {
	var boxDrawing = map[traceShape]rune{
		cornerUL:    '╭',
		cornerUR:    '╮',
		cornerLL:    '╰',
		cornerLR:    '╯',
		horizontal:  '─',
		vertical:    '│',
		damaged:     '·',
		obstruction: '▒',
	}

	var sb strings.Builder
	// we want to print a border around the board with obstruction characters
	for c := 0; c < b.width+2; c++ {
		sb.WriteRune(boxDrawing[obstruction])
	}
	sb.WriteByte('\n')
	for r := 0; r < b.height; r++ {
		sb.WriteRune(boxDrawing[obstruction])
		for c := 0; c < b.width; c++ {
			cell := b.cells[r][c]
			if ch, ok := boxDrawing[cell]; ok {
				sb.WriteRune(ch)
			} else {
				sb.WriteRune('.')
			}
		}
		sb.WriteRune(boxDrawing[obstruction])
		sb.WriteByte('\n')
	}
	for c := 0; c < b.width+2; c++ {
		sb.WriteRune(boxDrawing[obstruction])
	}
	sb.WriteByte('\n')
	fmt.Println(sb.String())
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

	// now just to make life easier, we sort the string in the order UDLR
	csSorted := ""
	for _, dir := range []string{"U", "D", "L", "R"} {
		if strings.Contains(cs, dir) {
			csSorted += dir
		}
	}
	cs = csSorted

	return cs
}

// collectOneRegion finds all adjacent damaged cells starting from the given point.
// It returns a slice of points representing the region.
func (b *board) collectOneRegion(start point) region {
	visited := make(map[point]bool)
	var reg []point
	var dfs func(p point)
	dfs = func(p point) {
		if visited[p] {
			return
		}
		visited[p] = true
		if b.cells[p.r][p.c] != damaged {
			return
		}
		reg = append(reg, p)
		deltas := []point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
		for _, d := range deltas {
			np := p.add(d)
			if np.r >= 0 && np.r < b.height && np.c >= 0 && np.c < b.width {
				dfs(np)
			}
		}
	}
	dfs(start)
	return region{points: reg}
}

func (b *board) collectAllRegions() []*region {
	var regions []*region
	visited := make(map[point]bool)
	for r := 0; r < b.height; r++ {
		for c := 0; c < b.width; c++ {
			pt := point{r, c}
			if !visited[pt] && b.cells[r][c] == damaged {
				reg := b.collectOneRegion(pt)
				for _, p := range reg.points {
					visited[p] = true
				}
				reg.id = len(regions)
				regions = append(regions, &reg)
			}
		}
	}
	return regions
}

// regionEndpointsFor returns one entry per segment endpoint. An entry has a nil
// region and empty direction when that endpoint does not connect to a region, but
// this should never occur for the data we're given.
func (b *board) regionEndpointsFor(s *segment) []*regionEndpoint {
	endpoints := make([]*regionEndpoint, 2)
	single := len(s.points) == 1
	for i, pt := range s.endpoints {
		endpoint := &regionEndpoint{segment: s, pt: pt}
		endpoints[i] = endpoint
		directions := traceConnections(b.at(pt))
		if single {
			directions = directions[i : i+1]
		}
		for _, dir := range directions {
			neighbor := pt.next(string(dir))
			if slices.Contains(s.points, neighbor) {
				continue
			}
			for _, reg := range b.regions {
				if slices.Contains(reg.points, neighbor) {
					endpoint.region = reg
					endpoint.direction = string(dir)
					break
				}
			}
			if endpoint.region != nil {
				break
			}
		}
	}
	return endpoints
}

func traceConnections(shape traceShape) string {
	switch shape {
	case vertical:
		return "UD"
	case horizontal:
		return "LR"
	case cornerUL:
		return "DR"
	case cornerUR:
		return "DL"
	case cornerLL:
		return "UR"
	case cornerLR:
		return "UL"
	default:
		return ""
	}
}

// followToEnd follows mutually connected trace tiles without revisiting a tile.
func (b *board) followToEnd(pt point, dir byte, visited map[point]bool) []point {
	var path []point
	for {
		next := pt.next(string(dir))
		if next.r < 0 || next.r >= b.height || next.c < 0 || next.c >= b.width || visited[next] {
			break
		}
		connections := traceConnections(b.at(next))
		opposite := map[byte]byte{'U': 'D', 'D': 'U', 'L': 'R', 'R': 'L'}[dir]
		if len(connections) != 2 || !strings.ContainsRune(connections, rune(opposite)) {
			break
		}
		path = append(path, next)
		visited[next] = true
		pt = next
		if connections[0] == opposite {
			dir = connections[1]
		} else {
			dir = connections[0]
		}
	}
	return path
}

// collectOneSegment collects a segment starting from the given point. It does so by following the
// connectivity of each cell until it reaches an endpoint (which marks the end of the segment). It
// then walks the segment from the starting point in the opposite direction to generate the full
// segment.
func (b *board) collectOneSegment(start point) *segment {
	cs := traceConnections(b.at(start))
	if len(cs) != 2 {
		panic("collectOneSegment: start is not a trace tile")
	}
	visited := map[point]bool{start: true}
	points1 := b.followToEnd(start, cs[0], visited)
	points2 := b.followToEnd(start, cs[1], visited)
	// we want the full segment to be in order so we reverse the points from the first direction
	slices.Reverse(points1)
	points := append(append(points1, start), points2...)
	seg := &segment{
		points:    points,
		endpoints: [2]point{points[0], points[len(points)-1]},
	}

	return seg
}

// collectSegments iterates over all cells on the board. From each cell, if it's not damaged or
// obstructed or already part of a segment, it attempts to collect a segment starting from that
// cell.
func (b *board) collectAllSegments() []*segment {
	segments := []*segment{}
	// we keep a set of all the points that are already part of a segment
	visited := make(map[point]bool)
	for r := 0; r < b.height; r++ {
		for c := 0; c < b.width; c++ {
			pt := point{r, c}
			if !visited[pt] && b.cells[r][c] != damaged && b.cells[r][c] != obstruction {
				seg := b.collectOneSegment(pt)
				for _, p := range seg.points {
					visited[p] = true
				}
				segments = append(segments, seg)
			}
		}
	}
	return segments
}

func traceShapeFromPair(cs string) traceShape {
	switch cs {
	case "UD":
		return vertical
	case "LR":
		return horizontal
	case "DR":
		return cornerUL
	case "DL":
		return cornerUR
	case "UR":
		return cornerLL
	case "UL":
		return cornerLR
	}
	return damaged
}

// given a connect string representing the possible connections for a cell, return the corresponding trace states that
// could be valid for that connection pattern. The list might be empty.
func (b *board) possibleTraceShapes(pt point) []traceShape {
	cs := b.connectString(pt)
	shapes := []traceShape{}
	for i := 0; i < len(cs); i++ {
		for j := i + 1; j < len(cs); j++ {
			pair := string(cs[i]) + string(cs[j])
			shapes = append(shapes, traceShapeFromPair(pair))
		}
	}
	return shapes
}

func (b *board) nonObstructedCount() int {
	count := 0
	for r := 0; r < b.height; r++ {
		for c := 0; c < b.width; c++ {
			if b.cells[r][c] != obstruction {
				count++
			}
		}
	}
	return count
}

func (b *board) connections(pt point) []point {
	state := b.cells[pt.r][pt.c]
	switch state {
	case vertical:
		return []point{pt.up(), pt.down()}
	case horizontal:
		return []point{pt.left(), pt.right()}
	case cornerUL:
		return []point{pt.down(), pt.right()}
	case cornerUR:
		return []point{pt.down(), pt.left()}
	case cornerLL:
		return []point{pt.up(), pt.right()}
	case cornerLR:
		return []point{pt.up(), pt.left()}
	}
	return nil
}

// Once the board is full, we're required to have a single contigous path that
// touches every non-obstructed cell. We do this by starting from one cell and following
// the path iteratively according to the trace states of each cell. We count steps
// before we arrive back at the starting point. The path is valid if the count equals
// the total number of non-obstructed cells.
// Every cell in the path has two connections -- we choose one that leads to a cell we have not visited yet.
// The first cell is the only one that has two valid options for the next step.
// We can leave out a lot of error checking because the path can't lead off the board or into an obstruction.
func (b *board) checkPath(start point) bool {
	visited := make(map[point]bool)
	current := start
	steps := 0
	for {
		if visited[current] {
			break
		}
		visited[current] = true
		steps++
		options := b.connections(current)
		// choose the next point that has not been visited yet
		var next point
		for _, opt := range options {
			if !visited[opt] {
				next = opt
				break
			}
		}
		current = next
	}
	return steps == b.nonObstructedCount()
}

type point struct {
	r, c int
}

func (p point) add(q point) point {
	return point{p.r + q.r, p.c + q.c}
}

func (p point) next(dir string) point {
	switch dir {
	case "U":
		return p.up()
	case "D":
		return p.down()
	case "L":
		return p.left()
	case "R":
		return p.right()
	default:
		panic("invalid direction")
	}
}

func (p point) up() point {
	return point{p.r - 1, p.c}
}
func (p point) down() point {
	return point{p.r + 1, p.c}
}
func (p point) left() point {
	return point{p.r, p.c - 1}
}
func (p point) right() point {
	return point{p.r, p.c + 1}
}

func (p point) String() string {
	return fmt.Sprintf("(%d, %d)", p.r, p.c)
}

func (b *board) doSimpleConnections() {
	changed := true
	for changed {
		changed = false
		for r := 0; r < b.height; r++ {
			for c := 0; c < b.width; c++ {
				pt := point{r: r, c: c}
				if b.cells[pt.r][pt.c] == damaged {
					cs := b.connectString(pt)
					if len(cs) == 2 {
						b.cells[pt.r][pt.c] = traceShapeFromPair(cs)
						changed = true
					}
				}
			}
		}
	}
}

func part1(b *board) int {
	// fmt.Println(b)
	b.doSimpleConnections()
	b.regions = b.collectAllRegions()
	b.segments = b.collectAllSegments()
	b.Print()

	// // walk the grid, find a damaged cell, and find the region it belongs to
	// // make a list of all of the regions before we try to fill any of them.
	// regions := b.collectAllRegions()
	// fmt.Println(len(regions), "regions found")

	// // generate all the region fills for each region
	// for _, region := range regions {
	// 	b.generateRegionFills(region)
	// }

	// // try to combine the region fills to find a consistent overall board configuration
	// if !b.combineRegionFills(regions) {
	// 	fmt.Println("Failed to combine region fills")
	// 	return -1
	// }
	// fmt.Println("Final board:")
	// fmt.Println(b)

	return b.printingCost()
}

// our solving strategy for part2 is to collect all the regions into a list of regions, where each
// region is a contiguous group of damaged cells. each region has an identifier. Similarly, we take
// each segment of connected, undamaged cells, each of which is a list of points with 2 endpoints.
// Each endpoint has a region on which it terminates. For a given region, some of its segments may
// have both endpoints on that region. Connections between endpoints within a region cannot cross.
// If we treat them as points on the boundary of the region, we can sort them in a consistent order
// (e.g., clockwise around the region). It is also the case that in any completed region, a pair of
// adjacent points on the region must be connected.

// So our solving strategy is:
// 1) collect all the endpoints for each region and for each region, sort them in a consistent order.
// 2) sort the regions by size (smallest first)
// 3) choose a single connection between two adjacent endpoints, and check
// that the connection we made doesn't make a loop. If not, we can make the smaller subregion and continue recursively.

func part2(b *board) int {
	endpoints := make(map[int][]*regionEndpoint)
	for _, seg := range b.segments {
		for _, ep := range b.regionEndpointsFor(seg) {
			if ep.region != nil {
				endpoints[ep.region.id] = append(endpoints[ep.region.id], ep)
			}
		}
	}
	for region := range slices.Sorted(maps.Keys(endpoints)) {
		eps := endpoints[region]
		slices.SortFunc(eps, func(a, b *regionEndpoint) int {
			if a.pt.r != b.pt.r {
				return a.pt.r - b.pt.r
			}
			return a.pt.c - b.pt.c
		})
		fmt.Printf("Region %d has %d endpoints:\n", region, len(eps))
		// for _, ep := range eps {
		// 	fmt.Printf("  (%3d,%3d) %s\n", ep.pt.r, ep.pt.c, ep.direction)
		// }
	}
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
	b := &board{
		width:  width,
		height: height,
		cells:  cells,
	}
	return b
}

func main() {
	args := os.Args[1:]
	filename := "input"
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
	// b.Print()
	fmt.Println(part2(b))
}
