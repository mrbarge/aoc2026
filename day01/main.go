package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/mrbarge/aoc2026/helper"
)

func sortOccurrences(lines []int) (keys []int) {
	r := make(map[int]int)
	for _, line := range lines {
		r[line]++
	}
	keys = slices.Collect(maps.Keys(r))
	slices.SortFunc(keys, func(x, y int) int {
		return cmp.Compare(r[y], r[x])
	})
	return keys
}

func partOne(lines []int) (r int, err error) {
	keys := sortOccurrences(lines)
	if len(lines) < 3 {
		return 0, fmt.Errorf("not enough keys")
	}
	return keys[0] * keys[1] * keys[2], nil
}

func partTwo(lines []int) (r int, err error) {
	keys := sortOccurrences(lines)
	if len(lines) < 3 {
		return 0, fmt.Errorf("not enough keys")
	}
	return keys[len(keys)-3] * keys[len(keys)-2] * keys[len(keys)-1], nil
}

func main() {
	fh, _ := os.Open("input.txt")
	lines, err := helper.ReadLinesAsInt(fh)
	if err != nil {
		fmt.Printf("Unable to read input: %v\n", err)
		return
	}

	ans, err := partOne(lines)
	fmt.Printf("Part one: %d\n", ans)

	ansTwo, err := partTwo(lines)
	fmt.Printf("Part two: %d\n", ansTwo)
}
