package main

import "fmt"

const (
	SEED = "abcde"
	PS   = 60
	PL   = 8
)

func main() {
	var worker = []byte(SEED)
	i := 0
	for len(worker) < PS+PL {
		for j := i * 2; j >= i; j-- {
			worker = append(worker, worker[j])
		}
		i++
	}
	fmt.Println(string(worker))
	fmt.Println(string(worker[PS-1 : PS+PL-1]))
}
