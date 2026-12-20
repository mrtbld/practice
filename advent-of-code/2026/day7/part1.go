package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var atRE = regexp.MustCompile(`^is at ([-0-9]+),([-0-9]+)$`)
var fromRE = regexp.MustCompile(`^is ([-+0-9]+),([-+0-9]+) from ([A-Z]+)$`)
var betweenRE = regexp.MustCompile(`^is between ([A-Z]+) and ([A-Z]+)$`)

type p struct{ x, y int }

func main() {
	input, err := os.ReadFile("./input")
	if err != nil {
		panic(err)
	}

	lines := strings.Split(strings.Trim(string(input), "\n"), "\n")
	m := make(map[string]string, len(lines))
	for _, l := range lines {
		head, tail, _ := strings.Cut(l, " ")
		m[head] = tail
	}

	var f func(string) p
	f = func(id string) p {
		instruction := m[id]
		if s := atRE.FindStringSubmatch(instruction); s != nil {
			x, _ := strconv.Atoi(s[1])
			y, _ := strconv.Atoi(s[2])
			return p{x, y}
		}
		if s := fromRE.FindStringSubmatch(instruction); s != nil {
			x, _ := strconv.Atoi(s[1])
			y, _ := strconv.Atoi(s[2])
			from := f(s[3])
			return p{x + from.x, y + from.y}
		}
		if s := betweenRE.FindStringSubmatch(instruction); s != nil {
			a := f(s[1])
			b := f(s[2])
			return p{(a.x + b.x) / 2, (a.y + b.y) / 2}
		}
		panic("unparsable: " + id + " " + instruction)
	}

	p := f("SHOVEL")
	fmt.Printf("%d,%d\n", p.x, p.y)
}
