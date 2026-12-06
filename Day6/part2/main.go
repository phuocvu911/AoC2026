package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

type Graph map[string][]string

func parse(lines []string) Graph {
	g := Graph{}
	seen := map[[2]string]bool{}

	addEdge := func(a, b string) {
		key := [2]string{a, b}
		if a > b {
			key = [2]string{b, a}
		}
		if a == b || seen[key] {
			return
		}
		seen[key] = true
		g[a] = append(g[a], b)
		g[b] = append(g[b], a)
	}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		id, rest, ok := strings.Cut(line, "-")
		if !ok {
			continue
		}
		if _, exists := g[id]; !exists {
			g[id] = nil
		}
		for other := range strings.SplitSeq(rest, ",") {
			other = strings.TrimSpace(other)
			if other != "" {
				addEdge(id, other)
			}
		}
	}
	return g
}

func bfs(g Graph, start string) map[string]int {
	dist := map[string]int{start: 0}
	queue := []string{start}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, next := range g[cur] {
			if _, ok := dist[next]; !ok {
				dist[next] = dist[cur] + 1
				queue = append(queue, next)
			}
		}
	}
	return dist
}

// findMiddle returns the light with the smallest "farthest corner" distance.
// Corners are the lights with the minimum degree (2 in a normal grid).
func findMiddle(g Graph) (string, error) {
	if len(g) == 0 {
		return "", fmt.Errorf("empty manual")
	}

	minDeg := -1
	for _, nbrs := range g {
		if minDeg == -1 || len(nbrs) < minDeg {
			minDeg = len(nbrs)
		}
	}

	ecc := map[string]int{}
	for id, nbrs := range g {
		if len(nbrs) != minDeg {
			continue
		}
		for node, d := range bfs(g, id) {
			if d > ecc[node] {
				ecc[node] = d
			}
		}
	}

	best, bestVal, ties := "", -1, 0
	for id, e := range ecc {
		switch {
		case bestVal == -1 || e < bestVal:
			best, bestVal, ties = id, e, 1
		case e == bestVal:
			ties++
		}
	}
	if ties != 1 {
		return "", fmt.Errorf("no single middle light (grid has an even side)")
	}
	return best, nil
}

type Point struct{ X, Y int }

// embed gives every light canonical (x, y) coordinates.
func embed(g Graph) (map[string]Point, error) {
	minDeg := -1
	for _, nbrs := range g {
		if minDeg == -1 || len(nbrs) < minDeg {
			minDeg = len(nbrs)
		}
	}
	var corners []string
	for id, nbrs := range g {
		if len(nbrs) == minDeg {
			corners = append(corners, id)
		}
	}
	if len(corners) < 4 {
		return nil, fmt.Errorf("expected 4 corners, found %d", len(corners))
	}

	a := corners[0]
	dA := bfs(g, a)

	// Sorted by distance from a: a, b (adjacent), c (adjacent), d (opposite).
	sort.Slice(corners, func(i, j int) bool { return dA[corners[i]] < dA[corners[j]] })
	b := corners[1]
	dB := bfs(g, b)
	w1 := dA[b] // W-1

	pos := make(map[string]Point, len(g))
	for id := range g {
		y := (dA[id] + dB[id] - w1) / 2
		x := dA[id] - y
		pos[id] = Point{x, y}
	}
	return pos, nil
}

// transform applies one of the 8 flips/rotations.
func transform(p Point, swap bool, sx, sy int) Point {
	x, y := p.X, p.Y
	if swap {
		x, y = y, x
	}
	return Point{sx * x, sy * y}
}

// orient finds the orientation + shift that satisfies all anchors.
func orient(pos map[string]Point, anchors map[string]Point) (func(Point) Point, error) {
	for _, swap := range []bool{false, true} {
		for _, sx := range []int{1, -1} {
			for _, sy := range []int{1, -1} {
				// Use any one anchor to compute the shift.
				var shift Point
				first := true
				ok := true
				for id, target := range anchors {
					t := transform(pos[id], swap, sx, sy)
					if first {
						shift = Point{target.X - t.X, target.Y - t.Y}
						first = false
					} else if t.X+shift.X != target.X || t.Y+shift.Y != target.Y {
						ok = false
						break
					}
				}
				if ok {
					return func(p Point) Point {
						t := transform(p, swap, sx, sy)
						return Point{t.X + shift.X, t.Y + shift.Y}
					}, nil
				}
			}
		}
	}
	return nil, fmt.Errorf("no orientation matches the anchors")
}

func main() {
	var lines []string
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	g := parse(lines)
	pos, err := embed(g)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	anchors := map[string]Point{
		"1": {47, 30},
		"2": {29, 59},
		"3": {56, 35},
	}
	place, err := orient(pos, anchors)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	p, ok := pos["2026"]
	if !ok {
		fmt.Fprintln(os.Stderr, "error: light 2026 not found")
		os.Exit(1)
	}
	res := place(p)
	fmt.Printf("%d,%d\n", res.X, res.Y)
}
