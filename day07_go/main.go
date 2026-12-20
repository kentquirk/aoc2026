package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"slices"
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

type deriver struct {
	name     string
	typ      string
	prereqs  []string
	resolver func(map[string]*coord) (*coord, bool)
}

func (d *deriver) String() string {
	return fmt.Sprintf("%s(%s) [%s]", d.name, d.typ, strings.Join(d.prereqs, ", "))
}

type locationSolver struct {
	solved   map[string]*coord
	unsolved map[string][]*deriver
	queue    []string
}

func NewLocationSolver() *locationSolver {
	return &locationSolver{
		solved:   make(map[string]*coord),
		unsolved: make(map[string][]*deriver),
	}
}

func (ls *locationSolver) isSolved(name string) bool {
	_, ok := ls.solved[name]
	return ok
}

func (ls *locationSolver) String() string {
	var sb strings.Builder
	sb.WriteString("Solved:\n")
	for k, v := range ls.solved {
		fmt.Fprintf(&sb, "  %s: %s\n", k, v)
	}
	sb.WriteString("Unsolved:\n")
	for k, v := range ls.unsolved {
		fmt.Fprintf(&sb, "    %s:\n", k)
		for _, d := range v {
			fmt.Fprintf(&sb, "      [ ")
			for _, pre := range d.prereqs {
				if ls.isSolved(pre) {
					fmt.Fprintf(&sb, "%s* ", pre)
				} else {
					fmt.Fprintf(&sb, "%s ", pre)
				}
			}
			fmt.Fprintf(&sb, "]\n")
		}
	}
	sb.WriteString("Queue:\n")
	for _, q := range ls.queue {
		fmt.Fprintf(&sb, "  %s\n", q)
		for _, d := range ls.unsolved[q] {
			fmt.Fprintf(&sb, "   %s %+v\n", d.typ, d.prereqs)
		}
	}
	return sb.String()
}

// addToQueue adds the given name to the solve queue if it's not already present.
func (ls *locationSolver) addToQueue(name string) {
	if slices.Contains(ls.queue, name) {
		return
	}
	ls.queue = append(ls.queue, name)
}

func (ls *locationSolver) markSolved(name string, val *coord) {
	ls.solved[name] = val
	delete(ls.unsolved, name)
}

type equalPair struct {
	a, b string
}

func (ls *locationSolver) addAdditionalDerivers() {
	// we want to walk the unsolved list looking for patterns where we can add additional derivers.
	// For example, input.txt says MFM is between BPMD and TSV, and another constraint says it’s
	// between BPMD and SBSGP. Together, those imply TSV = SBSGP.
	// So we can go through and look at the existing unsolved entries
	// and try to match this pattern to infer new derivers.
	equalPairs := make(map[equalPair]struct{})
	for _, derivers := range ls.unsolved {
		if len(derivers) < 2 {
			continue
		}
		reversemap := make(map[string][]*deriver) // maps a prerequisite to the derivers that depend on it
		for _, deriver := range derivers {
			for _, prereq := range deriver.prereqs {
				reversemap[prereq] = append(reversemap[prereq], deriver)
			}
		}
		for prereq, derivers := range reversemap {
			switch len(derivers) {
			case 0, 1:
				continue
			case 2:
				// just start with the easy case -- two "between" derivers for the same sharing the
				// same prerequisite
				fmt.Println("two matching derivers for prerequisite", prereq, derivers)
				if strings.HasPrefix(derivers[0].typ, "bet") && strings.HasPrefix(derivers[1].typ, "bet") {
					// find the OTHER prerequisite in each deriver that is not the shared one
					var other1, other2 string
					for _, p := range derivers[0].prereqs {
						if p != prereq {
							other1 = p
							break
						}
					}
					for _, p := range derivers[1].prereqs {
						if p != prereq {
							other2 = p
							break
						}
					}
					fmt.Println("Other prerequisites:", other1, other2)
					equalPairs[equalPair{a: other1, b: other2}] = struct{}{}
					equalPairs[equalPair{a: other2, b: other1}] = struct{}{}
				}
			default:
				fmt.Println("too many matching derivers", prereq, derivers)
			}
		}
	}
	for pair := range equalPairs {
		ls.AddUnsolved(pair.a, &deriver{
			name:    pair.a,
			typ:     "equal",
			prereqs: []string{pair.b},
			resolver: func(solved map[string]*coord) (*coord, bool) {
				rc, ok := solved[pair.b]
				if !ok {
					return nil, false
				}
				return rc, true
			},
		})
	}
}

