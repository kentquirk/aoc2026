package main

import (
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
