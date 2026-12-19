package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
)

func main() {
	input, err := os.ReadFile("./input")
	if err != nil {
		panic(err)
	}

	input = bytes.Trim(input, "\n")
	lines := strings.Split(string(input), "\n")
	m := map[string][]string{}
	for _, s := range lines {
		a := strings.Split(s, "-")
		l := strings.Split(a[1], ",")
		m[a[0]] = append(m[a[0]], l...)
		for _, b := range l {
			m[b] = append(m[b], a[0])
		}
	}

	for p, ns := range m {
		if len(ns) == 0 {
			panic("unconnected light: " + p)
		}
	}

	highestDistToEdge := 0
	middleLight := ""
	for p := range m {
		var distToEdge int
		prev := make(map[string]string, len(m))
		q := make([]string, 0, len(m))
		q = append(q, p)
		prev[p] = ""
		for len(q) != 0 {
			p := q[0]
			q = q[1:]
			ns := m[p]
			if len(ns) != 4 {
				for prev[p] != "" {
					p = prev[p]
					distToEdge++
				}
				break
			}
			for _, n := range ns {
				if _, ok := prev[n]; !ok {
					prev[n] = p
					q = append(q, n)
				}
			}
		}
		if distToEdge > highestDistToEdge {
			highestDistToEdge = distToEdge
			middleLight = p
		}
	}

	fmt.Println(middleLight)
}
