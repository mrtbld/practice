package main

import (
	"bytes"
	"fmt"
	"math"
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

	var leastCommons [3]struct{ id, count int }
	for i := range leastCommons {
		leastCommons[i].count = math.MaxInt
	}

	for k, v := range counts {
		for i := range leastCommons {
			if v <= leastCommons[i].count {
				v, leastCommons[i].count = leastCommons[i].count, v
				k, leastCommons[i].id = leastCommons[i].id, k
			}
		}
	}

	result := 1
	for _, v := range leastCommons {
		result *= v.id
	}
	fmt.Println(result)
}
