package main

import (
	"bufio"
	"fmt"
	"os"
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

func main() {
	var lines []string
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	mid, err := findMiddle(parse(lines))
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println(mid)
}
