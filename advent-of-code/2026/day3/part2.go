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
				for y := 0; i+y < len(m) && j-y >= 0; y++ {
					for x := 1; j+x < len(l) && i+y+x < len(m) && i+x < len(m); x++ {
						if j+x-y >= 0 {
							if m[i+y][j+x] == v &&
								m[i+y+x][j+x-y] == v &&
								m[i+x][j-y] == v {
								squareCount++
							}
						}
					}
				}
			}
		}
	}

	fmt.Println(squareCount)
}
