package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	input := strings.TrimRight(string(data), "\n")

	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

func part1(input string) int {
	lines := strings.Split(input, "\n")

	m := map[int]int{}

	for i := range lines {
		v,_ := strconv.Atoi(lines[i])
		m[v]++
	}

	keys := slices.Collect(maps.Keys(m))

	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(m[b], m[a])
	})

	if len(keys) < 3 {
		return 0
	}

	return keys[0] * keys[1] * keys[2]
}

func part2(input string) int {
	lines := strings.Split(input, "\n")

	m := map[int]int{}

	for i := range lines {
		v,_ := strconv.Atoi(lines[i])
		m[v]++
	}

	keys := slices.Collect(maps.Keys(m))

	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(m[a], m[b])
	})

	if len(keys) < 3 {
		return 0
	}

	return keys[0] * keys[1] * keys[2]
}