// solveFor attempts to solve for the coordinate of the given name. We can't do it recursively
// because we need to ensure all prerequisites are solved first to avoid infinite loops. So when
// we're asked to solve for a name, we add its prerequisites to the solve queue first.
//
// If we try to solve an item off that queue and its prerequisites aren't solved yet, we move the
// item to the end of the queue and try again later. This ensures that we only attempt to resolve a
// deriver when all of its prerequisites have been solved.
func (ls *locationSolver) solveFor(targetName string) (*coord, bool) {
	// solve queue should be empty initially, we add the name to start the process
	// add the initial name to the solve queue
	ls.addToQueue(targetName)

	solvedSomething := true
	for {
		// fmt.Println("Top of solve loop")
		// fmt.Println(ls)
		solvedSomething = false
		// we're done if targetName has been solved
		if _, ok := ls.solved[targetName]; ok {
			return ls.solved[targetName], true
		}
		if len(ls.queue) == 0 {
			break
		}
		// iterate over the queue, adding any unsolved prerequisites to a new queue, or
		// adding solved ones to the solved list.
		tempQueue := make([]string, 0)
		for _, name := range ls.queue {
			// just checking if this name is already solved
			val, ok := ls.solved[name]
			if ok {
				fmt.Printf("this should not happen, %s already solved despite being in the unsolved queue\n", name)
				continue
			}
			// we need to get the derivers for this name
			derivers, ok := ls.unsolved[name]
			if !ok {
				panic(fmt.Sprintf("no deriver found for %s", name))
				// return nil, false
			}

			solved := false
			for _, deriver := range derivers {
				allPrereqs := true
				for _, prereq := range deriver.prereqs {
					if !ls.isSolved(prereq) {
						if !slices.Contains(tempQueue, prereq) {
							tempQueue = append(tempQueue, prereq)
						}
						allPrereqs = false
					}
				}
				if allPrereqs {
					// we found one with all prerequisites solved, resolve it
					val, ok = deriver.resolver(ls.solved)
					if !ok {
						// something went wrong with the resolver (it should have worked), better panic
						panic(fmt.Sprintf("resolver failed for %s", name))
					} else {
						ls.markSolved(name, val)
						fmt.Println("Solved", name, "as", val)
						solved = true
						solvedSomething = true
						break // if we found one that worked, no need to try other derivers for this name
					}
				}
			}
			if !solved {
				// prerequisites not yet solved, copy this item to the temp queue
				if !slices.Contains(tempQueue, name) {
					tempQueue = append(tempQueue, name)
				}
			}
		}

		// if we didn't solve anything in this iteration, AND we don't have anything
		// in the tempQueue that is not in ls.queue, then we are stuck and should fail
		if !solvedSomething {
			ok := false
			for _, name := range tempQueue {
				if !slices.Contains(ls.queue, name) {
					ok = true
					break
				}
			}
			if !ok {
				fmt.Println("Failed to solve", targetName)
				fmt.Println(ls)
				return nil, false
			}
		}

		// now erase the queue and put tempQueue in it, but do it iteratively so we only keep unsolved items
		ls.queue = make([]string, 0)
		for _, name := range tempQueue {
			if !ls.isSolved(name) {
				ls.queue = append(ls.queue, name)
			}
		}
	}
	return nil, false
}

