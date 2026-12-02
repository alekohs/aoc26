package day2

import (
	"alekohs/aoc26/shared"
	"log"
	"strings"
)

func Run() {
	log.Println("Day 2")
	data := shared.ReadDataAsString("day2/data.txt")
	waypoints := strings.Repeat("roygbv", len(data)+1)
	log.Println("Part 1", part1(waypoints, data))
	log.Println("Part 2", part2(waypoints, data))
}

func part1(waypoints string, program string) int {
	pos := 0
	for _, d := range program {
		off := strings.IndexRune(waypoints[pos+1:], d)
		if off != -1 {
			pos = pos + 1 + off
		}
	}

	return pos

}
func part2(waypoints string, program string) int {
	counts := map[rune]int{}
	for _, c := range program {
		counts[c]++
	}

	var sb strings.Builder
	for _, c := range "rvbgyo" {
		sb.WriteString(strings.Repeat(string(c), counts[c]))
	}

	return part1(waypoints, sb.String())
}
