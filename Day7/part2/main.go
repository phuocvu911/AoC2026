package main

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
	"regexp"
	"strings"
)

// Every line becomes a linear equation  sum(coef[v] * v) = (rhsX, rhsY).
type row struct {
	coef map[string]*big.Rat
	rx   *big.Rat
	ry   *big.Rat
}

var (
	reAt      = regexp.MustCompile(`^([A-Z]+) is at (-?\d+),(-?\d+)$`)
	reOffset  = regexp.MustCompile(`^([A-Z]+) is ([+-]\d+),([+-]\d+) from ([A-Z]+)$`)
	reBetween = regexp.MustCompile(`^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)$`)
)

func rat(s string) *big.Rat {
	r, ok := new(big.Rat).SetString(strings.TrimPrefix(s, "+"))
	if !ok {
		panic("bad number: " + s)
	}
	return r
}

func newRow() *row {
	return &row{coef: map[string]*big.Rat{}, rx: new(big.Rat), ry: new(big.Rat)}
}

func (r *row) add(name string, c int64) {
	cur, ok := r.coef[name]
	if !ok {
		cur = new(big.Rat)
		r.coef[name] = cur
	}
	cur.Add(cur, big.NewRat(c, 1))
}

func (r *row) clean() {
	for k, v := range r.coef {
		if v.Sign() == 0 {
			delete(r.coef, k)
		}
	}
}

func parse(sc *bufio.Scanner) []*row {
	var rows []*row
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text()) // also strips a trailing \r
		if m := reAt.FindStringSubmatch(line); m != nil {
			r := newRow()
			r.add(m[1], 1)
			r.rx, r.ry = rat(m[2]), rat(m[3])
			rows = append(rows, r)
		} else if m := reOffset.FindStringSubmatch(line); m != nil {
			// Y - X = d
			r := newRow()
			r.add(m[1], 1)
			r.add(m[4], -1)
			r.rx, r.ry = rat(m[2]), rat(m[3])
			rows = append(rows, r)
		} else if m := reBetween.FindStringSubmatch(line); m != nil {
			// 2Z - A - B = 0
			r := newRow()
			r.add(m[1], 2)
			r.add(m[2], -1)
			r.add(m[3], -1)
			rows = append(rows, r)
		}
	}
	return rows
}

// eliminate does r -= f * p
func (r *row) eliminate(p *row, f *big.Rat) {
	for k, v := range p.coef {
		cur, ok := r.coef[k]
		if !ok {
			cur = new(big.Rat)
			r.coef[k] = cur
		}
		cur.Sub(cur, new(big.Rat).Mul(f, v))
	}
	r.rx.Sub(r.rx, new(big.Rat).Mul(f, p.rx))
	r.ry.Sub(r.ry, new(big.Rat).Mul(f, p.ry))
	r.clean()
}

var debugBasis map[string]*row

func solve(rows []*row) (map[string][2]*big.Rat, int, int) {
	basis := map[string]*row{} // pivot variable -> row with coefficient 1 on it
	var order []string         // pivots in insertion order
	redundant, conflicts := 0, 0

	for _, r := range rows {
		r.clean()
		for {
			var hit string
			for v := range r.coef {
				if _, ok := basis[v]; ok {
					hit = v
					break
				}
			}
			if hit == "" {
				break
			}
			r.eliminate(basis[hit], new(big.Rat).Set(r.coef[hit]))
		}
		if len(r.coef) == 0 {
			if r.rx.Sign() != 0 || r.ry.Sign() != 0 {
				conflicts++
			} else {
				redundant++
			}
			continue
		}
		var pivot string
		for v := range r.coef {
			if pivot == "" || v < pivot {
				pivot = v
			}
		}
		inv := new(big.Rat).Inv(r.coef[pivot])
		for _, v := range r.coef {
			v.Mul(v, inv)
		}
		r.rx.Mul(r.rx, inv)
		r.ry.Mul(r.ry, inv)
		basis[pivot] = r
		order = append(order, pivot)
	}

	// Back-substitute newest pivot first so every row ends up in reduced form.
	for i := len(order) - 1; i >= 0; i-- {
		r := basis[order[i]]
		var later []string
		for v := range r.coef {
			if v != order[i] {
				if _, ok := basis[v]; ok {
					later = append(later, v)
				}
			}
		}
		for _, v := range later {
			if c, ok := r.coef[v]; ok {
				r.eliminate(basis[v], new(big.Rat).Set(c))
			}
		}
	}

	debugBasis = basis
	// A location is determined when its reduced row mentions only itself.
	vals := map[string][2]*big.Rat{}
	for p, r := range basis {
		if len(r.coef) == 1 {
			vals[p] = [2]*big.Rat{r.rx, r.ry}
		}
	}
	return vals, redundant, conflicts
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1<<20), 1<<20)

	vals, redundant, conflicts := solve(parse(sc))

	targets := os.Args[1:]
	if len(targets) == 0 {
		targets = []string{"X", "SHOVEL"}
	}
	for _, t := range targets {
		v, ok := vals[t]
		if !ok {
			fmt.Printf("%s: not determined", t)
			if r, ok := debugBasis[t]; ok {
				fmt.Printf("  [%s", t)
				for v, c := range r.coef {
					if v != t {
						fmt.Printf(" %+s*%s", c.RatString(), v)
					}
				}
				fmt.Printf(" = %s,%s]", r.rx.RatString(), r.ry.RatString())
			} else {
				fmt.Printf("  [free variable]")
			}
			fmt.Println()
			continue
		}
		fmt.Printf("%s: %s,%s\n", t, v[0].RatString(), v[1].RatString())
	}
	fmt.Fprintf(os.Stderr, "redundant equations: %d, conflicting: %d\n", redundant, conflicts)
}
