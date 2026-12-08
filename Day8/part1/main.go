package main

import "fmt"

const (
	SEED = "fbgqtsvj"
	PS   = 1387
	PL   = 16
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
	fmt.Println(string(worker[PS-1 : PS+PL-1]))
}
