package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

var input = "[oct] [1->9] [9] [/3] [0->5] [*9] [bksp] [*7] [4]"

type button func(v int64) int64

func parseButton(tok string) (button, error) {
	tok = strings.TrimSuffix(strings.TrimPrefix(tok, "["), "]")

	switch {
	case tok == "oct":
		return func(v int64) int64 {
			n, _ := strconv.ParseInt(strconv.FormatInt(v, 8), 10, 64)
			return n
		}, nil

	case tok == "bksp":
		return func(v int64) int64 { return v / 10 }, nil

	case strings.HasPrefix(tok, "*"):
		a, err := strconv.ParseInt(tok[1:], 10, 64)
		if err != nil {
			return nil, err
		}
		return func(v int64) int64 { return v * a }, nil

	case strings.HasPrefix(tok, "/"):
		a, err := strconv.ParseInt(tok[1:], 10, 64)
		if err != nil || a == 0 {
			return nil, fmt.Errorf("bad divisor in %q", tok)
		}
		return func(v int64) int64 { return v / a }, nil

	case strings.Contains(tok, "->"):
		parts := strings.SplitN(tok, "->", 2)
		from, to := parts[0], parts[1]
		return func(v int64) int64 {
			s := strings.ReplaceAll(strconv.FormatInt(v, 10), from, to)
			n, _ := strconv.ParseInt(s, 10, 64)
			return n
		}, nil

	default:
		if _, err := strconv.ParseInt(tok, 10, 64); err != nil {
			return nil, fmt.Errorf("unknown button %q", tok)
		}
		return func(v int64) int64 {
			if v == 0 {
				n, _ := strconv.ParseInt(tok, 10, 64)
				return n
			}
			n, _ := strconv.ParseInt(strconv.FormatInt(v, 10)+tok, 10, 64)
			return n
		}, nil
	}
}

func main() {
	var buttons []button
	for tok := range strings.FieldsSeq(input) {
		b, err := parseButton(tok)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		buttons = append(buttons, b)
	}

	seen := map[int64]bool{0: true}
	frontier := map[int64]bool{0: true}

	for range 3 {
		next := map[int64]bool{}
		for v := range frontier {
			for _, b := range buttons {
				next[b(v)] = true
			}
		}
		for v := range next {
			seen[v] = true
		}
		frontier = next
	}

	var sum int64
	for v := range seen {
		sum += v
	}
	fmt.Println(sum)
}
