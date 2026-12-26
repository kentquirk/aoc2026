package main

import (
	"slices"
	"strings"
	"testing"
)

func TestPrintingCost(t *testing.T) {
	miniboard := `
F-7
|#|
L-J`

	lines := strings.Split(strings.TrimSpace(miniboard), "\n")
	b := parseBoard(lines)
	expected := 50104
	if got := b.printingCost(); got != expected {
		t.Errorf("printingCost() = %d, want %d", got, expected)
	}
}

// now test a bigger board
func TestBiggerBoard(t *testing.T) {
	miniboard := `
F7F-.....7
|||F..|L..
..||FJL-..
...LJF-..J
L..7#L..-7
F..JF-.F7|
|F7#L..|||
|||F...JLJ
||||..---7
LJLJL----J`

	lines := strings.Split(strings.TrimSpace(miniboard), "\n")
	b := parseBoard(lines)
	// You can set an expected value here if known, for now just check that it parses
	if b.width != 10 || b.height != 10 {
		t.Errorf("parseBoard() = %dx%d, want 10x10", b.width, b.height)
	}
	expected := 1853455
	if got := b.printingCost(); got != expected {
		t.Errorf("printingCost() = %d, want %d", got, expected)
	}
}

// one more
func TestAnotherBoard(t *testing.T) {
	miniboard := `
F-7#F7
L.....
F..JF.
L..7..
F.....
L-J#LJ`

	lines := strings.Split(strings.TrimSpace(miniboard), "\n")
	b := parseBoard(lines)
	// You can set an expected value here if known, for now just check that it parses
	if b.width != 6 || b.height != 6 {
		t.Errorf("parseBoard() = %dx%d, want 6x6", b.width, b.height)
	}
	expected := 290521
	if got := b.printingCost(); got != expected {
		t.Errorf("printingCost() = %d, want %d", got, expected)
	}
}

func TestCheckPath(t *testing.T) {
	miniboard := `
F-7
|#|
L-J`

	lines := strings.Split(strings.TrimSpace(miniboard), "\n")
	b := parseBoard(lines)
	start := point{r: 0, c: 0}
	if !b.checkPath(start) {
		t.Errorf("checkPath() = false, want true")
	}
}

func TestCollectOneSegment(t *testing.T) {
	miniboard := `
F-7#F7
L7....
FJ.JF.
L..7..
F.....
L-J#LJ`

	lines := strings.Split(strings.TrimSpace(miniboard), "\n")
	b := parseBoard(lines)
	start := point{r: 0, c: 0}
	seg := b.collectOneSegment(start)

	if len(seg.points) != 8 {
		t.Errorf("collectOneSegment() points = %v, want 8 (%v)", len(seg.points), seg.points)
	}
	expectedStart := point{r: 3, c: 0}
	if seg.endpoints[0] != expectedStart {
		t.Errorf("collectOneSegment() start = %v, want %v", seg.endpoints[0], expectedStart)
	}
	expectedEnd := point{r: 0, c: 2}
	if seg.endpoints[1] != expectedEnd {
		t.Errorf("collectOneSegment() end = %v, want %v", seg.endpoints[1], expectedEnd)
	}
}

func TestCollectOneSegmentSingle(t *testing.T) {
	miniboard := `
F..
...
...`

	lines := strings.Split(strings.TrimSpace(miniboard), "\n")
	b := parseBoard(lines)
	start := point{r: 0, c: 0}
	seg := b.collectOneSegment(start)

	if len(seg.points) != 1 {
		t.Errorf("collectOneSegment() points = %v, want 1 (%v)", len(seg.points), seg.points)
	}
	expectedStart := point{r: 0, c: 0}
	if seg.endpoints[0] != expectedStart {
		t.Errorf("collectOneSegment() start = %v, want %v", seg.endpoints[0], expectedStart)
	}
	expectedEnd := point{r: 0, c: 0}
	if seg.endpoints[1] != expectedEnd {
		t.Errorf("collectOneSegment() end = %v, want %v", seg.endpoints[1], expectedEnd)
	}
}

