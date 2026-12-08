package main

import (
	"fmt"
	"math"
)

const (
	SEED = "fbgqtsvj"
	PS   = 1387 + 100000000000000
	PL   = 16
)

//we never have to make the string, since this big number would explode the ram with ~100TB
// so I calculate with the position, what charater would it be in the SEED, independently for 
// each character
func charAt(p int64) byte {
	seedLen := int64(len(SEED))

	// Each appended byte is a copy of an earlier one, so walk back until
	// the position lands inside the seed.
	for p >= seedLen {
		q := p - seedLen // pos in appended area

		// Find iteration i where i(i+1)/2 <= q < (i+1)(i+2)/2
		i := int64((math.Sqrt(float64(8*q+1)) - 1) / 2)
		for i*(i+1)/2 > q {
			i--
		}
		for (i+1)*(i+2)/2 <= q {
			i++
		}

		offset := q - i*(i+1)/2 // 0..i
		p = 2*i - offset        // source index: worker[2i] down to worker[i]
	}
	return SEED[p]
}

func main() {
	result := make([]byte, 0, PL)
	for p := int64(PS - 1); p < PS+PL-1; p++ {
		result = append(result, charAt(p))
	}
	fmt.Println(string(result))
}