func (ls *locationSolver) AddSolved(name string, c *coord) {
	ls.solved[name] = c
}

func (ls *locationSolver) AddUnsolved(name string, d *deriver) {
	ls.unsolved[name] = append(ls.unsolved[name], d)
}

func parse(filename string) *locationSolver {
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

	ls := NewLocationSolver()

	s := strings.Split(string(b), "\n")
	for _, c := range s {
		switch {
		case atpat.MatchString(c):
			matches := atpat.FindStringSubmatch(c)
			ls.AddSolved(matches[1], NewCoord(matches[2], matches[3]))
		case betweenpat.MatchString(c):
			// for between, we can solve any of the three locations once the other two are known
			matches := betweenpat.FindStringSubmatch(c)
			name := matches[1]
			a := matches[2]
			b := matches[3]
			// the location 'name' is between 'a' and 'b'
			// solve for name
			ls.AddUnsolved(name, &deriver{
				name:    name,
				typ:     "bet m",
				prereqs: []string{a, b},
				resolver: func(solved map[string]*coord) (*coord, bool) {
					ac, ok := solved[a]
					if !ok {
						return nil, false
					}
					bc, ok := solved[b]
					if !ok {
						return nil, false
					}
					return middle(ac, bc), true
				},
			})
			// for between, we can also solve for 'a' if 'name' and 'b' are known
			ls.AddUnsolved(a, &deriver{
				name:    a,
				typ:     "bet a",
				prereqs: []string{name, b},
				resolver: func(solved map[string]*coord) (*coord, bool) {
					nc, ok := solved[name]
					if !ok {
						return nil, false
					}
					bc, ok := solved[b]
					if !ok {
						return nil, false
					}
					return otherSide(bc, nc), true
				},
			})
			// for between, we can also solve for 'b' if 'name' and 'a' are known
			ls.AddUnsolved(b, &deriver{
				name:    b,
				typ:     "bet",
				prereqs: []string{name, a},
				resolver: func(solved map[string]*coord) (*coord, bool) {
					nc, ok := solved[name]
					if !ok {
						return nil, false
					}
					ac, ok := solved[a]
					if !ok {
						return nil, false
					}
					return otherSide(ac, nc), true
				},
			})
		case offsetpat.MatchString(c):
			// the offset can be applied in both directions, so we need to create derivers for both
			matches := offsetpat.FindStringSubmatch(c)
			left := matches[1]
			right := matches[4]
			ls.AddUnsolved(left, &deriver{
				name:    left,
				typ:     "off 1",
				prereqs: []string{right},
				resolver: func(solved map[string]*coord) (*coord, bool) {
					rc, ok := solved[right]
					if !ok {
						return nil, false
					}
					delta := NewCoord(matches[2], matches[3])
					return rc.add(delta), true
				},
			})
			ls.AddUnsolved(right, &deriver{
				name:    right,
				typ:     "off 2",
				prereqs: []string{left},
				resolver: func(solved map[string]*coord) (*coord, bool) {
					lc, ok := solved[left]
					if !ok {
						return nil, false
					}
					delta := NewCoord(matches[2], matches[3])
					return lc.sub(delta), true
				},
			})
		case c == "":
			// Skip empty lines
		default:
			log.Fatalf("unrecognized constraint: '%s'", c)
		}
	}

	// now we add any additional derivers that we can find
	ls.addAdditionalDerivers()

	return ls
}

func part1(ls *locationSolver) *coord {
	c, ok := ls.solveFor("SHOVEL")
	if !ok {
		log.Fatalf("could not solve for SHOVEL")
	}
	return c
}

func part2(ls *locationSolver) *coord {
	c, ok := ls.solveFor("X")
	if !ok {
		log.Fatalf("could not solve for X")
	}
	return c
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
	fmt.Println(data)
	fmt.Println(part1(data))
	fmt.Println(part2(data))
}
