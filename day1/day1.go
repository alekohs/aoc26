package day1

import (
	"alekohs/aoc26/shared"
	"cmp"
	"log"
	"maps"
	"slices"
	"strconv"
)

func Run() {
	log.Println("Day 1")
	rows := shared.ReadData("day1/data.txt")
	log.Println("Part 1", part1(rows))
	log.Println("Part 2", part2(rows))
}

func part1(rows []string) int {
	return getValue(rows, true)
}

func part2(rows []string) int {
	return getValue(rows, false)
}

func getValue(rows []string, descending bool) int {
	grouped := shared.GroupBy(rows, func(row string) string { return row })
	var sm shared.StringMap = grouped
	top := sm.Top(3, func(a, b string) int {
		if descending {
			return cmp.Compare(len(sm[b]), len(sm[a]))
		}

		return cmp.Compare(len(sm[a]), len(sm[b]))
	})

	value := 1
	for _, v := range slices.Collect(maps.Keys(top)) {
		num, err := strconv.Atoi(v)
		if err != nil {
			// fmt.Errorf("Could not convert integer", err)
			continue
		}
		value = value * num
	}

	return value

}
