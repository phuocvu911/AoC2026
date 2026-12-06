package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const maxValue = 9999

var input = "[oct] [1->9] [9] [/3] [0->5] [*9] [bksp] [*7] [4]"

type button func(v int64) int64

func parseButton(action string) (button, error) {
	action = strings.TrimPrefix(action, "[")
	action = strings.TrimSuffix(action, "]")

	switch {
	case action == "oct":
		return func(v int64) int64 {
			n, _ := strconv.ParseInt(strconv.FormatInt(v, 8), 10, 64)
			return n
		}, nil

	case action == "bksp":
		return func(v int64) int64 { return v / 10 }, nil

	case strings.HasPrefix(action, "*"):
		a, err := strconv.ParseInt(action[1:], 10, 64)
		if err != nil {
			return nil, err
		}
		return func(v int64) int64 { return v * a }, nil

	case strings.HasPrefix(action, "/"):
		a, err := strconv.ParseInt(action[1:], 10, 64)
		if err != nil || a == 0 {
			return nil, fmt.Errorf("bad divisor in %q", action)
		}
		return func(v int64) int64 { return v / a }, nil

	case strings.Contains(action, "->"):
		parts := strings.SplitN(action, "->", 2)
		from, to := parts[0], parts[1]
		return func(v int64) int64 {
			s := strings.ReplaceAll(strconv.FormatInt(v, 10), from, to)
			n, _ := strconv.ParseInt(s, 10, 64)
			return n
		}, nil

	default:
		if _, err := strconv.ParseInt(action, 10, 64); err != nil {
			return nil, fmt.Errorf("unknown button %q", action)
		}
		return func(v int64) int64 {
			if v == 0 {
				n, _ := strconv.ParseInt(action, 10, 64)
				return n
			}
			n, _ := strconv.ParseInt(strconv.FormatInt(v, 10)+action, 10, 64)
			return n
		}, nil
	}
}

func main() {
	var buttons []button
	for action := range strings.FieldsSeq(input) {
		button, err := parseButton(action)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		buttons = append(buttons, button)
	}

	seen := make([]bool, maxValue+1)
	seen[0] = true
	queue := []int64{0}

	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		for _, button := range buttons {
			n := button(v)
			if n > maxValue {
				continue
			}
			if !seen[n] {
				queue = append(queue, n)
				seen[n] = true
			}
		}
	}

	var sum int
	for v, ok := range seen {
		if ok {
			sum += v
		}
	}
	fmt.Println(sum)
}
