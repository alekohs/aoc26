package day6

import (
	"testing"
)

var data = []string{
	"7-8",
	"6-9,8",
	"1-4,6",
	"5-7,6,2",
	"9-2,4",
	"3-1",
	"8-3",
}

func TestPart1(t *testing.T) {
	expected := 6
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
