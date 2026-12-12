package main

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var appendRE = regexp.MustCompile(`^\[([0-9])\]$`)
var multiplyRE = regexp.MustCompile(`^\[\*([0-9])\]$`)
var divideRE = regexp.MustCompile(`^\[/([0-9])\]$`)
var replaceRE = regexp.MustCompile(`^\[([0-9])->([0-9])\]$`)

func f(b string, n int) int {
	if m := appendRE.FindStringSubmatch(b); m != nil {
		s := strconv.Itoa(n)
		if s == "0" {
			s = ""
		}
		r, err := strconv.Atoi(s + m[1])
		if err != nil {
			panic(err)
		}
		return r
	}

	if m := multiplyRE.FindStringSubmatch(b); m != nil {
		i, err := strconv.Atoi(m[1])
		if err != nil {
			panic(err)
		}
		return n * i
	}

	if m := divideRE.FindStringSubmatch(b); m != nil {
		i, err := strconv.Atoi(m[1])
		if err != nil {
			panic(err)
		}
		return n / i
	}

	if m := replaceRE.FindStringSubmatch(b); m != nil {
		s := strconv.Itoa(n)
		r, err := strconv.Atoi(strings.ReplaceAll(s, m[1], m[2]))
		if err != nil {
			panic(err)
		}
		return r
	}

	if b == "[oct]" {
		r, err := strconv.Atoi(fmt.Sprintf("%o", n))
		if err != nil {
			panic(err)
		}
		return r
	}

	if b == "[bksp]" {
		return n / 10
	}

	panic("unknown button: " + b)
}

func main() {
	input, err := os.ReadFile("./input")
	if err != nil {
		panic(err)
	}

	input = bytes.Trim(input, "\n")
	buttons := strings.Split(string(input), " ")
	seen := map[int]struct{}{}
	sum := 0
	for _, a := range buttons {
		ai := f(a, 0)
		if _, ok := seen[ai]; !ok {
			seen[ai] = struct{}{}
			sum += ai
		}
		for _, b := range buttons {
			bi := f(b, ai)
			if _, ok := seen[bi]; !ok {
				seen[bi] = struct{}{}
				sum += bi
			}
			for _, c := range buttons {
				ci := f(c, bi)
				if _, ok := seen[ci]; !ok {
					seen[ci] = struct{}{}
					sum += ci
				}
			}
		}
	}
	fmt.Println(sum)
}
