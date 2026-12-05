package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type set map[int]struct{}

func newSet() set {
	return make(set)
}

func (s set) Add(value int) {
	s[value] = struct{}{}
}

func (s set) AddAll(other set) {
	for k := range other {
		s.Add(k)
	}
}

type button struct {
	label string
	a     int
	b     int
	op    func(int) int
}

func (b button) Push(input int) int {
	return b.op(input)
}

func (b button) String() string {
	return fmt.Sprintf("button(%s) a=%d b=%d", b.label, b.a, b.b)
}

func newButton(s string) button {
	allDigits := regexp.MustCompile("^[0-9]+$")
	b := button{
		label: s,
	}
	// strip the surrounding brackets
	s = s[1 : len(s)-1]
	numbers := regexp.MustCompile("[0-9]+")
	matches := numbers.FindAllString(s, -1)
	if len(matches) >= 1 {
		fmt.Sscanf(matches[0], "%d", &b.a)
	}
	if len(matches) >= 2 {
		fmt.Sscanf(matches[1], "%d", &b.b)
	}

	switch {
	case allDigits.MatchString(s):
		b.op = func(input int) int {
			return input*10 + b.a
		}
		b.label += "(digit)"
	case strings.HasPrefix(s, "*"):
		b.op = func(input int) int {
			return input * b.a
		}
		b.label += "(mul)"
	case strings.HasPrefix(s, "/"):
		b.op = func(input int) int {
			return input / b.a
		}
		b.label += "(div)"
	case strings.Contains(s, "->"):
		b.op = func(input int) int {
			t := strings.ReplaceAll(strconv.Itoa(input), strconv.Itoa(b.a), strconv.Itoa(b.b))
			result, _ := strconv.Atoi(t)
			return result
		}
		b.label += "(replace)"
	case s == "oct":
		b.op = func(input int) int {
			t := strconv.FormatInt(int64(input), 8)
			result, _ := strconv.Atoi(t)
			return result
		}
		b.label += "(oct)"
	case s == "bksp":
		b.op = func(input int) int {
			return input / 10
		}
		b.label += "(bksp)"
	default:
		panic("unknown button type: " + s)
	}

	return b
}

type machine struct {
	buttons []button
	value   int
}

func (m *machine) Clone() *machine {
	return &machine{
		buttons: append([]button(nil), m.buttons...),
		value:   0,
	}
}

func (m *machine) String() string {
	s := fmt.Sprintf("machine(value=%d)", m.value)
	for _, b := range m.buttons {
		s += "\n  " + b.String()
	}
	return s
}

func (m *machine) PushButton(index int) int {
	if index < 0 || index >= len(m.buttons) {
		panic("button index out of range")
	}
	v := m.buttons[index].Push(m.value)
	// "safety" check: only update the machine's value if it's <= 9999
	if v <= 9999 {
		m.value = v
	}
	return m.value
}

// Given a machine's current value, push all of its buttons starting from that value
// and return a set of the new values. Leave the machine's value unchanged.
func (m *machine) PushAllButtons() set {
	original := m.value
	results := newSet()
	for ix := range m.buttons {
		m.value = original
		v := m.PushButton(ix)
		// fmt.Println("Pushed button", b, "on", m.value, "got", v)
		results.Add(v)
	}
	m.value = original
	return results
}

func part1(buttons []button) int {
	m := &machine{
		buttons: buttons,
		value:   0,
	}
	fmt.Println(m)
	results := newSet()
	results.Add(m.value)
	for range 3 {
		// for n := range results {
		// 	fmt.Println(n)
		// }
		// fmt.Println("----")
		newResults := newSet()
		for n := range results {
			m.value = n
			newValues := m.PushAllButtons()
			newResults.AddAll(newValues)
		}
		results.AddAll(newResults)
	}
	sum := 0
	for n := range results {
		sum += n
	}
	return sum
}

func part2(buttons []button) int {
	m := &machine{
		buttons: buttons,
		value:   0,
	}
	results := newSet()
	results.Add(m.value)
	prevSize := len(results)
	for {
		prevSize = len(results)
		newResults := newSet()
		for n := range results {
			m.value = n
			newValues := m.PushAllButtons()
			newResults.AddAll(newValues)
		}
		results.AddAll(newResults)
		if len(results) == prevSize {
			break
		}
	}
	sum := 0
	for n := range results {
		sum += n
	}
	return sum
}

func parse(filename string) []button {
	f, err := os.Open(fmt.Sprintf("./data/%s.txt", filename))
	if err != nil {
		log.Fatal(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		log.Fatal(err)
	}
	buttonPat := regexp.MustCompile(`\[[^[]+\]`)
	matches := buttonPat.FindAllString(string(b), -1)
	buttons := make([]button, len(matches))
	for i, m := range matches {
		buttons[i] = newButton(m)
	}
	return buttons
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