func TestCollectOneSegmentConnections(t *testing.T) {
	tests := []struct {
		name      string
		board     string
		start     point
		points    []point
		endpoints [2]point
		segments  int
	}{
		{
			name:      "start at endpoint",
			board:     "F-7",
			start:     point{0, 0},
			points:    []point{{0, 0}, {0, 1}, {0, 2}},
			endpoints: [2]point{{0, 0}, {0, 2}},
			segments:  1,
		},
		{
			name:      "start in middle",
			board:     "F-7",
			start:     point{0, 1},
			points:    []point{{0, 0}, {0, 1}, {0, 2}},
			endpoints: [2]point{{0, 0}, {0, 2}},
			segments:  1,
		},
		{
			name:      "start at other endpoint",
			board:     "|\n|\n|",
			start:     point{2, 0},
			points:    []point{{0, 0}, {1, 0}, {2, 0}},
			endpoints: [2]point{{0, 0}, {2, 0}},
			segments:  1,
		},
		{
			name:      "incompatible neighbor",
			board:     "F|",
			start:     point{0, 0},
			points:    []point{{0, 0}},
			endpoints: [2]point{{0, 0}, {0, 0}},
			segments:  2,
		},
		{
			name:      "closed trace",
			board:     "F7\nLJ",
			start:     point{0, 0},
			points:    []point{{0, 1}, {1, 1}, {1, 0}, {0, 0}},
			endpoints: [2]point{{0, 1}, {0, 0}},
			segments:  1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := parseBoard(strings.Split(tt.board, "\n"))
			b.segments = b.collectAllSegments()
			if len(b.segments) != tt.segments {
				t.Errorf("collectAllSegments() returned %d segments, want %d", len(b.segments), tt.segments)
			}
			seg := b.collectOneSegment(tt.start)
			if !slices.Equal(seg.points, tt.points) {
				t.Errorf("collectOneSegment() points = %v, want %v", seg.points, tt.points)
			}
			if seg.endpoints != tt.endpoints {
				t.Errorf("collectOneSegment() endpoints = %v, want %v", seg.endpoints, tt.endpoints)
			}
		})
	}
}

