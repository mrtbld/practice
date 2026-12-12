package main

import (
	"bytes"
	"fmt"
	"os"
	"slices"
)

func main() {
	input, err := os.ReadFile("./input")
	if err != nil {
		panic(err)
	}

	bc := bytes.ReplaceAll(input, []byte("\n"), []byte(""))

	for l := 1; l <= len(bc); l++ {
		seq := make([]byte, l)
		for i := range seq {
			seq[i] = '?'
		}
		collision := false
		for chunk := range slices.Chunk(bc, l) {
			for i, c := range chunk {
				if c == '?' {
					continue
				}
				if seq[i] == c {
					continue
				}
				if seq[i] == '?' {
					seq[i] = c
					continue
				}
				collision = true
				break
			}
			if collision {
				break
			}
		}
		if !collision {
			fmt.Println(l)
			break
		}
	}
}
