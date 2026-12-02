package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

const sequence = "roygbv"
const arrangement = "rvbgyo"

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	input := strings.TrimSpace(string(data))
	if input == "" {
		log.Fatal("input.txt contains no letters")
	}

	positions := make(map[byte]int, len(sequence))
	for i := range len(sequence) {
		positions[sequence[i]] = i
	}

	counts := make(map[byte]int, len(sequence))
	for i := 0; i < len(input); i++ {
		if _, ok := positions[input[i]]; !ok {
			log.Fatalf("input contains unsupported letter %q", input[i])
		}
		counts[input[i]]++
	}

	var reordered strings.Builder
	reordered.Grow(len(input))
	for i := range len(arrangement) {
		letter := arrangement[i]
		for count := counts[letter]; count > 0; count-- {
			reordered.WriteByte(letter)
		}
	}
	input = reordered.String()

	current := 0 // Start at 'r'.
	totalSteps := 0
	for i := 0; i < len(input); i++ {
		target := positions[input[i]]
		steps := (target - current + len(sequence)) % len(sequence)
		if steps == 0 {
			steps = len(sequence)
		}
		totalSteps += steps
		current = target
	}

	fmt.Printf("Letters: %d\n", len(input))
	fmt.Printf("Total steps: %d\n", totalSteps)
}
