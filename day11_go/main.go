package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type intSet map[int]struct{}

func newIntSet() intSet {
	return make(map[int]struct{})
}

func (s intSet) add(value int) {
	s[value] = struct{}{}
}

func (s intSet) len() int {
	return len(s)
}

func (s intSet) values() []int {
	vals := make([]int, 0, len(s))
	for v := range s {
		vals = append(vals, v)
	}
	sort.Ints(vals)
	return vals
}

type opCode int

const (
	OpNop opCode = iota
	OpAdd
	OpSub
)

type condition int

const (
	CondNone condition = iota
	CondLt
	CondGt
)

type instruction struct {
	op           opCode
	arg          int
	condition    condition
	conditionArg int
}

type accCPU struct {
	acc  int
	pc   int
	code []instruction
}

func (cpu *accCPU) step() {
	if cpu.pc < 0 || cpu.pc >= len(cpu.code) {
		return
	}
	inst := cpu.code[cpu.pc]
	skip := false
	if inst.condition != CondNone {
		switch inst.condition {
		case CondLt:
			if cpu.acc >= inst.conditionArg {
				skip = true
			}
		case CondGt:
			if cpu.acc <= inst.conditionArg {
				skip = true
			}
		}
	}

	if !skip {
		switch inst.op {
		case OpAdd:
			cpu.acc += inst.arg
		case OpSub:
			cpu.acc = inst.arg - cpu.acc
		}
	}
	cpu.pc++
}

func (cpu *accCPU) run(acc int) int {
	cpu.reset()
	cpu.acc = acc
	for cpu.pc >= 0 && cpu.pc < len(cpu.code) {
		cpu.step()
	}
	return cpu.acc
}

func (cpu *accCPU) reset() {
	cpu.acc = 0
	cpu.pc = 0
}

func (cpu *accCPU) dump() {
	fmt.Printf("PC: %d, ACC: %d\n", cpu.pc, cpu.acc)
}

func (cpu *accCPU) dumpInstruction(i int) {
	if i < 0 || i >= len(cpu.code) {
		fmt.Printf("%2d: <invalid instruction>\n", i)
		return
	}
	inst := cpu.code[i]
	switch inst.op {
	case OpAdd:
		fmt.Printf("%2d: ADD %d, acc", i, inst.arg)
	case OpSub:
		fmt.Printf("%2d: SUB %d, acc", i, inst.arg)
	case OpNop:
		fmt.Printf("%2d: NOP", i)
	}
	if inst.condition != CondNone {
		switch inst.condition {
		case CondLt:
			fmt.Printf(" IF acc < %d", inst.conditionArg)
		case CondGt:
			fmt.Printf(" IF acc > %d", inst.conditionArg)
		}
	}
	fmt.Println()
}

func (cpu *accCPU) dumpCode() {
	for i := range cpu.code {
		cpu.dumpInstruction(i)
	}
}

type interval struct {
	lo int
	hi int
}

// overlaps checks if two intervals overlap
func (iv *interval) overlaps(other *interval) bool {
	return (iv.lo <= other.hi && iv.hi >= other.lo) || (other.lo <= iv.hi && other.hi >= iv.lo)
}

func (iv *interval) adjacent(other *interval) bool {
	return iv.hi+1 == other.lo || other.hi+1 == iv.lo
}

func (iv *interval) merge(other *interval) {
	iv.lo = min(iv.lo, other.lo)
	iv.hi = max(iv.hi, other.hi)
}

func (iv *interval) trim(value int, cond condition) *interval {
	switch cond {
	case CondLt:
		if iv.lo >= value {
			return nil
		}
		if iv.hi >= value {
			iv.hi = value - 1
		}
	case CondGt:
		if iv.hi <= value {
			return nil
		}
		if iv.lo <= value {
			iv.lo = value + 1
		}
	}
	return iv
}

