package main

import (
	"fmt"
	"os"

	"github.com/mrbarge/aoc2026/helper"
)

func partOne(lines []int) (r int, err error) {
	return 0, nil
}

func partTwo(lines []int) (r int, err error) {
	return 0, nil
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
