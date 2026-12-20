package main

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
)

type point struct{ x, y int }

type cornerStart struct {
	corner    string
	next      string
	clockwise bool
	coords    map[string]point
}

func main() {
	const target = "2026"
	refCoords := map[string]point{
		"1": {47, 30},
		"2": {29, 59},
		"3": {56, 35},
	}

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

	possibleCornerStarts := []cornerStart{}
	for p, coord := range refCoords {
		pathFromPToEdge := shortestPathFunc(p, func(b string) bool { return len(m[b]) == 3 }, m)
		distFromPToEdge := len(pathFromPToEdge)
		closestEdgePoint := pathFromPToEdge[len(pathFromPToEdge)-1]
		pathFromEdgeToCorner := shortestPathFunc(closestEdgePoint, func(b string) bool { return len(m[b]) == 2 }, m)
		distFromEdgeToCorner := len(pathFromEdgeToCorner)
		closestCorner := pathFromEdgeToCorner[len(pathFromEdgeToCorner)-1]
		closestCornerNeighborg := pathFromEdgeToCorner[len(pathFromEdgeToCorner)-2]

		possibleCornerStarts = append(possibleCornerStarts,
			cornerStart{
				corner:    closestCorner,
				next:      closestCornerNeighborg,
				clockwise: false,
				coords: map[string]point{
					closestCorner:          {coord.x - distFromPToEdge, coord.y - distFromEdgeToCorner},
					closestCornerNeighborg: {coord.x - distFromPToEdge, coord.y - (distFromEdgeToCorner - 1)},
				},
			},
			cornerStart{
				corner:    closestCorner,
				next:      closestCornerNeighborg,
				clockwise: true,
				coords: map[string]point{
					closestCorner:          {coord.x - distFromPToEdge, coord.y + distFromEdgeToCorner},
					closestCornerNeighborg: {coord.x - distFromPToEdge, coord.y + (distFromEdgeToCorner - 1)},
				},
			},
			cornerStart{
				corner:    closestCorner,
				next:      closestCornerNeighborg,
				clockwise: true,
				coords: map[string]point{
					closestCorner:          {coord.x + distFromPToEdge, coord.y - distFromEdgeToCorner},
					closestCornerNeighborg: {coord.x + distFromPToEdge, coord.y - (distFromEdgeToCorner - 1)},
				},
			},
			cornerStart{
				corner:    closestCorner,
				next:      closestCornerNeighborg,
				clockwise: false,
				coords: map[string]point{
					closestCorner:          {coord.x + distFromPToEdge, coord.y + distFromEdgeToCorner},
					closestCornerNeighborg: {coord.x + distFromPToEdge, coord.y + (distFromEdgeToCorner - 1)},
				},
			},
			cornerStart{
				corner:    closestCorner,
				next:      closestCornerNeighborg,
				clockwise: true,
				coords: map[string]point{
					closestCorner:          {coord.x - distFromEdgeToCorner, coord.y - distFromPToEdge},
					closestCornerNeighborg: {coord.x - (distFromEdgeToCorner - 1), coord.y - distFromPToEdge},
				},
			},
			cornerStart{
				corner:    closestCorner,
				next:      closestCornerNeighborg,
				clockwise: false,
				coords: map[string]point{
					closestCorner:          {coord.x + distFromEdgeToCorner, coord.y - distFromPToEdge},
					closestCornerNeighborg: {coord.x + (distFromEdgeToCorner - 1), coord.y - distFromPToEdge},
				},
			},
			cornerStart{
				corner:    closestCorner,
				next:      closestCornerNeighborg,
				clockwise: false,
				coords: map[string]point{
					closestCorner:          {coord.x - distFromEdgeToCorner, coord.y + distFromPToEdge},
					closestCornerNeighborg: {coord.x - (distFromEdgeToCorner - 1), coord.y + distFromPToEdge},
				},
			},
			cornerStart{
				corner:    closestCorner,
				next:      closestCornerNeighborg,
				clockwise: true,
				coords: map[string]point{
					closestCorner:          {coord.x + distFromEdgeToCorner, coord.y + distFromPToEdge},
					closestCornerNeighborg: {coord.x + (distFromEdgeToCorner - 1), coord.y + distFromPToEdge},
				},
			},
		)
	}

	var finalCoords map[string]point
	for _, start := range possibleCornerStarts {
		clockwise := start.clockwise
		coords := start.coords
		p := start.next
		dx := coords[p].x - coords[start.corner].x
		dy := coords[p].y - coords[start.corner].y
		discard := false
		for {
			ns := m[p]
			nextCoords := point{coords[p].x + dx, coords[p].y + dy}

			var next string
			nextNeighborCount := math.MaxInt
			nextPositionedNeighborsCount := 0
			for _, n := range ns {
				if _, ok := coords[n]; ok {
					continue
				}
				nns := m[n]
				allNeighborsAreAdjacent := true
				neighborCount := len(nns)
				positionedNeighborsCount := 0
				for _, nn := range nns {
					if nnc, ok := coords[nn]; ok {
						adjacent := abs(nnc.x-nextCoords.x)+abs(nnc.y-nextCoords.y) == 1
						allNeighborsAreAdjacent = allNeighborsAreAdjacent && adjacent
						positionedNeighborsCount++
					}
				}
				if !allNeighborsAreAdjacent {
					continue
				}
				if neighborCount < nextNeighborCount {
					next = n
					nextNeighborCount = neighborCount
					nextPositionedNeighborsCount = positionedNeighborsCount
				} else if neighborCount == nextNeighborCount && positionedNeighborsCount > nextPositionedNeighborsCount {
					next = n
					nextPositionedNeighborsCount = positionedNeighborsCount
				}
			}

			if next == "" {
				break
			}

			if ref, ok := refCoords[next]; ok && (ref.x != nextCoords.x || ref.y != nextCoords.y) {
				discard = true
				break
			}
			coords[next] = nextCoords
			p = next

			if nextNeighborCount-nextPositionedNeighborsCount == 1 {
				if clockwise {
					if dx == 1 {
						dx, dy = 0, 1
					} else if dx == -1 {
						dx, dy = 0, -1
					} else if dy == 1 {
						dx, dy = -1, 0
					} else {
						dx, dy = 1, 0
					}
				} else {
					if dx == 1 {
						dx, dy = 0, -1
					} else if dx == -1 {
						dx, dy = 0, 1
					} else if dy == 1 {
						dx, dy = 1, 0
					} else {
						dx, dy = -1, 0
					}
				}
			}
		}
		if !discard {
			finalCoords = coords
			break
		}
	}

	targetCoord := finalCoords[target]
	fmt.Printf("%d,%d\n", targetCoord.x, targetCoord.y)
}

func shortestPathFunc(a string, f func(b string) bool, m map[string][]string) []string {
	prev := make(map[string]string, len(m))
	q := make([]string, 0, len(m))
	q = append(q, a)
	prev[a] = ""
	for len(q) != 0 {
		p := q[0]
		q = q[1:]
		ns := m[p]
		if f(p) {
			path := []string{}
			for prev[p] != "" {
				path = append(path, p)
				p = prev[p]
			}
			slices.Reverse(path)
			return path
		}
		for _, n := range ns {
			if _, ok := prev[n]; !ok {
				prev[n] = p
				q = append(q, n)
			}
		}
	}
	return nil
}

func abs(i int) int {
	if i < 0 {
		return -i
	}
	return i
}
