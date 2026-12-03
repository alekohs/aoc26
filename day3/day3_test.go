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

func TestPart2(t *testing.T) {
	expected := 6
	data := []string{
		"#..#..#",
		".......",
		".......",
		"#..#..#",
		".......",
		".......",
		"#..#..#",
	}
	result := part2(data)

	if result != expected {
		t.Fatalf("part2() = %v, want %v", result, expected)
	}
}

func TestPart2Romb(t *testing.T) {
	expected := 6
	data := []string{
		"..#....",
		"....#..",
		".#....#",
		"...#...",
		"#....#.",
		"..#....",
		"....#..",
	}
	result := part2(data)

	if result != expected {
		t.Fatalf("part2() = %v, want %v", result, expected)
	}
}

func TestPart2Fiver(t *testing.T) {
	expected := 5
	data := []string{
		"#.###",
		".##.#",
		"##.##",
		".#.#.",
		".##.#",
	}
	result := part2(data)

	if result != expected {
		t.Fatalf("part2() = %v, want %v", result, expected)
	}
}

func TestPart2Max(t *testing.T) {
	expected := 196
	data := []string{
		"#######",
		"#######",
		"#######",
		"#######",
		"#######",
		"#######",
		"#######",
	}
	result := part2(data)

	if result != expected {
		t.Fatalf("part2() = %v, want %v", result, expected)
	}
}

func Test_part2(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		data []string
		want int
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := part2(tt.data)
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}
