package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"
)

var waypoints map[string]int = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func part1(data string) int {
	current := "r"
	p := waypoints[current]
	total := 0
	for _, c := range data {
		current = string(c)
		p2 := waypoints[current]
		if p2 <= p {
			p2 += len(waypoints)
		}
		total += p2 - p
		p = waypoints[current]
		// fmt.Println(current, p2, total)
	}
	return total
}

func part2(data string) int {
	// rearrange (sort) the data into the longest possible sequence according to the waypoints order
	sequence := "rvbgyo"
	s := []byte(data)
	slices.SortFunc(s, func(a, b byte) int {
		return strings.IndexByte(sequence, a) - strings.IndexByte(sequence, b)
	})
	rearranged := string(s)
	fmt.Println(rearranged)
	return part1(rearranged)
}

func parse(filename string) string {
	f, err := os.Open(fmt.Sprintf("./data/%s.txt", filename))
	if err != nil {
		log.Fatal(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}
	return strings.Split(string(b), "\n")[0]
}

func main() {
	args := os.Args[1:]
	filename := "sample"
	var data string
	if len(args) > 0 {
		switch args[0] {
		case "-s":
			filename = "sample"
			data = parse(filename)
		case "-i":
			filename = "input"
			data = parse(filename)
		default:
			data = args[0]
		}
	}
	fmt.Println(part1(data))
	fmt.Println(part2(data))
}
