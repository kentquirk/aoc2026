package main

import (
	"fmt"
	"io"
	"log"
	"math/rand"
	"os"
	"strings"
)

func buildCandidate(length int, mods map[int]rune) string {
	candidate := make([]rune, length)
	letters := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	for i := 0; i < length; i++ {
		if c, ok := mods[i]; ok {
			candidate[i] = c
		} else {
			candidate[i] = letters[rand.Intn(len(letters))]
		}
	}
	return string(candidate)
}

// Input strings are a set of up to 6 different letters, plus ?s. We need to record the positions of
// each of the non-? letters. The length of the shortest sequence is found by starting at a length
// of 1 (or better, the number of unique letters, and then getting the values of each letter's
// positions mod the current length. When every letter has a unique value, and all duplicate letters
// have the same value, we have found the shortest sequence.
func check1(line string) (int, string) {
	// make the positions map for each letter
	positions := make(map[rune][]int)
	for i, c := range line {
		if c != '?' {
			positions[c] = append(positions[c], i)
		}
	}
	// if the positions array is empty, then length is 1
	if len(positions) == 0 {
		return 1, "y"
	}
	// start with the minimum length, which is the number of unique letters
outer:
	for length := len(positions); ; length++ {
		// check if this length works
		mods := make(map[int]rune)
		for c, pos := range positions {
			for _, p := range pos {
				mod := p % length
				if existing, ok := mods[mod]; ok && existing != c {
					continue outer
				}
				mods[mod] = c
			}
		}
		return length, buildCandidate(length, mods)
	}

}

func part1(rawdata string) int {
	data := strings.Split(rawdata, "\n")
	total := 0
	for _, line := range data {
		line = strings.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		length, candidate := check1(line)
		fmt.Printf("'%s', %d, ('%s')\n", line, length, candidate)
		total += length
	}
	return total
}

func part2(rawdata string) int {
	// remove newlines and spaces from rawdata
	data := strings.ReplaceAll(rawdata, "\n", "")
	data = strings.ReplaceAll(data, " ", "")
	length, candidate := check1(data)
	fmt.Printf("'%s', %d, ('%s')\n", data, length, candidate)
	return length
}

func load(filename string) string {
	f, err := os.Open(fmt.Sprintf("./data/%s.txt", filename))
	if err != nil {
		log.Fatal(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}
	return string(b)
}

func main() {
	args := os.Args[1:]
	filename := "sample"
	if len(args) > 0 {
		switch args[0] {
		case "-s":
			filename = "sample"
		case "-2":
			filename = "sample2"
		case "-i":
			filename = "input"
		default:
			filename = args[0]
		}
	}
	data := load(filename)
	fmt.Println(part1(data))
	fmt.Println(part2(data))
}