func sortAndMerge(ivs []*interval) []*interval {
	sort.Slice(ivs, func(i, j int) bool {
		return ivs[i].lo < ivs[j].lo
	})
	merged := []*interval{}
	for _, iv := range ivs {
		// If the current interval overlaps or is adjacent to the last merged interval, merge them.
		if len(merged) > 0 && (merged[len(merged)-1].overlaps(iv) || merged[len(merged)-1].adjacent(iv)) {
			merged[len(merged)-1].merge(iv)
			continue
		}
		merged = append(merged, iv)
	}
	return merged
}

// We're going to run the machine in reverse, but do it with a collection of
// intervals for all values of the accumulator that can reach the target.
// We can just work with the ends of the intervals without doing all the intermediate values.
func (cpu *accCPU) reverseIntervals(intervals []*interval) int {
	for _, inst := range slices.Backward(cpu.code) {
		newIntervals := []*interval{}

		for _, iv := range intervals {
			// We handle both halves of the condition.
			// For this, the condition failed and the operation was skipped: the input equals the output.
			// We trim the invervals based on the conditional value.
			if inst.condition != CondNone {
				skipped := &interval{lo: iv.lo, hi: iv.hi}
				switch inst.condition {
				case CondLt:
					skipped.lo = max(skipped.lo, inst.conditionArg)
				case CondGt:
					skipped.hi = min(skipped.hi, inst.conditionArg)
				}
				if skipped.lo <= skipped.hi {
					newIntervals = append(newIntervals, skipped)
				}
			}

			// In this case, the operation executed: invert it, then trim based on the condition.
			executed := &interval{lo: iv.lo, hi: iv.hi}
			switch inst.op {
			case OpAdd:
				executed.lo = iv.lo - inst.arg
				executed.hi = iv.hi - inst.arg
			case OpSub:
				executed.lo = inst.arg - iv.hi
				executed.hi = inst.arg - iv.lo
			}

			if executed.trim(inst.conditionArg, inst.condition) != nil {
				newIntervals = append(newIntervals, executed)
			}
		}

		intervals = sortAndMerge(newIntervals)
	}

	count := 0
	for _, iv := range intervals {
		count += iv.hi - iv.lo + 1
	}
	return count
}

func part1(cpu *accCPU, target int) int {
	// cpu.dumpCode()
	cpu.reset()
	acc := cpu.run(target)
	return acc
}

func part2(cpu *accCPU, target int) int {
	cpu.reset()
	return cpu.reverseIntervals([]*interval{{lo: target, hi: target}})
}

func parse(filename string) *accCPU {
	f, err := os.Open(fmt.Sprintf("./data/%s.txt", filename))
	if err != nil {
		log.Fatal(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(string(b), "\n")
	cpu := &accCPU{}

	addpat := regexp.MustCompile(`acc = acc \+ ([0-9-]+)`)
	subpat := regexp.MustCompile(`acc = ([0-9-]+) - acc`)
	condpat := regexp.MustCompile(`if acc (<|>) ([0-9-]+)`)
	for _, line := range lines {
		inst := instruction{}
		if add := addpat.FindStringSubmatch(line); add != nil {
			inst.op = OpAdd
			inst.arg, _ = strconv.Atoi(add[1])
		} else if sub := subpat.FindStringSubmatch(line); sub != nil {
			inst.op = OpSub
			inst.arg, _ = strconv.Atoi(sub[1])
		}
		if cond := condpat.FindStringSubmatch(line); cond != nil {
			switch cond[1] {
			case "<":
				inst.condition = CondLt
			case ">":
				inst.condition = CondGt
			}
			inst.conditionArg, _ = strconv.Atoi(cond[2])
		}
		cpu.code = append(cpu.code, inst)
	}
	return cpu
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
	target := 2026
	if len(args) > 1 {
		target, _ = strconv.Atoi(args[1])
	}
	cpu := parse(filename)
	fmt.Println(part1(cpu, target))
	fmt.Println(part2(cpu, 2026))
}
