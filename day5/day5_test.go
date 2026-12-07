package day5

import (
	"testing"
)

var data = []string{
	"[9]",
	"[*9]",
	"[/2]",
	"[1->9]",
	"[oct]",
	"[bksp]",
}

func TestPart1(t *testing.T) {
	expected := 4268
	result := part1(data)

	if result != expected {
		t.Fatalf("part1() = %v, want %v", result, expected)
	}
}

func TestPart2(t *testing.T) {
	expected := 35332647
	result := part2(data)

	if result < expected {
		t.Fatalf("part2() = %v, want %v", result, expected)
	}
}
