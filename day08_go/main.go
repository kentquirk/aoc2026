package main

import (
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

type specs struct {
	seed           string
	passwordStart  int
	passwordLength int
}

func part1(data specs) string {
	pwbuf := make([]byte, 2*(data.passwordLength+data.passwordStart)) // just to have enough room
	for ch := 0; ch < len(data.seed); ch++ {
		pwbuf[ch] = data.seed[ch]
	}
	l := len(data.seed)
	for step := 1; l <= data.passwordLength+data.passwordStart; step++ {
		for ix := (step - 1) + step; ix >= step; ix-- {
			pwbuf[l] = pwbuf[ix-1]
			l++
		}
		fmt.Println(string(pwbuf[:l]))
	}

	return string(pwbuf[data.passwordStart-1 : data.passwordStart+data.passwordLength-1])
}

// Each element in the sequence is only touched once. So we should be able to calculate the value of
// the nth element directly without generating the entire sequence. The value of the nth element can
// be determined by tracing back through the sequence generation rules in reverse.
//
// If the length of the starting sequence was M, each step N adds N elements to the sequence. So we
// know that it takes a triangular number of steps (plus the length of the initial sequence) to
// reach a certain position in the sequence. The formula for triangular numbers is
// T_n = n * (n + 1) / 2, where T_n is the nth triangular number.
// Solving for n in terms of T_n gives n = int((sqrt(8*T_n + 1) - 1) / 2).
//
// This allows us to determine the step at which our desired position is reached.
//
// From there, we can recursively trace back to the previous step to find the value at the previous
// step, and eventually reach the initial seed sequence where the value is known.

func valueAt(n int, data specs) int {
	if n <= len(data.seed) {
		return int(data.seed[n-1])
	}
	x := n - len(data.seed)
	step := int(math.Ceil((math.Sqrt(1+8*float64(x)) - 1) / 2))
	previousTriangular := (step - 1) * step / 2
	offset := x - previousTriangular
	return valueAt(2*step-offset, data)
}

func part2(data specs) string {
	// oops, pwstart needs to add a bit of an offset
	const offset = 100_000_000_000_000
	data.passwordStart += offset

	pwbuf := make([]byte, data.passwordLength)
	for i := 0; i < data.passwordLength; i++ {
		pwbuf[i] = byte(valueAt(data.passwordStart+i, data))
	}
	return string(pwbuf)
}

func parse(filename string) specs {
	f, err := os.Open(fmt.Sprintf("./data/%s.txt", filename))
	if err != nil {
		log.Fatal(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}
	specs := specs{}
	lines := strings.Split(string(b), "\n")
	for _, l := range lines {
		switch {
		case strings.HasPrefix(l, "Seed"):
			// Extract the seed value from the line
			parts := strings.Split(l, ": ")
			if len(parts) == 2 {
				specs.seed = strings.TrimSpace(parts[1])
			}
		case strings.HasPrefix(l, "Password start"):
			parts := strings.Split(l, ": ")
			if len(parts) == 2 {
				specs.passwordStart, _ = strconv.Atoi(strings.TrimSpace(parts[1]))
			}
		case strings.HasPrefix(l, "Password length"):
			parts := strings.Split(l, ": ")
			if len(parts) == 2 {
				specs.passwordLength, _ = strconv.Atoi(strings.TrimSpace(parts[1]))
			}
		}
	}
	return specs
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
