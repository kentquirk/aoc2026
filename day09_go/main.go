package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"
)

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

// a region starts as a collection of points.
type region struct {
	id     int
	points []point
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
	return slices.Contains(shapes, s)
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

func (b *board) contains(p point) bool {
	return p.r >= 0 && p.r < b.height && p.c >= 0 && p.c < b.width
}

func opposite(dir byte) byte {
	switch dir {
	case 'U':
		return 'D'
	case 'D':
		return 'U'
	case 'L':
		return 'R'
	case 'R':
		return 'L'
	default:
		panic("invalid direction")
	}
}

// checkPath verifies that all non-obstructed cells form one closed trace.
func (b *board) checkPath(start point) bool {
	if !b.contains(start) || len(traceConnections(b.at(start))) != 2 {
		return false
	}
	visited := make(map[point]bool)
	current := start
	var previous point
	hasPrevious := false
	for {
		if visited[current] {
			return current == start && len(visited) == b.nonObstructedCount()
		}
		visited[current] = true
		directions := traceConnections(b.at(current))
		if len(directions) != 2 {
			return false
		}
		var next point
		for i := 0; i < len(directions); i++ {
			dir := directions[i]
			neighbor := current.next(string(dir))
			if !b.contains(neighbor) || !strings.ContainsRune(traceConnections(b.at(neighbor)), rune(opposite(dir))) {
				return false
			}
			if !hasPrevious || neighbor != previous {
				next = neighbor
			}
		}
		previous = current
		hasPrevious = true
		current = next
	}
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
	return b.printingCost()
}

// The part2 strategy treats each contiguous group of damaged cells as a region and each connected
// run of undamaged trace as a segment. A segment's endpoints connect to regions; both endpoints
// may connect to the same region, even at the same point.
//
// 1) Collect the endpoints for each region and choose a smallest region to solve first.
// 2) Choose an endpoint and search for paths through the region to other endpoints. We bias the search
//    with the left-hand rule: Try relative directions left, straight, then right, but backtrack
//    and try alternatives when a path fails.
// 3) For each candidate path, respect the endpoint directions and existing traces. Merge the
//    connected segments and remove the path's cells from the region, which may split it into
//    multiple regions. Reject branches that cannot connect their remaining endpoints, or that
//    leave unreachable cells. Each remaining region must have a positive even number of endpoints.
// 4) Reject a loop unless it completes the entire board. Otherwise, recursively solve the
//    remaining regions, undoing the path and segment and region changes when a branch fails.
// 5) Verify that the completed board has one closed loop covering every non-obstructed cell.

// searchRegions rebuilds the region and segment state after each completed path.
func (b *board) searchRegions() bool {
	regions := b.collectAllRegions()
	if len(regions) == 0 {
		for r := 0; r < b.height; r++ {
			for c := 0; c < b.width; c++ {
				if b.cells[r][c] != obstruction {
					return b.checkPath(point{r, c})
				}
			}
		}
		return false
	}

	segments := b.collectAllSegments()
	if len(segments) == 0 {
		// Seed a trace when the input contains only damaged cells.
		p := regions[0].points[0]
		for _, shape := range []traceShape{vertical, horizontal, cornerUL, cornerUR, cornerLL, cornerLR} {
			b.cells[p.r][p.c] = shape
			if b.searchRegions() {
				return true
			}
		}
		b.cells[p.r][p.c] = damaged
		return false
	}

	regionAt := make(map[point]*region)
	for _, reg := range regions {
		for _, p := range reg.points {
			regionAt[p] = reg
		}
	}
	endpoints := make(map[int][]*regionEndpoint)
	for _, seg := range segments {
		open := 0
		for _, p := range seg.points {
			for _, dir := range traceConnections(b.at(p)) {
				next := p.next(string(dir))
				if !b.contains(next) {
					return false
				}
				if reg := regionAt[next]; reg != nil {
					endpoints[reg.id] = append(endpoints[reg.id], &regionEndpoint{
						region: reg, segment: seg, pt: p, direction: string(dir),
					})
					open++
				} else if !strings.ContainsRune(traceConnections(b.at(next)), rune(opposite(byte(dir)))) {
					return false
				}
			}
		}
		if open != 2 {
			return false
		}
	}

	var smallest *region
	for _, reg := range regions {
		count := len(endpoints[reg.id])
		if count == 0 || count%2 != 0 {
			return false
		}
		if smallest == nil || len(reg.points) < len(smallest.points) {
			smallest = reg
		}
	}
	ports := endpoints[smallest.id]
	start := ports[0]
	return b.searchPath(start.pt.next(start.direction), start.direction[0], start, ports)
}

// return the sequence of directions to try given an incoming direction: left, straight, right
// this is just a heuristic to try to get a valid path without backtracking too much
func leftStraightRight(dir byte) [3]byte {
	switch dir {
	case 'U':
		return [3]byte{'L', 'U', 'R'}
	case 'D':
		return [3]byte{'R', 'D', 'L'}
	case 'L':
		return [3]byte{'D', 'L', 'U'}
	case 'R':
		return [3]byte{'U', 'R', 'D'}
	default:
		panic("invalid direction")
	}
}

func (b *board) searchPath(p point, incoming byte, start *regionEndpoint, ports []*regionEndpoint) bool {
	for _, dir := range leftStraightRight(incoming) {
		next := p.next(string(dir))
		if !b.contains(next) {
			continue
		}
		var pair string
		for _, d := range "UDLR" {
			if byte(d) == opposite(incoming) || byte(d) == dir {
				pair += string(d)
			}
		}
		shape := traceShapeFromPair(pair)
		if !b.compatibleTraceShape(p, shape) {
			continue
		}
		b.cells[p.r][p.c] = shape
		if b.at(next) == damaged {
			if b.searchPath(next, dir, start, ports) {
				return true
			}
		} else {
			for _, end := range ports {
				if end != start && end.pt == next && end.direction == string(opposite(dir)) && b.searchRegions() {
					return true
				}
			}
		}
		b.cells[p.r][p.c] = damaged
	}
	return false
}

// compatibleTraceShape enforces all connections to already placed trace tiles.
// returns true if the given trace shape at point p is compatible with all existing neighboring trace shapes.
func (b *board) compatibleTraceShape(p point, shape traceShape) bool {
	connections := traceConnections(shape)
	for _, dir := range "UDLR" {
		next := p.next(string(dir))
		connects := strings.ContainsRune(connections, dir)
		if !b.contains(next) || b.at(next) == obstruction {
			if connects {
				return false
			}
			continue
		}
		if b.at(next) == damaged {
			continue
		}
		neighborConnects := strings.ContainsRune(traceConnections(b.at(next)), rune(opposite(byte(dir))))
		if connects != neighborConnects {
			return false
		}
	}
	return true
}

func part2(b *board) (int, error) {
	if !b.searchRegions() {
		return 0, fmt.Errorf("no complete trace found")
	}
	b.regions = b.collectAllRegions()
	b.segments = b.collectAllSegments()
	b.Print()
	return b.printingCost(), nil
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
	answer, err := part2(b)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(answer)
}
