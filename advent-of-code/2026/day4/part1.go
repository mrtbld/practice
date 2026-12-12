package main

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"slices"
)

func main() {
	input, err := os.ReadFile("./input")
	if err != nil {
		panic(err)
	}

	const colors = "roygbv"

	barcodes := bytes.Split(bytes.Trim(input, "\n"), []byte("\n"))

	total := 0
	for _, bc := range barcodes {
		type t struct {
			i int
			c byte
			j int
		}
		qs := []t{}
		for i, c := range bc {
			if c == '?' {
				qs = append(qs, t{i, c, 0})
			}
		}

		best := math.MaxInt
		done := false
		for !done {
			for k := range qs {
				bc[qs[k].i] = colors[qs[k].j]
			}

			for l := 1; l <= len(bc) && l < best; l++ {
				valid := true
				for c := range slices.Chunk(bc, l) {
					if slices.Equal(bc[0:len(c)], c) {
						continue
					}
					valid = false
					break
				}
				if valid {
					best = l
					break
				}
			}

			done = true
			for k := range qs {
				if qs[k].j < len(colors)-1 {
					qs[k].j++
					done = false
					break
				}
				qs[k].j = 0
			}
		}

		total += best
	}

	fmt.Println(total)
}
