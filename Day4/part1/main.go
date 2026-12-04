package main

import (
	"fmt"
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

	barcodes := strings.Split(input, "\n")

	
	total := 0
	for _, barcode := range barcodes {
		for i := 1; i <= len(barcode); i++ {
			perm := make([]byte, i)
			fmt.Println("perm", perm)
			ok := true

			//check it perm has space for out barcode
			for j := 0; j < len(barcode); j++ {
				c := barcode[j]
				if c == '?' {
					continue
				}

				p := j % i
				if perm[p] == 0 {
					perm[p] = c
				} else if perm[p] != c {
					ok = false
					break
				}
			}

			if ok {
				total += i
				break
			}
		}
	}
	fmt.Println(total)
}
