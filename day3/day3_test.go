package day3

import (
	"testing"
)

func TestPart1Square1(t *testing.T) {
	expected := 1
	data := []string{
		"#...#",
		".....",
		".....",
		".....",
		"#...#",
	}
	result := part1(data)

	if result != expected {
		t.Fatalf("part1() = %v, want %v", result, expected)
	}
}

func TestPart1Square2(t *testing.T) {
	expected := 2
	data := []string{
		"#..#",
		".##.",
		".##.",
		"#..#",
	}
	result := part1(data)

	if result != expected {
		t.Fatalf("part1() = %v, want %v", result, expected)
	}
}

func TestPart1Square2_bigger(t *testing.T) {
	expected := 2
	data := []string{
		"#...#..",
		".......",
		"..#...#",
		".......",
		"#...#..",
		".......",
		"..#...#",
	}
	result := part1(data)

	if result != expected {
		t.Fatalf("part1() = %v, want %v", result, expected)
	}
}

func TestPart1Square2_fiver(t *testing.T) {
	expected := 5
	data := []string{

		"#.#.#",
		".....",
		"#.#.#",
		".....",
		"#.#.#",
	}
	result := part1(data)

	if result != expected {
		t.Fatalf("part1() = %v, want %v", result, expected)
	}
}

func TestPart1Square2_dirty_thirty(t *testing.T) {
	expected := 30
	data := []string{
		"#####",
		"#####",
		"#####",
		"#####",
		"#####",
	}
	result := part1(data)

	if result != expected {
		t.Fatalf("part1() = %v, want %v", result, expected)
	}
}
