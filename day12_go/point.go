package main

import "fmt"

type point struct {
	r, c int8
}

func pt(r, c int) point {
	return point{r: int8(r), c: int8(c)}
}

func (p point) add(q point) point {
	return point{p.r + q.r, p.c + q.c}
}

func (p point) next(d direction) point {
	return p.add(directionDeltas[d])
}

func (p point) String() string {
	return fmt.Sprintf("(%d, %d)", p.r, p.c)
}
