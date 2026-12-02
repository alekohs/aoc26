package day2

import (
	"strings"
	"testing"
)

var waypoints = "roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv"

func TestPart1OBBVB(t *testing.T) {
	expected := 16
	result := part1(waypoints, "obbvb")

	if result != expected {
		t.Fatalf("part1() = %v, want %v", result, expected)
	}
}

func TestPart1ROYGBV(t *testing.T) {
	expected := 11
	result := part1(waypoints, "roygbv")

	if result != expected {
		t.Fatalf("part1() = %v, want %v", result, expected)
	}
}

func TestPart1VVVVV(t *testing.T) {
	expected := 35
	result := part1(waypoints, "vvvvvv")

	if result != expected {
		t.Fatalf("part1() = %v, want %v", result, expected)
	}
}

func TestPart1VBGYOR(t *testing.T) {
	expected := 30
	result := part1(waypoints, "vbgyor")

	if result != expected {
		t.Fatalf("part1() = %v, want %v", result, expected)
	}
}

func TestPart2(t *testing.T) {
	expected := 32
	result := part2(waypoints, "rybryb")

	if result != expected {
		t.Fatalf("part2() = %v, expected %v", result, expected)
	}
}

func TestPart2VRVBVG(t *testing.T) {
	expected := 33
	result := part2(strings.Repeat("roygbv", 20), "vrvbvg")

	if result != expected {
		t.Fatalf("part2() = %v, expected %v", result, expected)
	}
}

func TestPart2GROOVYYOYO(t *testing.T) {
	expected := 55
	result := part2(strings.Repeat("roygbv", 20), "groovyyoyo")

	if result != expected {
		t.Fatalf("part2() = %v, expected %v", result, expected)
	}
}

func TestPart2ROYGBVROYGBVROYGBV(t *testing.T) {
	expected := 103
	result := part2(strings.Repeat("roygbv", 20), "roygbvroygbvroygbv")

	if result != expected {
		t.Fatalf("part2() = %v, expected %v", result, expected)
	}
}
