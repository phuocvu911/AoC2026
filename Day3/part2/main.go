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
				maxL := min(i, cols-j-k) + 1
				//count straight square when l=0
				for l := range maxL {
					if isTree(i-l, j+k, lines) && isTree(i+k, j+l, lines) && isTree(i+k-l, j+k+l, lines) {
						total++
					}
				}
			}
		}
	}

	log.Printf("Total square submatrices: %d", total)

}

func isTree(r, c int, lines []string) bool {
	if r < 0 || r >= len(lines) {
		return false
	}
	if c < 0 || c >= len(lines[0]) {
		return false
	}
	return lines[r][c] == '#'
}
