package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"
)

func part1(data [][]int) int {
	// for each row in the data, find all the pairs of positions and calculate the delta between them
	// then look that many rows forward to see if the same two positions exist in the target row
	count := 0

	for ri, row := range data {
		for i := 0; i < len(row); i++ {
			for j := i + 1; j < len(row); j++ {
				delta := row[j] - row[i]
				// fmt.Println("Checking row:", ri, row, "row[i]:", row[i], "row[j]:", row[j], "i:", i, "j:", j, "delta:", delta, "target row index:", delta, "target row:", data[delta])
				// look delta rows forward
				if len(data) > ri+delta {
					targetRow := data[ri+delta]
					// fmt.Println("Target row:", targetRow, "containsI: ", slices.Contains(targetRow, row[i]), "containsJ: ", slices.Contains(targetRow, row[j]))
					if slices.Contains(targetRow, row[i]) && slices.Contains(targetRow, row[j]) {
						count++
					}
				}
			}
		}
	}
	return count
}

func part2(pairs []pair) int {

	// fmt.Println(pairs)
	count := 0

	// iterate over all pairs of pairs, calculate the dr (delta row) and dc (delta column)
	for i := 0; i < len(pairs); i++ {
		for j := i + 1; j < len(pairs); j++ {
			dr := pairs[j].r - pairs[i].r
			dc := pairs[j].c - pairs[i].c
			if dr < 0 || dc < 0 {
				continue
			}
			// if both pairs are in the same column, we shouldn't check it because it's a 90 degree rotation of one we
			// should have found already
			if pairs[i].c == pairs[j].c {
				continue
			}
			// fmt.Println("Pair i:", pairs[i], "Pair j:", pairs[j], "dr:", dr, "dc:", dc)
			// now check if there are pairs at (pairs[i].r + dc, pairs[i].c - dr) and (pairs[j].r + dc, pairs[j].c - dr)
			target1 := pair{r: pairs[i].r + dc, c: pairs[i].c - dr}
			target2 := pair{r: pairs[j].r + dc, c: pairs[j].c - dr}
			// fmt.Println("targets:", target1, target2)
			if slices.Contains(pairs, target1) && slices.Contains(pairs, target2) {
				// fmt.Println("matched")
				count++
			}
		}
	}
	return count
}

type pair struct {
	r, c int
}

func parse(filename string) ([][]int, []pair) {
	f, err := os.Open(fmt.Sprintf("./data/%s.txt", filename))
	if err != nil {
		log.Fatal(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}
	var data [][]int
	var pairs []pair
	s := strings.Split(string(b), "\n")
	for ri, row := range s {
		var rowData []int
		for ci, c := range row {
			if c == '#' {
				rowData = append(rowData, ci)
				pairs = append(pairs, pair{r: ri, c: ci})
			}
		}
		data = append(data, rowData)
	}
	// fmt.Println(data)
	return data, pairs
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
	data, pairs := parse(filename)
	fmt.Println(part1(data))
	fmt.Println(part2(pairs))
}
