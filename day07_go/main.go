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

type coord struct {
	x int
	y int
}

func (c coord) String() string {
	return fmt.Sprintf("(%d,%d)", c.x, c.y)
}

func (c coord) add(other coord) coord {
	return coord{x: c.x + other.x, y: c.y + other.y}
}

type constraint struct {
	raw      string
	name     string
	resolver func() coord
}

func constant(s1, s2 string) constraint {
	x, _ := strconv.Atoi(s1)
	y, _ := strconv.Atoi(s2)
	c := coord{x: x, y: y}
	return constraint{
		raw:  c.String(),
		name: c.String(),
		resolver: func() coord {
			return c
		},
	}
}

func between(name string, a, b constraint) constraint {
	return constraint{
		raw:  fmt.Sprintf("between %s,%s", a.name, b.name),
		name: name,
		resolver: func() coord {
			ac := a.resolver()
			bc := b.resolver()
			return coord{x: (ac.x + bc.x) / 2, y: (ac.y + bc.y) / 2}
		},
	}
}

func at(name, s1, s2 string) constraint {
	c := constant(s1, s2)
	c.name = name
	return c
}

func offset(name, s1, s2 string, from constraint) constraint {
	x, _ := strconv.Atoi(s1)
	y, _ := strconv.Atoi(s2)
	delta := coord{x: x, y: y}
	return constraint{
		raw:  fmt.Sprintf("offset %v from %s", delta, from.name),
		name: name,
		resolver: func() coord {
			return delta.add(from.resolver())
		},
	}
}

func lazy(name string, constraints map[string]constraint) constraint {
	return constraint{
		raw:  fmt.Sprintf("lazy %s", name),
		name: name,
		resolver: func() coord {
			return constraints[name].resolver()
		},
	}
}

func part1(data map[string]constraint) coord {
	return data["SHOVEL"].resolver()
}

func part2(data map[string]constraint) int {
	return 0
}

func parse(filename string) map[string]constraint {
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

	constraints := make(map[string]constraint)
	get := func(name string) constraint {
		c, ok := constraints[name]
		if !ok {
			c = lazy(name, constraints)
		}
		return c
	}

	s := strings.Split(string(b), "\n")
	for _, c := range s {
		switch {
		case atpat.MatchString(c):
			matches := atpat.FindStringSubmatch(c)
			constraints[matches[1]] = at(matches[1], matches[2], matches[3])
		case offsetpat.MatchString(c):
			matches := offsetpat.FindStringSubmatch(c)
			from := get(matches[4])
			constraints[matches[1]] = offset(matches[1], matches[2], matches[3], from)
		case betweenpat.MatchString(c):
			matches := betweenpat.FindStringSubmatch(c)
			a := get(matches[2])
			b := get(matches[3])
			constraints[matches[1]] = between(matches[1], a, b)
		case c == "":
			// Skip empty lines
		default:
			log.Fatalf("unrecognized constraint: '%s'", c)
		}
	}

	// for k, v := range constraints {
	// 	fmt.Printf("%s: %v\n", k, v.raw)
	// }

	return constraints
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
