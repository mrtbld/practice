package main

import (
	"bytes"
	"fmt"
	"os"
)

func main() {
	program, err := os.ReadFile("./input")
	if err != nil {
		panic(err)
	}
	program = bytes.Trim(program, "\n")

	const pattern = "roygbv"

	opCounts := make(map[byte]int)
	for _, op := range program {
		opCounts[op]++
	}

	distance := 0
	i := 0
	done := false
	for !done {
		done = true
		for j := len(pattern); j > 0; j-- {
			k := pattern[(i+j)%len(pattern)]
			if opCounts[k] != 0 {
				done = false
				opCounts[k]--
				distance += j
				i = (i + j) % len(pattern)
				break
			}
		}
	}

	fmt.Println(distance)
}
