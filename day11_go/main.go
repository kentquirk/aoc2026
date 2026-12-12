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

// runs a single step of the cpu in reverse on all of the values it finds in the accs set,
// returning a set of all the possible accumulator values after the reverse step.
func (cpu *accCPU) reverseStep(accs intSet, target int) intSet {
	if cpu.pc < 0 || cpu.pc >= len(cpu.code) {
		return accs
	}
	// iterate over all accumulator values and apply the reverse step to each
	// if there's a conditional, each value will have 2 possible outcomes (one that meets the conditional, one that doesn't)
	newAccs := newIntSet()
	inst := cpu.code[cpu.pc]
	for acc := range accs {
		if inst.condition != CondNone {
			// for any nontrivial condition, it might fail so we have to include the value unchanged
			newAccs.add(acc)
		}

		switch inst.op {
		case OpAdd:
			// condition succeeds or no condition, apply the operation in reverse
			newAccs.add(acc - inst.arg)
		case OpSub:
			// condition succeeds, apply the operation in reverse
			newAccs.add(inst.arg - acc)
		}
	}
	pc := cpu.pc
	// for every value in newAccs (the candidate values), we are going to run it forward from the
	// current pc to see if it actually reaches the end with the target value (2026). Only the ones
	// that do are valid and worth keeping.
	keepAccs := newIntSet()
	for acc := range newAccs {
		cpu.acc = acc
		cpu.pc = pc
		for cpu.pc >= 0 && cpu.pc < len(cpu.code) {
			cpu.step()
		}
		if cpu.acc == target {
			keepAccs.add(acc)
		}
	}
	newAccs = keepAccs
	cpu.pc = pc - 1
	return newAccs
}

func (cpu *accCPU) runReverse(target int) []int {
	accs := newIntSet()
	accs.add(target)
	cpu.pc = len(cpu.code) - 1
	for cpu.pc >= 0 && cpu.pc < len(cpu.code) {
		cpu.dumpInstruction(cpu.pc)
		accs = cpu.reverseStep(accs, target)
		// fmt.Println("   ", accs.values())
		fmt.Println(accs.len())
		if cpu.pc < 0 {
			break
		}
	}
	vals := accs.values()
	// fmt.Println("Possible initial accumulator values:", vals)
	return vals
}

func (cpu *accCPU) clone() *accCPU {
	newCPU := *cpu
	return &newCPU
}

// define a goroutine that handles a single level of reverse execution for the CPU
// we're going to launch a chain of these where each goroutine handles one instruction in reverse,
// and communicates the valid accumulator values to the next stage via channels.
func (cpu *accCPU) reverseOneStep(pc int, in chan int, out chan int) {
	inputs := 0
	sentValues := make(map[int]struct{})
	inst := cpu.code[pc]

	checkAndSend := func(candidate, expected int) {
		cpu.acc = candidate
		cpu.pc = pc
		cpu.step()

		if cpu.acc == expected {
			if _, sent := sentValues[candidate]; !sent {
				out <- candidate
				sentValues[candidate] = struct{}{}
			}
		}
	}

	for acc := range in {
		inputs++

		if inst.condition != CondNone {
			checkAndSend(acc, acc) // Candidate where the operation is skipped.
		}

		switch inst.op {
		case OpAdd:
			checkAndSend(acc-inst.arg, acc)
		case OpSub:
			checkAndSend(inst.arg-acc, acc)
		}
	}

	fmt.Println("Step", pc, "processed", inputs)
	close(out)
}

// we have to spawn a goroutine for each instruction in reverse order. Each one get
func (cpu *accCPU) runReverseParallel(target int) int {
	first := make(chan int, 10)
	var in, out chan int
	in = first
	for i := range slices.Backward(cpu.code) {
		out = make(chan int, 1)
		go cpu.clone().reverseOneStep(i, in, out)
		in = out
	}

	// send the initial target value into the first channel
	first <- target
	close(first)
	// listen on the last output channel to collect all valid accumulator values
	// accs := newIntSet()
	n := 0
	for range out {
		if n%1000000 == 0 {
			fmt.Println("Output processed", n, "values")
		}
		// fmt.Println(acc)
		// accs.add(acc)
		n++
	}
	// vals := accs.values()
	// fmt.Println("Possible initial accumulator values:", vals)
	// fmt.Println("Number of possible initial accumulator values:", len(vals))
	return n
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

func part1(cpu *accCPU, target int) int {
	// cpu.dumpCode()
	cpu.reset()
	acc := cpu.run(target)
	return acc
}

func part2slow(cpu *accCPU, target int) int {
	cpu.reset()
	candidates := cpu.runReverse(target)
	var good, bad []int
	for _, c := range candidates {
		cpu.reset()
		if cpu.run(c) == target {
			good = append(good, c)
		} else {
			bad = append(bad, c)
		}
	}
	// fmt.Println("Good candidates:", good)
	// fmt.Println("Bad candidates:", bad)
	return len(good)
}

func part2(cpu *accCPU, target int) int {
	cpu.reset()
	return cpu.runReverseParallel(target)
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
