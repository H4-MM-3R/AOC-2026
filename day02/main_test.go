package main

import "testing"

// const example = `obbvb`
const example = `rybryb`

func TestPart1(t *testing.T) {
	if got, want := part1(example), 16; got != want {
		t.Errorf("part1() = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	if got, want := part2(example), 32; got != want {
		t.Errorf("part2() = %d, want %d", got, want)
	}
}
