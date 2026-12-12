package main

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
)

func main() {
	data, err := os.ReadFile("./input")
	if err != nil {
		panic(err)
	}

	counts := make(map[int]int)
	for line := range bytes.SplitSeq(data, []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		id, err := strconv.Atoi(string(line))
		if err != nil {
			panic(err)
		}
		counts[id]++
	}

	var mostCommons [3]struct{ id, count int }
	for k, v := range counts {
		for i := range mostCommons {
			if v >= mostCommons[i].count {
				v, mostCommons[i].count = mostCommons[i].count, v
				k, mostCommons[i].id = mostCommons[i].id, k
			}
		}
	}

	result := 1
	for _, v := range mostCommons {
		result *= v.id
	}
	fmt.Println(result)
}
