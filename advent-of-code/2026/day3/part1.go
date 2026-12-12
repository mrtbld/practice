package main

import (
	"bytes"
	"fmt"
	"os"
)

func main() {
	input, err := os.ReadFile("./input")
	if err != nil {
		panic(err)
	}

	m := bytes.Split(bytes.Trim(input, "\n"), []byte("\n"))

	squareCount := 0
	for i, l := range m {
		for j, v := range l {
			if v == '#' {
				for n := 1; i+n < len(m) && j+n < len(l); n++ {
					if m[i][j+n] == v &&
						m[i+n][j] == v &&
						m[i+n][j+n] == v {
						squareCount++
					}
				}
			}
		}
	}

	fmt.Println(squareCount)
}
