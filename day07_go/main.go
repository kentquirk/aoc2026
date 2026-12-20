package main

import (
	"fmt"
	"io"
	"log"
	"math/big"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type coord struct {
	x int
	y int
}

func NewCoord(a, b string) *coord {
	x, _ := strconv.Atoi(a)
	y, _ := strconv.Atoi(b)
	return &coord{x: x, y: y}
}

func (c *coord) String() string {
	return fmt.Sprintf("(%d,%d)", c.x, c.y)
}

func (c *coord) add(other *coord) *coord {
	return &coord{x: c.x + other.x, y: c.y + other.y}
}

func (c *coord) sub(other *coord) *coord {
	return &coord{x: c.x - other.x, y: c.y - other.y}
}

func middle(a, b *coord) *coord {
	return &coord{x: (a.x + b.x) / 2, y: (a.y + b.y) / 2}
}

func otherSide(end, middle *coord) *coord {
	delta := middle.sub(end)
	return middle.add(delta)
}

type solver struct {
	xmatrix   [][]int
	ymatrix   [][]int
	variables map[string]int
}

func deepclone(matrix [][]int) [][]int {
	clone := make([][]int, len(matrix))
	for i := range matrix {
		clone[i] = slices.Clone(matrix[i])
	}
	return clone
}

func solve(s *solver) ([]big.Rat, []big.Rat, error) {
	// fmt.Println("X matrix:")
	// fmt.Println(s.xmatrix)
	mx := NewMatrix(deepclone(s.xmatrix))
	// mx.Print()
	my := NewMatrix(deepclone(s.ymatrix))
	// fmt.Println("Y matrix:")
	// fmt.Println(s.ymatrix)
	// my.Print()

	xsol, err := mx.Solve()
	if err != nil {
		return nil, nil, err
	}
	ysol, err := my.Solve()
	if err != nil {
		return nil, nil, err
	}
	return xsol, ysol, nil
}

type constraintData struct {
	typ          string
	variables    []string
	coefficients []*coord
}

// we need to build a big matrix of equations -- we have N variables,
// and each row is N+1 elements (the last element is the constant) representing the coefficients for each variable. Most
// of them will be 0.
func parse(filename string) *solver {
	f, err := os.Open(fmt.Sprintf("./data/%s.txt", filename))
	if err != nil {
		log.Fatal(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}

	atpat := regexp.MustCompile(`^(\w+) is at ([0-9]+),([0-9]+)$`)
	offsetpat := regexp.MustCompile(`^(\w+) is ([0-9+-]+),([0-9+-]+) from (\w+)$`)
	betweenpat := regexp.MustCompile(`^(\w+) is between (\w+) and (\w+)$`)

	// we first make a temporary map of all the locations mentioned in the input
	data := make([]constraintData, 0)
	vars := make(map[string]struct{})

	s := strings.Split(string(b), "\n")
	for _, c := range s {
		switch {
		case atpat.MatchString(c):
			matches := atpat.FindStringSubmatch(c)
			data = append(data, constraintData{
				typ:          "at",
				variables:    []string{matches[1]},
				coefficients: []*coord{NewCoord(matches[2], matches[3])},
			})
			vars[matches[1]] = struct{}{}
		case betweenpat.MatchString(c):
			// for between, we can solve any of the three locations once the other two are known
			matches := betweenpat.FindStringSubmatch(c)
			name := matches[1]
			a := matches[2]
			b := matches[3]

			data = append(data, constraintData{
				typ:          "between",
				variables:    []string{name, a, b},
				coefficients: []*coord{nil, nil, nil},
			})
			vars[name] = struct{}{}
			vars[a] = struct{}{}
			vars[b] = struct{}{}
		case offsetpat.MatchString(c):
			// the offset can be applied in both directions, so we need to create derivers for both
			matches := offsetpat.FindStringSubmatch(c)
			left := matches[1]
			right := matches[4]

			data = append(data, constraintData{
				typ:          "offset",
				variables:    []string{left, right},
				coefficients: []*coord{NewCoord(matches[2], matches[3])},
			})
			vars[left] = struct{}{}
			vars[right] = struct{}{}
		case c == "":
			// Skip empty lines
		default:
			log.Fatalf("unrecognized constraint: '%s'", c)
		}
	}

	// now we create an alphabetically sorted list of all variables
	var allvars []string
	for v := range vars {
		allvars = append(allvars, v)
	}
	sort.Strings(allvars)
	// now we append the constant term to the list of variables
	allvars = append(allvars, "constant")
	var allvarsMap = make(map[string]int)
	for i, v := range allvars {
		allvarsMap[v] = i
	}

	solver := &solver{
		xmatrix:   make([][]int, 0, len(data)),
		ymatrix:   make([][]int, 0, len(data)),
		variables: allvarsMap,
	}
	// and we can now use this list to build the coefficient matrix for the solver
	for _, c := range data {
		switch c.typ {
		case "at":
			xrow := make([]int, len(allvars))
			yrow := make([]int, len(allvars))
			xrow[solver.variables[c.variables[0]]] = 1
			yrow[solver.variables[c.variables[0]]] = 1
			xrow[solver.variables["constant"]] = c.coefficients[0].x
			yrow[solver.variables["constant"]] = c.coefficients[0].y
			solver.xmatrix = append(solver.xmatrix, xrow)
			solver.ymatrix = append(solver.ymatrix, yrow)
		case "between":
			// for between constraints, if A is between B and C, we can say that 2*A - B - C = 0
			xrow := make([]int, len(allvars))
			xrow[solver.variables[c.variables[0]]] = 2
			xrow[solver.variables[c.variables[1]]] = -1
			xrow[solver.variables[c.variables[2]]] = -1
			yrow := slices.Clone(xrow) // x and y rows are initially the same for between constraints
			solver.xmatrix = append(solver.xmatrix, xrow)
			solver.ymatrix = append(solver.ymatrix, yrow)
		case "offset":
			// for offset constraints, we can say that left - right = 0
			xrow := make([]int, len(allvars))
			yrow := make([]int, len(allvars))
			xrow[solver.variables[c.variables[0]]] = 1
			xrow[solver.variables[c.variables[1]]] = -1
			xrow[solver.variables["constant"]] = c.coefficients[0].x
			yrow[solver.variables[c.variables[0]]] = 1
			yrow[solver.variables[c.variables[1]]] = -1
			yrow[solver.variables["constant"]] = c.coefficients[0].y
			solver.xmatrix = append(solver.xmatrix, xrow)
			solver.ymatrix = append(solver.ymatrix, yrow)
		}
	}

	return solver
}

func solvefor(ls *solver, targets ...string) {
	xsol, ysol, err := solve(ls)
	if err != nil {
		log.Fatalf("could not solve system: %v", err)
	}

	// fmt.Println("xsol:", xsol)
	// fmt.Println("ysol:", ysol)

	for _, target := range targets {
		if _, ok := ls.variables[target]; !ok {
			fmt.Printf("target variable '%s' not found in input data", target)
			continue
		}

		// validate that x and y solutions are integral for the target value
		if xsol[ls.variables[target]].Denom().Cmp(big.NewInt(1)) != 0 {
			log.Fatalf("non-integer solution for target variable '%s' in x: %s", target, xsol[ls.variables[target]].String())
		}
		if ysol[ls.variables[target]].Denom().Cmp(big.NewInt(1)) != 0 {
			log.Fatalf("non-integer solution for target variable '%s' in y: %s", target, ysol[ls.variables[target]].String())
		}

		co := &coord{
			x: int(xsol[ls.variables[target]].Num().Int64()),
			y: int(ysol[ls.variables[target]].Num().Int64()),
		}
		fmt.Println(target, "=", co)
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
	data := parse(filename)
	// fmt.Println(data)
	solvefor(data, "SHOVEL", "X")
}
