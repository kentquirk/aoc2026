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

func part2(data [][]int) int {
	return 0
}

func parse(filename string) [][]int {
	f, err := os.Open(fmt.Sprintf("./data/%s.txt", filename))
	if err != nil {
		log.Fatal(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}
	var data [][]int
	s := strings.Split(string(b), "\n")
	for _, row := range s {
		var rowData []int
		for i, c := range row {
			if c == '#' {
				rowData = append(rowData, i)
			}
		}
		data = append(data, rowData)
	}
	// fmt.Println(data)
	return data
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
