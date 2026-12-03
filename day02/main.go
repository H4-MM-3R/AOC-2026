package main

import (
	"fmt"
	"os"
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
	ans := 0
	m := map[byte]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	pos := byte('r')
	for i := 0; i < len(input); i++ {
		b := input[i]
		res := m[b] - m[pos]
		if res <= 0 {
			ans += 6
		}
		ans += res
		pos = b
	}
	return ans
}

func part2(input string) int {
	ans := 0

	m := map[byte]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	ord := []byte{'r', 'v', 'b', 'g', 'y', 'o'}

	charfreq := make(map[byte]int)
	for i := 0; i < len(input); i++ {
		charfreq[input[i]]++
	}

	pos := byte('r')
	for _, b := range ord {

		freq := charfreq[b]

		if freq != 0 {
			res := m[b] - m[pos]
			if res <= 0 {
				ans += 6
			}
			ans += res + 6 * (freq - 1)
			pos = b
		}
	}

	return ans
}
