package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/mrbarge/aoc2026/helper"
)

func moveMap() map[string]map[string]int {
	return map[string]map[string]int{
		"r": {"o": 1, "y": 2, "g": 3, "b": 4, "v": 5, "r": 6},
		"o": {"y": 1, "g": 2, "b": 3, "v": 4, "r": 5, "o": 6},
		"y": {"g": 1, "b": 2, "v": 3, "r": 4, "o": 5, "y": 6},
		"g": {"b": 1, "v": 2, "r": 3, "o": 4, "y": 5, "g": 6},
		"b": {"v": 1, "r": 2, "o": 3, "y": 4, "g": 5, "b": 6},
		"v": {"r": 1, "o": 2, "y": 3, "g": 4, "b": 5, "v": 6},
	}
}

func moveCost(from string, to string) int {
	mm := moveMap()
	return mm[from][to]
}

func maxMoveCost(from string, program map[string]int) (int, string) {
	mm := moveMap()

	nextDirs := mm[from]
	keys := slices.Collect(maps.Keys(nextDirs))
	slices.SortFunc(keys, func(x, y string) int {
		return cmp.Compare(nextDirs[y], nextDirs[x])
	})

	for _, possibleNextDir := range keys {
		if program[possibleNextDir] > 0 {
			program[possibleNextDir]--
			return nextDirs[possibleNextDir], possibleNextDir
		}
	}

	return 0, ""
}

func partOne(program string) (r int, err error) {
	waypoint := "r"
	for _, c := range program {
		d := string(c)
		r += moveCost(waypoint, d)
		waypoint = d
	}
	return r, nil
}

func partTwo(program string) (r int, err error) {
	dircounts := make(map[string]int)
	for _, c := range program {
		dircounts[string(c)]++
	}

	waypoint := "r"
	for i := 0; i < len(program); i++ {
		dist, w := maxMoveCost(waypoint, dircounts)
		r += dist
		waypoint = w
	}
	return r, nil
}

func main() {
	fh, _ := os.Open("input.txt")
	lines, err := helper.ReadLines(fh, true)
	if err != nil {
		fmt.Printf("Unable to read input: %v\n", err)
		return
	}

	ans, err := partOne(lines[0])
	fmt.Printf("Part one: %d\n", ans)

	ansTwo, err := partTwo(lines[0])
	fmt.Printf("Part two: %d\n", ansTwo)
}
