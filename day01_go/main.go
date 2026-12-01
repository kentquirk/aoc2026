package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"
)

func part1(data []int) int {
	m := make(map[int]int)
	for _, n := range data {
		m[n]++
	}
	counts := []int{}
	for k := range m {
		counts = append(counts, k)
	}
	slices.SortFunc(counts, func(a, b int) int {
		return m[b] - m[a]
	})
	// fmt.Println(counts)
	return counts[0] * counts[1] * counts[2]
}

func part2(data []int) int {
	m := make(map[int]int)
	for _, n := range data {
		m[n]++
	}
	counts := []int{}
	for k := range m {
		counts = append(counts, k)
	}
	slices.SortFunc(counts, func(a, b int) int {
		return m[a] - m[b]
	})
	// fmt.Println(counts)
	return counts[0] * counts[1] * counts[2]
}

func parse(filename string) []int {
	f, err := os.Open(fmt.Sprintf("./data/%s.txt", filename))
	if err != nil {
		log.Fatal(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(string(b), "\n")
	ints := make([]int, len(lines))
	for i, line := range lines {
		fmt.Sscanf(line, "%d", &ints[i])
	}
	return ints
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
	fmt.Println(part2(data))
}
