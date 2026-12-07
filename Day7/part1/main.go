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

type rule struct {
	kind kind
	p    point  // absolute: position; offset: delta
	a, b string // offset: a is the base; between: a and b are the endpoints
}

var (
	reAt      = regexp.MustCompile(`^([A-Z]+) is at (-?\d+),(-?\d+)$`)
	reOffset  = regexp.MustCompile(`^([A-Z]+) is ([+-]\d+),([+-]\d+) from ([A-Z]+)$`)
	reBetween = regexp.MustCompile(`^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)$`)
)

func atoi(s string) int {
	n, _ := strconv.Atoi(s) // handles leading + and -
	return n
}

func parse(sc *bufio.Scanner) map[string]rule {
	rules := make(map[string]rule)
	for sc.Scan() {
		line := sc.Text()
		if m := reAt.FindStringSubmatch(line); m != nil {
			rules[m[1]] = rule{kind: absolute, p: point{atoi(m[2]), atoi(m[3])}}
		} else if m := reOffset.FindStringSubmatch(line); m != nil {
			rules[m[1]] = rule{kind: offset, p: point{atoi(m[2]), atoi(m[3])}, a: m[4]}
		} else if m := reBetween.FindStringSubmatch(line); m != nil {
			rules[m[1]] = rule{kind: between, a: m[2], b: m[3]}
		}
	}
	return rules
}

type solver struct {
	rules    map[string]rule
	memo     map[string]point
	visiting map[string]bool
}

func (s *solver) resolve(name string) (point, error) {
	if p, ok := s.memo[name]; ok {
		return p, nil
	}
	r, ok := s.rules[name]
	if !ok {
		return point{}, fmt.Errorf("no instruction for %s", name)
	}
	if s.visiting[name] {
		return point{}, fmt.Errorf("cycle at %s", name)
	}
	s.visiting[name] = true
	defer delete(s.visiting, name)

	var result point
	switch r.kind {
	case absolute:
		result = r.p
	case offset:
		base, err := s.resolve(r.a)
		if err != nil {
			return point{}, err
		}
		result = point{base.x + r.p.x, base.y + r.p.y}
	case between:
		a, err := s.resolve(r.a)
		if err != nil {
			return point{}, err
		}
		b, err := s.resolve(r.b)
		if err != nil {
			return point{}, err
		}
		result = point{(a.x + b.x) / 2, (a.y + b.y) / 2}
	}
	s.memo[name] = result
	return result, nil
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)

	s := &solver{
		rules:    parse(sc),
		memo:     make(map[string]point),
		visiting: make(map[string]bool),
	}

	p, err := s.resolve("SHOVEL")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Printf("%d,%d\n", p.x, p.y)
}