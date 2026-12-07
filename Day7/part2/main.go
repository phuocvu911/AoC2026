package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
)

type point struct{ x, y int }

type kind int

const (
	absolute kind = iota
	offset
	between
)

type constraint struct {
	kind kind
	name string // absolute: the location; offset: Y; between: Z
	p    point  // absolute: position; offset: delta
	a, b string // offset: a is X (Y = X + delta); between: endpoints
}

var (
	reAt      = regexp.MustCompile(`^([A-Z]+) is at (-?\d+),(-?\d+)$`)
	reOffset  = regexp.MustCompile(`^([A-Z]+) is ([+-]\d+),([+-]\d+) from ([A-Z]+)$`)
	reBetween = regexp.MustCompile(`^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)$`)
)

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func parse(sc *bufio.Scanner) []constraint {
	var cs []constraint
	for sc.Scan() {
		line := sc.Text()
		if m := reAt.FindStringSubmatch(line); m != nil {
			cs = append(cs, constraint{kind: absolute, name: m[1], p: point{atoi(m[2]), atoi(m[3])}})
		} else if m := reOffset.FindStringSubmatch(line); m != nil {
			cs = append(cs, constraint{kind: offset, name: m[1], p: point{atoi(m[2]), atoi(m[3])}, a: m[4]})
		} else if m := reBetween.FindStringSubmatch(line); m != nil {
			cs = append(cs, constraint{kind: between, name: m[1], a: m[2], b: m[3]})
		}
	}
	return cs
}

// solve applies every constraint in every direction until no new
// location can be deduced.
func solve(cs []constraint) map[string]point {
	known := make(map[string]point)
	set := func(n string, p point) bool {
		if _, ok := known[n]; ok {
			return false
		}
		known[n] = p
		return true
	}

	for changed := true; changed; {
		changed = false
		for _, c := range cs {
			switch c.kind {
			case absolute:
				changed = set(c.name, c.p) || changed

			case offset: // Y = X + d
				y, yOK := known[c.name]
				x, xOK := known[c.a]
				if xOK {
					changed = set(c.name, point{x.x + c.p.x, x.y + c.p.y}) || changed
				} else if yOK {
					changed = set(c.a, point{y.x - c.p.x, y.y - c.p.y}) || changed
				}

			case between: // Z = (A + B) / 2
				z, zOK := known[c.name]
				a, aOK := known[c.a]
				b, bOK := known[c.b]
				switch {
				case aOK && bOK:
					changed = set(c.name, point{(a.x + b.x) / 2, (a.y + b.y) / 2}) || changed
				case zOK && aOK:
					changed = set(c.b, point{2*z.x - a.x, 2*z.y - a.y}) || changed
				case zOK && bOK:
					changed = set(c.a, point{2*z.x - b.x, 2*z.y - b.y}) || changed
				}
			}
		}
	}
	return known
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)

	known := solve(parse(sc))

	targets := os.Args[1:]
	if len(targets) == 0 {
		targets = []string{"X", "CVJS"}
	}
	for _, t := range targets {
		if p, ok := known[t]; ok {
			fmt.Printf("%s: %d,%d\n", t, p.x, p.y)
		} else {
			fmt.Printf("%s: could not be determined\n", t)
		}
	}
}