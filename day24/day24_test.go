package day24

import (
	"testing"
)

var data = []string{}

func TestPart1(t *testing.T) {
	expected := 0
	result := part1(data)

	if result != expected {
		t.Fatalf("part1() = %v, want %v", result, expected)
	}
}

func TestPart2(t *testing.T) {
	expected := 0
	result := part2(data)

	if result != expected {
		t.Fatalf("part2() = %v, want %v", result, expected)
	}
}
