package main

import (
	"log"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	input := strings.TrimSpace(string(data))
	if input == "" {
		log.Fatal("input.txt contains no letters")
	}

	lines := strings.Split(input, "\n")
	rows := len(lines)
	cols := len(lines[0])

	total := 0
	for i := range rows {
		for j := range cols {
			if lines[i][j] != '#' {
				continue
			}
			maxK := min(rows-i-1, cols-j-1)
			for k := 1; k <= maxK; k++ {
				if lines[i][j+k] == '#' && lines[i+k][j] == '#' && lines[i+k][j+k] == '#' {
					total++
				}
			}
		}
	}

	log.Printf("Total square submatrices: %d", total)

}
