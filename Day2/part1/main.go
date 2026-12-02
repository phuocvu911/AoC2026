package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

const sequence = "roygbv"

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

	current := 0 // Start at 'r'.
	totalSteps := 0
	for i := 0; i < len(input); i++ {
		target, ok := positions[input[i]]
		if !ok {
			log.Fatalf("input contains unsupported letter %q", input[i])
		}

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