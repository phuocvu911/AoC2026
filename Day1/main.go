package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type idCount struct {
	ID    int
	Count int
}

func topThree(counts map[int]int) []idCount {
	list := make([]idCount, 0, len(counts))
	for id, c := range counts {
		list = append(list, idCount{ID: id, Count: c})
	}

	sort.Slice(list, func(i, j int) bool {
		if list[i].Count != list[j].Count {
			return list[i].Count < list[j].Count // higher count first
		}
		return list[i].ID < list[j].ID // tie: smaller ID first
	})

	if len(list) > 3 {
		list = list[:3]
	}
	return list
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run main.go <input-file>")
		os.Exit(1)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error reading file:", err)
		os.Exit(1)
	}

	counts := make(map[int]int)
	for tok := range strings.FieldsSeq(string(data)) {
		id, err := strconv.Atoi(tok)
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid ID %q: %v\n", tok, err)
			os.Exit(1)
		}
		counts[id]++
	}

	for _, e := range topThree(counts) {
		fmt.Printf("%d appears %d times\n", e.ID, e.Count)
	}
}
