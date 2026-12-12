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

	const pattern = "roygbv"

	totalDistance := 0
	i := 0
	for _, op := range bytes.Trim(program, "\n") {
		found := false
		distance := 0
		for range len(pattern) {
			i = (i + 1) % len(pattern)
			distance += 1
			if op == pattern[i] {
				found = true
				break
			}
		}
		if !found {
			panic(fmt.Sprintf("unknown op %q", string(op)))
		}
		totalDistance += distance
	}

	fmt.Println(totalDistance)
}
