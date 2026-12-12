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
	var err error
	var r int

	if m := appendRE.FindStringSubmatch(b); m != nil {
		s := strconv.Itoa(n)
		if s == "0" {
			s = ""
		}
		r, err = strconv.Atoi(s + m[1])
		if err != nil {
			panic(err)
		}

	} else if m := multiplyRE.FindStringSubmatch(b); m != nil {
		i, err := strconv.Atoi(m[1])
		if err != nil {
			panic(err)
		}
		r = n * i

	} else if m := divideRE.FindStringSubmatch(b); m != nil {
		i, err := strconv.Atoi(m[1])
		if err != nil {
			panic(err)
		}
		r = n / i

	} else if m := replaceRE.FindStringSubmatch(b); m != nil {
		s := strconv.Itoa(n)
		r, err = strconv.Atoi(strings.ReplaceAll(s, m[1], m[2]))
		if err != nil {
			panic(err)
		}

	} else if b == "[oct]" {
		r, err = strconv.Atoi(fmt.Sprintf("%o", n))
		if err != nil {
			panic(err)
		}

	} else if b == "[bksp]" {
		r = n / 10

	} else {
		panic("unknown button: " + b)
	}

	if r >= 10000 {
		return n
	}
	return r
}

func main() {
	input, err := os.ReadFile("./input")
	if err != nil {
		panic(err)
	}

	input = bytes.Trim(input, "\n")
	buttons := strings.Split(string(input), " ")
	seen := map[int]struct{}{}

	var g func(n int) int
	g = func(n int) int {
		sum := 0
		for _, b := range buttons {
			i := f(b, n)
			if _, ok := seen[i]; !ok {
				seen[i] = struct{}{}
				sum += i + g(i)
			}
		}
		return sum
	}

	fmt.Println(g(0))
}