func TestRegionEndpointsFor(t *testing.T) {
	type wantEndpoint struct {
		pt        point
		direction string
		regionPt  point
		hasRegion bool
	}
	tests := []struct {
		name       string
		board      string
		start      point
		want       [2]wantEndpoint
		sameRegion bool
	}{
		{
			name:  "single tile between separate regions",
			board: ".-.",
			start: point{0, 1},
			want: [2]wantEndpoint{
				{point{0, 1}, "L", point{0, 0}, true},
				{point{0, 1}, "R", point{0, 2}, true},
			},
		},
		{
			name:  "single tile between same region",
			board: "...\n.-.\n...",
			start: point{1, 1},
			want: [2]wantEndpoint{
				{point{1, 1}, "L", point{1, 0}, true},
				{point{1, 1}, "R", point{1, 2}, true},
			},
			sameRegion: true,
		},
		{
			name:  "vertical single tile",
			board: ".\n|\n.",
			start: point{1, 0},
			want: [2]wantEndpoint{
				{point{1, 0}, "U", point{0, 0}, true},
				{point{1, 0}, "D", point{2, 0}, true},
			},
		},
		{
			name:  "corner single tile",
			board: "###\n#F.\n#.#",
			start: point{1, 1},
			want: [2]wantEndpoint{
				{point{1, 1}, "D", point{2, 1}, true},
				{point{1, 1}, "R", point{1, 2}, true},
			},
		},
		{
			name:  "multiple tiles",
			board: ".--.",
			start: point{0, 1},
			want: [2]wantEndpoint{
				{point{0, 1}, "L", point{0, 0}, true},
				{point{0, 2}, "R", point{0, 3}, true},
			},
		},
		{
			name:  "no region on one side",
			board: ".-#",
			start: point{0, 1},
			want: [2]wantEndpoint{
				{point{0, 1}, "L", point{0, 0}, true},
				{pt: point{0, 1}},
			},
		},
		{
			name:  "closed segment",
			board: "F7\nLJ",
			start: point{0, 0},
			want: [2]wantEndpoint{
				{pt: point{0, 1}},
				{pt: point{0, 0}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := parseBoard(strings.Split(tt.board, "\n"))
			b.regions = b.collectAllRegions()
			seg := b.collectOneSegment(tt.start)
			got := b.regionEndpointsFor(seg)
			if len(got) != 2 {
				t.Fatalf("regionEndpointsFor() returned %d endpoints, want 2", len(got))
			}
			for i, want := range tt.want {
				ep := got[i]
				if ep == nil {
					t.Errorf("endpoint %d is nil", i)
					continue
				}
				if ep.segment != seg || ep.pt != want.pt || ep.direction != want.direction {
					t.Errorf("endpoint %d = %+v, want segment %p, point %v, direction %q", i, ep, seg, want.pt, want.direction)
				}
				if want.hasRegion {
					if ep.region == nil || !slices.Contains(ep.region.points, want.regionPt) {
						t.Errorf("endpoint %d region = %v, want region containing %v", i, ep.region, want.regionPt)
					}
				} else if ep.region != nil {
					t.Errorf("endpoint %d region = %v, want nil", i, ep.region)
				}
			}

			if got[0] != nil && got[1] != nil && got[0].region != nil && got[1].region != nil &&
				(got[0].region == got[1].region) != tt.sameRegion {
				t.Errorf("endpoints share a region = %t, want %t", got[0].region == got[1].region, tt.sameRegion)
			}
		})
	}
}

func TestPart2BacktracksWithinRegion(t *testing.T) {
	input := `F-7###
|#|#F7
|#...|
L-...|
##|##|
##L--J`
	want := `F-7###
|#|#F7
|#L7||
L-7LJ|
##|##|
##L--J`
	b := parseBoard(strings.Split(input, "\n"))
	cost, err := part2(b)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(b.String()); got != want {
		t.Errorf("completed board:\n%s\nwant:\n%s", got, want)
	}
	if cost != 371507 {
		t.Errorf("part2() cost = %d, want 371507", cost)
	}
	if !b.checkPath(point{0, 0}) {
		t.Error("part2() produced an invalid loop")
	}
}

func TestPart2BacktracksAcrossRegions(t *testing.T) {
	input := "F.-.\n..7|\n..||\nLJLJ"
	wrong := "F--7\nL-7|\n..||\nLJLJ"
	want := "F--7\n|F7|\n||||\nLJLJ"

	bad := parseBoard(strings.Split(wrong, "\n"))
	if _, err := part2(bad); err == nil {
		t.Fatal("part2() accepted the earlier region choice that makes the rest impossible")
	}
	if got := strings.TrimSpace(bad.String()); got != wrong {
		t.Errorf("failed search changed board to:\n%s", got)
	}

	b := parseBoard(strings.Split(input, "\n"))
	if len(b.collectAllRegions()) != 2 {
		t.Fatal("test board should have two damaged regions")
	}
	if _, err := part2(b); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(b.String()); got != want {
		t.Errorf("completed board:\n%s\nwant:\n%s", got, want)
	}
}

func TestPart2AllDamageMasks(t *testing.T) {
	solved := []string{"F--7", "|F7|", "LJLJ"}
	for mask := 0; mask < 1<<12; mask++ {
		rows := make([]string, len(solved))
		for r, line := range solved {
			row := []byte(line)
			for c := range row {
				if mask&(1<<(r*4+c)) != 0 {
					row[c] = '.'
				}
			}
			rows[r] = string(row)
		}
		b := parseBoard(rows)
		if _, err := part2(b); err != nil {
			t.Fatalf("mask %d: %v; input %v", mask, err, rows)
		}
		if !b.checkPath(point{0, 0}) {
			t.Fatalf("mask %d: invalid output %s", mask, b)
		}
	}
}

func TestPart2HandlesEmptyAndImpossibleTraces(t *testing.T) {
	t.Run("all damaged", func(t *testing.T) {
		b := parseBoard([]string{"..", ".."})
		if _, err := part2(b); err != nil {
			t.Fatal(err)
		}
		if !b.checkPath(point{0, 0}) {
			t.Errorf("part2() produced an invalid loop:\n%s", b)
		}
	})
	t.Run("impossible restores board", func(t *testing.T) {
		b := parseBoard([]string{"F.", "##"})
		original := b.String()
		if _, err := part2(b); err == nil {
			t.Fatal("part2() succeeded for an impossible board")
		}
		if b.String() != original {
			t.Errorf("failed search changed board to:\n%s", b)
		}
	})
}

func TestCheckPathRejectsInvalidLoops(t *testing.T) {
	for _, tt := range []struct {
		name  string
		board string
	}{
		{"disconnected loops", "F7#F7\nLJ#LJ"},
		{"nonreciprocal connection", "F7\nL7"},
		{"damaged cell", "F7\nL."},
		{"off-board connection", "F7\n|J"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			b := parseBoard(strings.Split(tt.board, "\n"))
			if b.checkPath(point{0, 0}) {
				t.Error("checkPath() accepted an invalid board")
			}
		})
	}
}
